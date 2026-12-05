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

package keyportari_test

import (
	"testing"

	"github.com/jetsetilly/gopher2600/hardware/memory/chipbus"
	"github.com/jetsetilly/gopher2600/hardware/peripherals/controllers"
	"github.com/jetsetilly/gopher2600/hardware/peripherals/keyportari"
	"github.com/jetsetilly/gopher2600/hardware/riot/ports"
	"github.com/jetsetilly/gopher2600/hardware/riot/ports/plugging"
)

// mockMem is a minimal chipbus.Memory
type mockMem struct {
	regs map[chipbus.Register]uint8
}

func newMockMem() *mockMem {
	return &mockMem{regs: make(map[chipbus.Register]uint8)}
}

func (m *mockMem) SetPokeNotify(chipbus.PokeNotify)           {}
func (m *mockMem) ChipWrite(reg chipbus.Register, data uint8) { m.regs[reg] = data }
func (m *mockMem) ChipRefer(reg chipbus.Register) uint8       { return m.regs[reg] }
func (m *mockMem) LastReadAddress() (bool, uint16)            { return false, 0 }

type harness struct {
	t    *testing.T
	p    *ports.Ports
	riot *mockMem
	tia  *mockMem
}

func newHarness(t *testing.T) *harness {
	h := &harness{t: t, riot: newMockMem(), tia: newMockMem()}
	h.p = ports.NewPorts(nil, h.riot, h.tia)
	return h
}

func (h *harness) plug(port plugging.PortID, f ports.NewPeripheral) {
	h.t.Helper()
	if err := h.p.Plug(port, f); err != nil {
		h.t.Fatal(err)
	}
}

func (h *harness) event(ev ports.Event, d ports.EventData) {
	h.t.Helper()
	for _, port := range []plugging.PortID{plugging.PortLeft, plugging.PortRight} {
		if _, err := h.p.HandleInputEvent(ports.InputEvent{Port: port, Ev: ev, D: d}); err != nil {
			h.t.Fatal(err)
		}
	}
}

// typeKey sends the same sequence of events that the GUI does for a key press: down, text (for
// printable keys) and then up. check is called while the key is held, after steps calls to Step()
func (h *harness) typeKey(key string, text string, steps int, check func()) {
	h.t.Helper()
	h.event(ports.KeyportariDown, ports.EventDataKeyportari{Key: key})
	if text != "" {
		h.event(ports.KeyportariText, ports.EventDataKeyportari{Key: text})
	}
	for range steps {
		h.p.Step()
	}
	check()
	h.event(ports.KeyportariUp, ports.EventDataKeyportari{Key: key})
}

func (h *harness) swcha() uint8 {
	return h.riot.ChipRefer(chipbus.SWCHA)
}

func (h *harness) expectSWCHA(want uint8, context string) {
	h.t.Helper()
	if got := h.swcha(); got != want {
		h.t.Errorf("%s: SWCHA = %#02x, want %#02x", context, got, want)
	}
}

// plugging paddles before keyportari and plugging them after should both work. the left port
// carries the high nibble of the ASCII value and the right port the low nibble
func TestASCIIWithPaddles(t *testing.T) {
	orders := map[string]func(h *harness){
		"paddles then keyportari": func(h *harness) {
			h.plug(plugging.PortLeft, controllers.NewStick)
			h.plug(plugging.PortRight, controllers.NewStick)
			h.plug(plugging.PortLeft, controllers.NewPaddles)
			h.plug(plugging.PortLeft, keyportari.NewKeyportariASCII)
			h.plug(plugging.PortRight, keyportari.NewKeyportariASCII)
		},
		"keyportari then paddles": func(h *harness) {
			h.plug(plugging.PortLeft, controllers.NewStick)
			h.plug(plugging.PortRight, controllers.NewStick)
			h.plug(plugging.PortLeft, keyportari.NewKeyportariASCII)
			h.plug(plugging.PortRight, keyportari.NewKeyportariASCII)
			h.plug(plugging.PortLeft, controllers.NewPaddles)
		},
	}

	for name, setup := range orders {
		t.Run(name, func(t *testing.T) {
			h := newHarness(t)
			setup(h)

			if id := h.p.LeftPlayer.ID(); id != plugging.PeriphPaddles {
				t.Fatalf("left port child is %v, want paddles", id)
			}

			keys := []struct {
				key, text string
				want      uint8
			}{
				{"A", "A", 'A'},
				{"z", "z", 'z'},
				{"Return", "", 0x0d},
				{"Backspace", "", 0x08},
				{"Up", "", 0x0b},
				{"Down", "", 0x0a},
				{"Left", "", 0x04},
				{"Right", "", 0x15},
			}
			for _, k := range keys {
				h.typeKey(k.key, k.text, 500, func() {
					h.expectSWCHA(k.want, "holding "+k.key)
				})
				h.expectSWCHA(0xff, "released "+k.key)
			}
		})
	}
}

// paddle fire buttons must not corrupt the key while it is held, and must be visible on SWCHA
// once the key is released
func TestASCIIPaddleFireDuringKey(t *testing.T) {
	h := newHarness(t)
	h.plug(plugging.PortLeft, controllers.NewPaddles)
	h.plug(plugging.PortLeft, keyportari.NewKeyportariASCII)
	h.plug(plugging.PortRight, keyportari.NewKeyportariASCII)

	h.typeKey("A", "A", 10, func() {
		if _, err := h.p.HandleInputEvent(ports.InputEvent{Port: plugging.PortLeft, Ev: ports.Fire, D: true}); err != nil {
			t.Fatal(err)
		}
		h.p.Step()
		h.expectSWCHA('A', "fire pressed while key held")
	})

	// paddle 0 fire is bit 7, active low
	h.p.Step()
	h.expectSWCHA(0x7f, "fire still pressed after key released")

	if _, err := h.p.HandleInputEvent(ports.InputEvent{Port: plugging.PortLeft, Ev: ports.Fire, D: false}); err != nil {
		t.Fatal(err)
	}
	h.p.Step()
	h.expectSWCHA(0xff, "fire released")
}

// paddle charging must continue while a key is held
func TestASCIIPaddleChargesDuringKey(t *testing.T) {
	h := newHarness(t)
	h.plug(plugging.PortLeft, controllers.NewPaddles)
	h.plug(plugging.PortLeft, keyportari.NewKeyportariASCII)
	h.plug(plugging.PortRight, keyportari.NewKeyportariASCII)

	before := h.tia.ChipRefer(chipbus.INPT0)
	h.typeKey("A", "A", 5000, func() {
		if after := h.tia.ChipRefer(chipbus.INPT0); after == before {
			t.Errorf("INPT0 did not change while key held (%#02x)", after)
		}
	})
}

// removing keyportari promotes the child back onto the port, connected to the real bus
func TestUnplugKeyportari(t *testing.T) {
	h := newHarness(t)
	h.plug(plugging.PortLeft, controllers.NewPaddles)
	h.plug(plugging.PortLeft, keyportari.NewKeyportariASCII)
	h.plug(plugging.PortRight, keyportari.NewKeyportariASCII)

	// remove keyportari while a key is held. the port lines must not be left holding the key
	h.event(ports.KeyportariDown, ports.EventDataKeyportari{Key: "A"})
	h.event(ports.KeyportariText, ports.EventDataKeyportari{Key: "A"})
	h.plug(plugging.PortLeft, nil)
	h.plug(plugging.PortRight, nil)

	if _, ok := h.p.LeftPlayer.(ports.PeripheralShim); ok {
		t.Fatal("left port is still a shim")
	}
	if id := h.p.LeftPlayer.ID(); id != plugging.PeriphPaddles {
		t.Fatalf("left port is %v, want paddles", id)
	}

	h.p.Step()
	h.expectSWCHA(0xff, "after unplug")

	// paddle fire goes straight to the bus
	if _, err := h.p.HandleInputEvent(ports.InputEvent{Port: plugging.PortLeft, Ev: ports.Fire, D: true}); err != nil {
		t.Fatal(err)
	}
	h.expectSWCHA(0x7f, "fire after unplug")
}

// a snapshot restored via Plumb() must route the child through the restored shim
func TestSnapshot(t *testing.T) {
	h := newHarness(t)
	h.plug(plugging.PortLeft, controllers.NewPaddles)
	h.plug(plugging.PortLeft, keyportari.NewKeyportariASCII)
	h.plug(plugging.PortRight, keyportari.NewKeyportariASCII)

	h.event(ports.KeyportariDown, ports.EventDataKeyportari{Key: "A"})
	h.event(ports.KeyportariText, ports.EventDataKeyportari{Key: "A"})

	// snapshot while key is held and restore into fresh memory
	snap := h.p.Snapshot()
	riot, tia := newMockMem(), newMockMem()
	riot.regs[chipbus.SWCHA] = h.swcha()
	snap.Plumb(riot, tia)

	// release the key on the original. this must not affect the snapshot
	h.event(ports.KeyportariUp, ports.EventDataKeyportari{Key: "A"})

	for range 100 {
		snap.Step()
	}
	if got := riot.ChipRefer(chipbus.SWCHA); got != 'A' {
		t.Errorf("snapshot SWCHA = %#02x, want %#02x", got, 'A')
	}
	if riot.ChipRefer(chipbus.SWCHA) == h.swcha() {
		t.Errorf("snapshot and original share SWCHA state")
	}
}
