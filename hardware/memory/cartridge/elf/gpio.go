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

package elf

const (
	GPIO_ORIGIN = 0x40020800
	GPIO_MEMTOP = 0x40020cff
	GPIO_SIZE   = GPIO_MEMTOP - GPIO_ORIGIN

	DATA_MODER_IDX = 0x000
	ADDR_IDR_IDX   = 0x410
	DATA_IDR_IDX   = 0x010
	DATA_ODR_IDX   = 0x014
)

type gpio struct {
	data       []byte
	dataOrigin uint32
	dataMemtop uint32
}

// Snapshot implements the mapper.CartMapper interface.
func (g *gpio) Snapshot() *gpio {
	n := *g
	n.data = make([]byte, GPIO_SIZE)
	copy(n.data, g.data)
	return &n
}

func newGPIO() *gpio {
	g := gpio{
		data:       make([]byte, GPIO_SIZE),
		dataOrigin: GPIO_ORIGIN,
		dataMemtop: GPIO_MEMTOP,
	}

	offset := ADDR_IDR_IDX
	val := ADDR_IDR_IDX
	g.data[offset] = uint8(val)
	g.data[offset+1] = uint8(val >> 8)
	g.data[offset+2] = uint8(val >> 16)
	g.data[offset+3] = uint8(val >> 24)

	offset = DATA_IDR_IDX
	val = DATA_IDR_IDX
	g.data[offset] = uint8(val)
	g.data[offset+1] = uint8(val >> 8)
	g.data[offset+2] = uint8(val >> 16)
	g.data[offset+3] = uint8(val >> 24)

	offset = DATA_ODR_IDX
	val = DATA_ODR_IDX
	g.data[offset] = uint8(val)
	g.data[offset+1] = uint8(val >> 8)
	g.data[offset+2] = uint8(val >> 16)
	g.data[offset+3] = uint8(val >> 24)

	offset = DATA_MODER_IDX
	val = DATA_MODER_IDX
	g.data[offset] = uint8(val)
	g.data[offset+1] = uint8(val >> 8)
	g.data[offset+2] = uint8(val >> 16)
	g.data[offset+3] = uint8(val >> 24)

	// default NOP instruction for opcode
	offset = DATA_ODR_IDX
	g.data[offset] = 0xea

	return &g
}
