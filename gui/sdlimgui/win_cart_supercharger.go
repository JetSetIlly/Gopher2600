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

package sdlimgui

import (
	"fmt"

	"github.com/jetsetilly/gopher2600/hardware/memory/cartridge/supercharger"
	"github.com/jetsetilly/imgui-go/v5"
)

const winSuperchargerRegistersID = "Supercharger Registers"

type winSuperchargerRegisters struct {
	debuggerWin

	img *SdlImgui

	width float32
}

func newWinSuperchargerRegisters(img *SdlImgui) (window, error) {
	win := &winSuperchargerRegisters{
		img: img,
	}

	return win, nil
}

func (win *winSuperchargerRegisters) init() {
}

func (win *winSuperchargerRegisters) id() string {
	return winSuperchargerRegistersID
}

func (win *winSuperchargerRegisters) debuggerDraw() bool {
	if !win.debuggerOpen {
		return false
	}

	// do not open window if there is no cartridge registers bus available
	bus := win.img.cache.VCS.Mem.Cart.GetRegistersBus()
	if bus == nil {
		return false
	}
	regs, ok := bus.GetRegisters().(supercharger.Registers)
	if !ok {
		return false
	}

	imgui.SetNextWindowPosV(imgui.Vec2{X: 203, Y: 134}, imgui.ConditionFirstUseEver, imgui.Vec2{X: 0, Y: 0})
	if imgui.BeginV(win.debuggerID(win.id()), &win.debuggerOpen, imgui.WindowFlagsAlwaysAutoResize) {
		win.draw(regs)
	}

	win.debuggerGeom.update()
	imgui.End()

	return true
}

func (win *winSuperchargerRegisters) draw(regs supercharger.Registers) {
	val := fmt.Sprintf("%02x", regs.Value)
	imguiLabel(lit("Value"))
	if imguiHexInput("##value", 2, &val) {
		win.img.dbg.PushFunction(func() {
			b := win.img.dbg.VCS().Mem.Cart.GetRegistersBus()
			b.PutRegister("value", val)
		})
	}

	imgui.SameLine()

	if regs.LastWriteAddress != 0x0000 {
		imgui.Text(litf("last write $%02x to $%04x", regs.LastWriteValue, regs.LastWriteAddress))
	} else {
		imgui.Text(lit("no writes yet"))
	}

	imgui.Spacing()

	imgui.PushItemWidth(250.0)
	delay := int32(regs.Delay)
	if imgui.SliderInt(lit("Delay"), &delay, 1, 6) {
		win.img.dbg.PushFunction(func() {
			b := win.img.dbg.VCS().Mem.Cart.GetRegistersBus()
			b.PutRegister("delay", fmt.Sprintf("%d", delay))
		})
	}
	imgui.PopItemWidth()

	imguiSeparator()

	rw := regs.RAMwrite
	imguiLabel(lit("RAM Write"))
	if imgui.Checkbox("##ramwrite", &rw) {
		win.img.dbg.PushFunction(func() {
			b := win.img.dbg.VCS().Mem.Cart.GetRegistersBus()
			b.PutRegister("ramwrite", fmt.Sprintf("%v", rw))
		})
	}

	imgui.SameLine()

	rp := regs.ROMpower
	imguiLabel(lit("ROM Power"))
	if imgui.Checkbox("##rompower", &rp) {
		win.img.dbg.PushFunction(func() {
			b := win.img.dbg.VCS().Mem.Cart.GetRegistersBus()
			b.PutRegister("rompower", fmt.Sprintf("%v", rp))
		})
	}

	imgui.SameLine()
	win.width = imgui.CursorPosX()

	imguiSeparator()

	banking := regs.BankingMode

	setBanking := func(v int) {
		win.img.dbg.PushFunction(func() {
			b := win.img.dbg.VCS().Mem.Cart.GetRegistersBus()
			b.PutRegister("bankingmode", fmt.Sprintf("%v", v))
		})
	}

	if imgui.SelectableV(fmt.Sprintf("  %[1]s 3   BIOS", lit("RAM")), banking == 0, 0, imgui.Vec2{X: 0, Y: 0}) {
		setBanking(0)
	}
	if imgui.SelectableV(fmt.Sprintf("  %[1]s 1   BIOS", lit("RAM")), banking == 1, 0, imgui.Vec2{X: 0, Y: 0}) {
		setBanking(1)
	}
	if imgui.SelectableV(fmt.Sprintf("  %[1]s 3   %[1]s 1", lit("RAM")), banking == 2, 0, imgui.Vec2{X: 0, Y: 0}) {
		setBanking(2)
	}
	if imgui.SelectableV(fmt.Sprintf("  %[1]s 1   %[1]s 3", lit("RAM")), banking == 3, 0, imgui.Vec2{X: 0, Y: 0}) {
		setBanking(3)
	}
	if imgui.SelectableV(fmt.Sprintf("  %[1]s 3   BIOS", lit("RAM")), banking == 4, 0, imgui.Vec2{X: 0, Y: 0}) {
		setBanking(4)
	}
	if imgui.SelectableV(fmt.Sprintf("  %[1]s 2   BIOS", lit("RAM")), banking == 5, 0, imgui.Vec2{X: 0, Y: 0}) {
		setBanking(5)
	}
	if imgui.SelectableV(fmt.Sprintf("  %[1]s 3   %[1]s 2", lit("RAM")), banking == 6, 0, imgui.Vec2{X: 0, Y: 0}) {
		setBanking(6)
	}
	if imgui.SelectableV(fmt.Sprintf("  %[1]s 2   %[1]s 3", lit("RAM")), banking == 7, 0, imgui.Vec2{X: 0, Y: 0}) {
		setBanking(7)
	}
}
