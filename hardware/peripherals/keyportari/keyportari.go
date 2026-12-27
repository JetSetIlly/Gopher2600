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

package keyportari

import (
	"unicode"
	"unicode/utf8"

	"github.com/jetsetilly/gopher2600/environment"
	"github.com/jetsetilly/gopher2600/hardware/memory/chipbus"
	"github.com/jetsetilly/gopher2600/hardware/riot/ports"
	"github.com/jetsetilly/gopher2600/hardware/riot/ports/plugging"
)

type keyportari struct {
	env     *environment.Environment
	port    plugging.PortID
	bus     ports.PeripheralBus
	periph  ports.Peripheral
	keydown bool

	// the keyportari acts as the PeripheralBus for the child peripheral. the most recent values
	// written by the keyportari and by the child are kept separately and combined (ANDed)
	// before being written to the real bus. both values use the upper nibble convention of
	// PeripheralBus.WriteSWCHx()
	//
	// while a key is down the child's SWCHx writes are held back entirely (so that, for example, a
	// paddle fire button can't corrupt the key bits) and are written out when the key is released
	swchKP    uint8
	swchChild uint8
}

func newKeyportari(env *environment.Environment, port plugging.PortID, bus ports.PeripheralBus) keyportari {
	return keyportari{
		env:       env,
		port:      port,
		bus:       bus,
		swchKP:    0xff,
		swchChild: 0xff,
	}
}

// plugDefault plugs the default child peripheral into the shim. it must be called once the
// keyportari is at its final address because the child is plumbed to the keyportari itself
func (kp *keyportari) plugDefault() {
	kp.Plug(ports.NewPeripheralNone(kp.env, kp.port, kp))
}

// Plug implements plugging.PeripheralShim
func (kp *keyportari) Plug(periph ports.Peripheral) {
	kp.periph = periph
	kp.swchChild = 0xff
	if kp.periph != nil {
		// route all bus writes by the child through the keyportari
		kp.periph.Plumb(kp)
	}
	kp.flush()
}

// WriteSWCHx implements the ports.PeripheralBus interface for the child peripheral
func (kp *keyportari) WriteSWCHx(id plugging.PortID, data uint8) {
	if id != kp.port {
		kp.bus.WriteSWCHx(id, data)
		return
	}
	kp.swchChild = data
	if !kp.keydown {
		kp.bus.WriteSWCHx(kp.port, kp.swchKP&kp.swchChild)
	}
}

// WriteINPTx implements the ports.PeripheralBus interface for the child peripheral. INPTx
// shares no bits with the keyportari data so writes are always passed through. holding them back
// would freeze paddle values (including VBLANK grounding) for as long as a key is held
func (kp *keyportari) WriteINPTx(inptx chipbus.Register, data uint8) {
	kp.bus.WriteINPTx(inptx, data)
}

// flush writes the combined state of the keyportari and the child to the real bus
func (kp *keyportari) flush() {
	if kp.keydown {
		kp.bus.WriteSWCHx(kp.port, kp.swchKP)
		return
	}
	kp.bus.WriteSWCHx(kp.port, kp.swchKP&kp.swchChild)
}

// setKeydown changes the keydown state, flushing the child state to the bus on release
func (kp *keyportari) setKeydown(down bool) {
	kp.keydown = down
	kp.flush()
}

// Periph implements plugging.PeripheralShim
func (kp *keyportari) Periph() ports.Peripheral {
	return kp.periph
}

// ShimID implements plugging.PeripheralShim
func (kp *keyportari) ShimID() plugging.PeripheralID {
	return plugging.PeriphKeyportari
}

func (kp *keyportari) String() string {
	if kp.periph != nil {
		return kp.periph.String()
	}
	return "keyportari"
}

func (kp *keyportari) Reset() {
	if kp.periph != nil {
		kp.periph.Reset()
	}
	kp.swchKP = 0xff
	kp.setKeydown(false)
}

func (kp *keyportari) Unplug() {
	if kp.periph != nil {
		kp.periph.Unplug()
	}
	kp.bus.WriteSWCHx(kp.port, 0xf0)
}

// keyportari does not have a Snapshot() function because it doesn't work well when it is embedded.
// a snapshot would just take a snapshot of the embedded type when want we want is a snapshot of the
// containing type too

func (kp *keyportari) Plumb(bus ports.PeripheralBus) {
	kp.bus = bus
	if kp.periph != nil {
		kp.periph.Plumb(kp)
	}
}

func (kp *keyportari) PortID() plugging.PortID {
	return kp.port
}

func (kp *keyportari) ID() plugging.PeripheralID {
	if kp.periph == nil {
		return plugging.PeriphNone
	}
	return kp.periph.ID()
}

func (kp *keyportari) HandleEvent(event ports.Event, data ports.EventData) (bool, error) {
	if kp.periph != nil {
		return kp.periph.HandleEvent(event, data)
	}
	return false, nil
}

func (kp *keyportari) Update(data chipbus.ChangedRegister) bool {
	if kp.periph != nil {
		return kp.periph.Update(data)
	}
	return false
}

func (kp *keyportari) Step() {
	if kp.periph != nil {
		kp.periph.Step()
	}
}

func (kp *keyportari) IsActive() bool {
	if kp.periph != nil {
		return kp.keydown || kp.periph.IsActive()
	}
	return kp.keydown
}

func (kp *keyportari) isPrint(key string) (rune, bool) {
	if len(key) != 1 {
		return ' ', false
	}
	r, sz := utf8.DecodeRuneInString(key)
	if sz > 1 {
		return ' ', false
	}
	return r, unicode.IsPrint(r)
}

func (kp *keyportari) writeSWCHx(v uint8) {
	switch kp.port {
	case plugging.PortLeft:
		kp.swchKP = v | 0x0f
	case plugging.PortRight:
		kp.swchKP = (v << 4) | 0x0f
	default:
		return
	}
	kp.flush()
}
