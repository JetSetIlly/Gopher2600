// This file is part of Gopher2600.
//
// Gopher2600 is free software: you can redistribute it and/or modify
// it under the terms of the GNU General Public License as published by
// the Free Software Foundation, either version 3 of the License, or
// (at your option) any later version.
//
// Gopher2600 is distributed in the hope that it will be useful,
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
// GNU General Public License for more details.
//
// You should have received a copy of the GNU General Public License
// along with Gopher2600.  If not, see <https://www.gnu.org/licenses/>.

package cartridge

import (
	"testing"

	"github.com/jetsetilly/gopher2600/cartridgeloader"
	"github.com/jetsetilly/gopher2600/environment"
	"github.com/jetsetilly/gopher2600/test"
)

type test3po struct{}

// cartridge data where the first two bytes of every 1K bank are the number of
// the bank, low byte first
func (_ test3po) numberedBanks(numBanks int) []byte {
	data := make([]byte, numBanks*1024)
	for b := range numBanks {
		data[b*1024] = uint8(b)
		data[b*1024+1] = uint8(b >> 8)
	}
	return data
}

// adds a 3po header at the offset. the ram field is only added if ram is not
// a negative number
func (_ test3po) addHeader(data []byte, offset int, ram int) {
	copy(data[offset:], "C3PONB")
	if ram >= 0 {
		copy(data[offset+12:], "RM")
		data[offset+14] = uint8(ram)
		data[offset+15] = uint8(ram >> 8)
	}
}

func (_ test3po) newCartridge(t *testing.T, data []byte) *m3PO {
	t.Helper()
	ld, err := cartridgeloader.NewLoaderFromData("3po_test", data, "AUTO", "", nil, nil)
	test.DemandSuccess(t, err)
	cart, err := new3PO(&environment.Environment{Loader: ld})
	test.DemandSuccess(t, err)
	return cart.(*m3PO)
}

// the number of the rom bank in the segment, as read through the cartridge
func (_ test3po) segmentBank(cart *m3PO, segment int) int {
	lo, _, _ := cart.Access(uint16(segment*0x400), false)
	hi, _, _ := cart.Access(uint16(segment*0x400+1), false)
	return int(lo) | int(hi)<<8
}

func TestRAMBanks3PO(t *testing.T) {
	type ramTest struct {
		size      int
		offset    int
		requested int
		expected  int
	}

	tests := []ramTest{
		{size: 2048, offset: 4, requested: 0, expected: 64},
		{size: 2048, offset: 4, requested: 1, expected: 64},
		{size: 2048, offset: 4, requested: 64, expected: 64},
		{size: 2048, offset: 4, requested: 65, expected: 64},
		{size: 2048, offset: 4, requested: 100, expected: 128},
		{size: 2048, offset: 4, requested: 512, expected: 512},
		{size: 2048, offset: 4, requested: 16384, expected: 16384},
		{size: 2048, offset: 4, requested: 0xffff, expected: 16384},

		// the whole header must be in the first 1K
		{size: 2048, offset: 1008, requested: 512, expected: 512},
		{size: 2048, offset: 1009, requested: 512, expected: 64},
		{size: 2048, offset: 1024, requested: 512, expected: 64},

		// only the first header is used
		{size: 2048, offset: 100, requested: 512, expected: 64},

		// the smallest cartridge
		{size: 1024, offset: 0, requested: 1024, expected: 1024},
	}

	var tst test3po

	for _, r := range tests {
		data := make([]byte, r.size)
		tst.addHeader(data, r.offset, r.expected)
		cart := tst.newCartridge(t, data)
		test.ExpectEquality(t, cart.ID(), "3PO")
		test.ExpectEquality(t, len(cart.state.ram), r.expected)
	}
}

func TestHotspots3PO(t *testing.T) {
	var tst test3po

	data := tst.numberedBanks(512)
	tst.addHeader(data, 4, 256)
	cart := tst.newCartridge(t, data)
	test.ExpectEquality(t, cart.ID(), "3PO")
	test.ExpectEquality(t, len(cart.state.ram), 256)

	type testFunc func() any

	type hotspotTest struct {
		hotspot  uint16
		request  uint8
		test     testFunc
		expected any
	}

	tests := []hotspotTest{
		// without an outer value the 3e+ hotspot works as normal
		{hotspot: 0x3f, request: 0xc5, test: func() any { return tst.segmentBank(cart, 3) }, expected: 5},

		// the outer register does not change a segment
		{hotspot: 0x2f, request: 0x02, test: func() any { return tst.segmentBank(cart, 3) }, expected: 5},
		{test: func() any { return tst.segmentBank(cart, 0) }, expected: 0},

		// but is used by the next rom bank selection
		{hotspot: 0x3f, request: 0x01, test: func() any { return tst.segmentBank(cart, 0) }, expected: 129},

		// ram bank selection does not use the rom outer register
		{hotspot: 0x3e, request: 0x42, test: func() any { return cart.GetBank(0x0400).Number }, expected: 2},
		{test: func() any { return cart.GetBank(0x0400).IsRAM }, expected: true},

		// the ram outer register does not change a segment
		{hotspot: 0x2e, request: 0x01, test: func() any { return cart.GetBank(0x0400).Number }, expected: 2},
		{test: func() any { return tst.segmentBank(cart, 0) }, expected: 129},

		// but is used by the next ram bank selection
		{hotspot: 0x3e, request: 0x83, test: func() any { return cart.GetBank(0x0800).Number }, expected: 67},
		{test: func() any { return cart.GetBank(0x0800).IsRAM }, expected: true},

		// rom bank selection does not use the ram outer register
		{hotspot: 0x3f, request: 0x00, test: func() any { return tst.segmentBank(cart, 0) }, expected: 128},

		// the highest rom bank. outer 7 and bank 63 is bank 511
		{hotspot: 0x2f, request: 0x07},
		{hotspot: 0x3f, request: 0xff, test: func() any { return tst.segmentBank(cart, 3) }, expected: 511},
	}

	for _, r := range tests {
		if r.hotspot != 0x0000 {
			cart.AccessPassive(r.hotspot, r.request)
		}
		if r.test != nil {
			test.ExpectEquality(t, r.test(), r.expected)
		}
	}

	// mirrors of the hotspots do nothing
	for _, addr := range []uint16{0x006f, 0x012f, 0x103f, 0x007e, 0x006e, 0x102f, 0x0fff} {
		cart.AccessPassive(addr, 0xff)
		test.ExpectEquality(t, cart.state.romOuter, 7)
		test.ExpectEquality(t, cart.state.ramOuter, 1)
		test.ExpectEquality(t, cart.MappedBanks(), "segments: 128 2R 67R 511 outer: 7 1R")
	}
}

func TestWrapping3PO(t *testing.T) {
	var tst test3po

	cart := tst.newCartridge(t, tst.numberedBanks(3))

	type testFunc func() any

	type hotspotTest struct {
		hotspot  uint16
		request  uint8
		test     testFunc
		expected any
	}

	tests := []hotspotTest{
		// rom bank numbers past the end of the cartridge wrap around. three banks
		// is not a power of two
		{hotspot: 0x3f, request: 0xc4, test: func() any { return tst.segmentBank(cart, 3) }, expected: 1},
		{hotspot: 0x2f, request: 0x01},
		{hotspot: 0x3f, request: 0xc0, test: func() any { return tst.segmentBank(cart, 3) }, expected: 64 % 3},
		{hotspot: 0x2f, request: 0xff},
		{hotspot: 0x3f, request: 0xff, test: func() any { return tst.segmentBank(cart, 3) }, expected: 16383 % 3},
		{hotspot: 0x2e, request: 0x01},
		{hotspot: 0x3e, request: 0x03, test: func() any { return cart.GetBank(0x0000).Number }, expected: 3},
		{test: func() any { return cart.GetBank(0x0000).IsRAM }, expected: true},
	}

	for _, r := range tests {
		if r.hotspot != 0x0000 {
			cart.AccessPassive(r.hotspot, r.request)
		}
		if r.test != nil {
			test.ExpectEquality(t, r.test(), r.expected)
		}
	}

	// ram bank numbers past the end of the ram wrap around. no header so there
	// are 64 ram banks
	test.ExpectEquality(t, len(cart.state.ram), 64)
}

func TestRAM3PO(t *testing.T) {
	var tst test3po

	data := tst.numberedBanks(16)
	tst.addHeader(data, 4, 128)
	cart := tst.newCartridge(t, data)

	// ram bank 100 into segment 1. writes are to the upper half of the
	// segment and reads are from the lower half
	cart.AccessPassive(0x2e, 0x01)
	cart.AccessPassive(0x3e, 0x40|36)
	test.ExpectEquality(t, cart.GetBank(0x0400).Number, 100)
	cart.AccessVolatile(0x0605, 0xaa, false)
	v, _, _ := cart.Access(0x0405, false)
	test.ExpectEquality(t, v, 0xaa)
	test.ExpectEquality(t, (*cart.state.ram[100].Data())[5], 0xaa)

	// a snapshot has its own copy of the ram
	snapshot := cart.Snapshot().(*m3PO)
	cart.AccessVolatile(0x0605, 0x55, false)
	v, _, _ = cart.Access(0x0405, false)
	test.ExpectEquality(t, v, 0x55)
	v, _, _ = snapshot.Access(0x0405, false)
	test.ExpectEquality(t, v, 0xaa)

	// and its own copy of the outer registers
	cart.AccessPassive(0x2e, 0x00)
	test.ExpectEquality(t, snapshot.state.ramOuter, 1)
}
