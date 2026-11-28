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
	"bytes"
	"fmt"
	"io"
	"strings"

	"github.com/jetsetilly/gopher2600/crunched"
	"github.com/jetsetilly/gopher2600/environment"
	"github.com/jetsetilly/gopher2600/hardware/memory/cartridge/mapper"
	"github.com/jetsetilly/gopher2600/hardware/memory/cartridge/mapper/banking"
)

type m3PO struct {
	env *environment.Environment

	mappingID string

	// 3PO cartridge memory is segmented
	bankSize int
	banks    [][]uint8

	// rewindable state
	state *m3POstate
}

func new3PO(env *environment.Environment) (mapper.CartMapper, error) {
	data, err := io.ReadAll(env.Loader)
	if err != nil {
		return nil, fmt.Errorf("3PO: %w", err)
	}

	cart := &m3PO{
		env:       env,
		mappingID: "3PO",
		bankSize:  1024,
	}

	if len(data)%cart.bankSize != 0 {
		return nil, fmt.Errorf("3PO: wrong number of bytes in the cartridge file")
	}

	numBanks := len(data) / cart.bankSize
	if numBanks > 16384 {
		return nil, fmt.Errorf("3PO: cartridge is too big. maximum size is 16MB")
	}
	cart.banks = make([][]uint8, numBanks)

	// partition binary
	for k := range numBanks {
		cart.banks[k] = make([]uint8, cart.bankSize)
		offset := k * cart.bankSize
		copy(cart.banks[k], data[offset:offset+cart.bankSize])
	}

	// one shot function to get RAM bank count from ROM data
	getNumRamBanks := func() int {
		const (
			minBanks = 64
			maxBanks = 16384
		)

		header := data[:min(len(data), 1024)]

		i := bytes.Index(header, []byte("C3PONB"))
		if i < 0 || i+16 > len(header) {
			return minBanks
		}
		if header[i+12] != 'R' || header[i+13] != 'M' {
			return minBanks
		}

		want := min(int(header[i+14])|int(header[i+15])<<8, maxBanks)
		banks := minBanks
		for banks < want {
			banks <<= 1
		}
		return banks
	}

	cart.state = newMPOstate(getNumRamBanks())

	return cart, nil
}

// MappedBanks implements the mapper.CartMapper interface.
func (cart *m3PO) MappedBanks() string {
	s := strings.Builder{}
	s.WriteString("segments: ")
	for i := range cart.state.segment {
		fmt.Fprintf(&s, "%d", cart.state.segment[i])
		if cart.state.segmentIsRAM[i] {
			s.WriteString("R ")
		} else {
			s.WriteString(" ")
		}
	}
	fmt.Fprintf(&s, "outer: %d %dR", cart.state.romOuter, cart.state.ramOuter)
	return strings.TrimSpace(s.String())
}

// ID implements the mapper.CartMapper interface.
func (cart *m3PO) ID() string {
	return cart.mappingID
}

// Snapshot implements the mapper.CartMapper interface.
func (cart *m3PO) Snapshot() mapper.CartMapper {
	n := *cart
	n.state = cart.state.Snapshot()
	return &n
}

// Plumb implements the mapper.CartMapper interface.
func (cart *m3PO) Plumb(env *environment.Environment) {
	cart.env = env
}

// Reset implements the mapper.CartMapper interface.
func (cart *m3PO) Reset() error {
	for b := range cart.state.ram {
		d := cart.state.ram[b].Data()
		for i := range *d {
			if cart.env.Prefs.RandomState.Get().(bool) {
				(*d)[i] = uint8(cart.env.Random.Intn(0xff))
			} else {
				(*d)[i] = 0
			}
		}
	}

	cart.state.romOuter = 0
	cart.state.ramOuter = 0

	cart.SetBank("AUTO")

	return nil
}

// Access implements the mapper.CartMapper interface.
func (cart *m3PO) Access(addr uint16, _ bool) (uint8, uint8, error) {
	var segment int

	if addr <= 0x03ff {
		segment = 0
	} else if addr >= 0x0400 && addr <= 0x07ff {
		segment = 1
	} else if addr >= 0x0800 && addr <= 0x0bff {
		segment = 2
	} else if addr >= 0x0c00 && addr <= 0x0fff {
		segment = 3
	}

	var data uint8

	if cart.state.segmentIsRAM[segment] {
		d := cart.state.ram[cart.state.segment[segment]].Data()
		data = (*d)[addr&0x01ff]
	} else {
		bank := cart.state.segment[segment]
		if bank < len(cart.banks) {
			data = cart.banks[bank][addr&0x03ff]
		}
	}

	return data, mapper.CartDrivenPins, nil
}

// AccessVolatile implements the mapper.CartMapper interface.
func (cart *m3PO) AccessVolatile(addr uint16, data uint8, poke bool) error {
	var segment int

	if addr <= 0x03ff {
		segment = 0
	} else if addr >= 0x0400 && addr <= 0x07ff {
		segment = 1
	} else if addr >= 0x0800 && addr <= 0x0bff {
		segment = 2
	} else if addr >= 0x0c00 && addr <= 0x0fff {
		segment = 3
	}

	if cart.state.segmentIsRAM[segment] == false {
		if poke {
			bank := cart.state.segment[segment]
			cart.banks[bank][addr&0x03ff] = data
		}
		return nil
	}

	if addr >= uint16(0x0200+(0x400*segment)) {
		d := cart.state.ram[cart.state.segment[segment]].Data()
		(*d)[addr&0x01ff] = data
	}

	return nil
}

// NumBanks implements the mapper.CartMapper interface.
func (cart *m3PO) NumBanks() int {
	return len(cart.banks)
}

// GetBank implements the mapper.CartMapper interface.
func (cart *m3PO) GetBank(addr uint16) banking.Information {
	var seg int
	if addr <= 0x03ff {
		seg = 0
	} else if addr >= 0x0400 && addr <= 0x07ff {
		seg = 1
	} else if addr >= 0x0800 && addr <= 0x0bff {
		seg = 2
	} else { // remaining address is between 0x0c00 and 0x0fff
		seg = 3
	}

	if cart.state.segmentIsRAM[seg] {
		return banking.Information{Number: cart.state.segment[seg], IsRAM: true, IsSegmented: true, Segment: seg}
	}
	return banking.Information{Number: cart.state.segment[seg], IsSegmented: true, Segment: seg}
}

// SetBank implements the mapper.CartMapper interface.
func (cart *m3PO) SetBank(bank string) error {
	if banking.IsAutoSelection(bank) {
		// The last 1K ROM ($FC00-$FFFF) segment in the 6502 address space (ie: $1C00-$1FFF)
		// is initialised to point to the FIRST 1K of the ROM image, so the reset vectors
		// must be placed at the end of the first 1K in the ROM image.
		for i := range cart.state.segment {
			cart.state.segment[i] = 0
			cart.state.segmentIsRAM[i] = false
		}
		return nil
	}

	segs, err := banking.SegmentedSelection(bank)
	if err != nil {
		return fmt.Errorf("%s: %w", cart.mappingID, err)
	}

	if len(segs) > len(cart.state.segment) {
		return fmt.Errorf("%s: too many segments specified (%d)", cart.mappingID, len(segs))
	}

	for i, b := range segs {
		if b.Number >= len(cart.banks) {
			return fmt.Errorf("%s: cartridge does not have bank '%d'", cart.mappingID, b.Number)
		}
		if b.IsRAM {
			return fmt.Errorf("%s: cartridge does not have bankable RAM", cart.mappingID)
		}
		cart.state.segment[i] = b.Number
	}

	return nil
}

// Patch implements the mapper.CartPatchable interface
func (cart *m3PO) Patch(offset int, data uint8) error {
	if offset >= cart.bankSize*len(cart.banks) {
		return fmt.Errorf("3PO: patch offset too high (%d)", offset)
	}

	bank := offset / cart.bankSize
	offset %= cart.bankSize
	cart.banks[bank][offset] = data
	return nil
}

// AccessPassive implements the mapper.CartMapper interface.
func (cart *m3PO) AccessPassive(addr uint16, data uint8) error {
	// the arithmetic is done with int and not uint8 because the number of banks
	// can be more than 255
	switch addr {
	case 0x3f:
		segment := data >> 6
		romBank := (int(cart.state.romOuter)<<6 | int(data&0x3f)) % cart.NumBanks()
		cart.state.segment[segment] = romBank
		cart.state.segmentIsRAM[segment] = false
	case 0x3e:
		segment := data >> 6
		ramBank := (int(cart.state.ramOuter)<<6 | int(data&0x3f)) % len(cart.state.ram)
		cart.state.segment[segment] = ramBank
		cart.state.segmentIsRAM[segment] = true
		// the outer registers are loaded from the data bus. they are used by
		// the next access of the matching hotspot and no segment changes
	case 0x2f:
		cart.state.romOuter = data
	case 0x2e:
		cart.state.ramOuter = data
	}

	return nil
}

// Step implements the mapper.CartMapper interface.
func (cart *m3PO) Step(_ float32) {
}

// GetRAM implements the mapper.CartRAMBus interface.
func (cart *m3PO) GetRAM() []mapper.CartRAM {
	r := make([]mapper.CartRAM, len(cart.state.ram))

	for i := range cart.state.ram {
		mapped := false
		origin := uint16(0x0000)

		for s := range cart.state.segment {
			mapped = cart.state.segment[s] == i && cart.state.segmentIsRAM[s]
			if mapped {
				switch s {
				case 0:
					origin = uint16(0x1000)
				case 1:
					origin = uint16(0x1400)
				case 2:
					origin = uint16(0x1800)
				case 3:
					origin = uint16(0x1c00)
				}
				break // for loop
			}
		}

		l, _ := cart.state.ram[i].Size()
		r[i] = mapper.CartRAM{
			Label:  fmt.Sprintf("%d", i),
			Origin: origin,
			Data:   make([]uint8, l),
			Mapped: mapped,
		}
		copy(r[i].Data, *cart.state.ram[i].Data())
	}

	return r
}

// PutRAM implements the mapper.CartRAMBus interface.
func (cart *m3PO) PutRAM(bank int, idx int, data uint8) {
	(*cart.state.ram[bank].Data())[idx] = data
}

// CopyBanks implements the mapper.CartMapper interface.
func (cart *m3PO) CopyBanks() []banking.Content {
	return []banking.Content{}

	// a normal implementation of CopyBanks() would just copy the bank data and origin information.
	// for 3PO however, that could mean a tremendous amount of data. the purpose of CopyBank() is
	// for the disassembly so for now we'll just swallow the problem of not having any disassembly
	// before execution (for real)

	// c := make([]banking.Content, len(cart.banks))
	// banks := []int{
	// 	cart.state.segment[0],
	// 	cart.state.segment[1],
	// 	cart.state.segment[2],
	// 	cart.state.segment[3],
	// }
	// for b := range banks {
	// 	c[b] = banking.Content{Number: b,
	// 		Data: cart.banks[b],
	// 		Origins: []uint16{
	// 			memorymap.OriginCartFxxx,
	// 			memorymap.OriginCartFxxx + uint16(cart.bankSize),
	// 			memorymap.OriginCartFxxx + uint16(cart.bankSize)*2,
	// 			memorymap.OriginCartFxxx + uint16(cart.bankSize)*3},
	// 	}
	// }
	// return c
}

// rewindable state for the 3PO cartridge.
type m3POstate struct {
	// 64 is the maximum number of banks possible under the 3PO scheme
	ram []crunched.Data

	// cartridge memory is segmented in the 3PO format. the 3PO documentation
	// refers to these as slots. we prefer the segment terminology for
	// consistency.
	//
	// hotspots are provided by the AccessPassive() function
	segment      [4]int
	segmentIsRAM [4]bool

	// the outer registers of a 3PO cartridge. the outer register for rom is
	// loaded by the 0x2f hotspot and the outer register for ram by the 0x2e
	// hotspot
	romOuter uint8
	ramOuter uint8
}

func newMPOstate(numRamBanks int) *m3POstate {
	s := &m3POstate{}

	// a ram bank is half the size of the available bank size. this is because
	// of how ram is accessed - half the addresses are for reading and the
	// other half are for writing.
	const ramSize = 512

	// allocate ram
	s.ram = make([]crunched.Data, numRamBanks)
	for k := range len(s.ram) {
		s.ram[k] = crunched.NewQuick(ramSize)
	}
	return s
}

// Snapshot implements the mapper.CartMapper interface.
func (s *m3POstate) Snapshot() *m3POstate {
	n := *s

	n.ram = make([]crunched.Data, len(s.ram))
	for k := range len(s.ram) {
		n.ram[k] = s.ram[k].Snapshot()
	}

	return &n
}
