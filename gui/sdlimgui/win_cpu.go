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

	"github.com/jetsetilly/gopher2600/debugger/govern"
	"github.com/jetsetilly/gopher2600/gui/fonts"

	"github.com/jetsetilly/imgui-go/v5"
)

const winCPUID = "CPU"

type winCPU struct {
	debuggerWin
	img *SdlImgui
}

func newWinCPU(img *SdlImgui) (window, error) {
	win := &winCPU{
		img: img,
	}
	return win, nil
}

const statusRegisterNumColumns = 7

func (win *winCPU) init() {
}

func (win *winCPU) id() string {
	return winCPUID
}

func (win *winCPU) debuggerDraw() bool {
	if !win.debuggerOpen {
		return false
	}

	imgui.SetNextWindowPosV(imgui.Vec2{X: 836, Y: 315}, imgui.ConditionFirstUseEver, imgui.Vec2{X: 0, Y: 0})
	if imgui.BeginV(win.debuggerID(win.id()), &win.debuggerOpen, imgui.WindowFlagsAlwaysAutoResize) {
		win.draw()
	}

	win.debuggerGeom.update()
	imgui.End()

	return true
}

func (win *winCPU) draw() {
	imgui.BeginGroup()

	imgui.PushStyleVarFloat(imgui.StyleVarFrameRounding, readOnlyButtonRounding)
	if win.img.cache.VCS.CPU.Jammed {
		lbl := iconText(lit("Jammed"), fonts.CPUJammed)
		dim := imgui.Vec2{X: imgui.ContentRegionAvail().X, Y: imgui.FrameHeight()}
		_ = imguiColourButton(win.img.cols.CPUJAM, lbl, dim)
	} else {
		dim := imgui.Vec2{X: -1, Y: imgui.FrameHeight()}
		_ = imguiBooleanButton(win.img.cols.CPURDY, win.img.cols.CPUNotRDY, win.img.cache.VCS.CPU.RdyFlg, "RDY", dim)
	}
	imgui.PopStyleVar()

	if imgui.BeginTableV("##cpuLayout", 2, imgui.TableFlagsNone, imgui.Vec2{}, 0.0) {
		imgui.TableSetupColumnV("##cpu0", imgui.TableColumnFlagsWidthStretch, 0, 0)
		imgui.TableSetupColumnV("##cpu1", imgui.TableColumnFlagsWidthStretch, 0, 1)

		imgui.TableNextRow()
		imgui.TableNextColumn()
		win.drawRegister(win.img.cache.VCS.CPU.PC)

		imgui.TableNextRow()
		imgui.TableNextColumn()

		win.drawRegister(win.img.cache.VCS.CPU.A)
		imgui.TableNextColumn()
		win.drawRegister(win.img.cache.VCS.CPU.SP)

		imgui.TableNextRow()
		imgui.TableNextColumn()

		win.drawRegister(win.img.cache.VCS.CPU.X)
		imgui.TableNextColumn()
		win.drawRegister(win.img.cache.VCS.CPU.Y)

		imgui.EndTable()
	}

	imgui.Spacing()
	if imgui.CollapsingHeaderV(lab("Status Register"), imgui.TreeNodeFlagsDefaultOpen) {
		if imgui.BeginTable("statusRegister", statusRegisterNumColumns) {
			imgui.TableNextRow()
			imguiCenteredColumn("S")
			imguiCenteredColumn("O")
			imguiCenteredColumn("B")
			imguiCenteredColumn("D")
			imguiCenteredColumn("I")
			imguiCenteredColumn("Z")
			imguiCenteredColumn("C")

			var (
				fgTrue  imgui.Vec4
				fgFalse imgui.Vec4
				bg      imgui.Vec4
			)

			if win.img.prefs.cpuColourStatus.Get().(bool) {
				bg = win.img.cols.TitleBgActive
				fgTrue = win.img.cols.True
				fgFalse = win.img.cols.False
			} else {
				bg = win.img.cols.TitleBgActive
				fgTrue = win.img.cols.Text
				fgFalse = win.img.cols.Text
			}

			sr := win.img.cache.VCS.CPU.Status

			const toggleButtonScaling = 0.85

			imgui.TableNextRow()
			imgui.TableNextColumn()
			if imguiToggleButton("s", &sr.Sign, fgTrue, fgFalse, bg, bg, true, toggleButtonScaling) {
				win.img.term.pushCommand("CPU STATUS TOGGLE S")
			}
			imgui.TableNextColumn()
			if imguiToggleButton("o", &sr.Overflow, fgTrue, fgFalse, bg, bg, true, toggleButtonScaling) {
				win.img.term.pushCommand("CPU STATUS TOGGLE O")
			}
			imgui.TableNextColumn()
			if imguiToggleButton("b", &sr.Break, fgTrue, fgFalse, bg, bg, true, toggleButtonScaling) {
				win.img.term.pushCommand("CPU STATUS TOGGLE B")
			}
			imgui.TableNextColumn()
			if imguiToggleButton("d", &sr.DecimalMode, fgTrue, fgFalse, bg, bg, true, toggleButtonScaling) {
				win.img.term.pushCommand("CPU STATUS TOGGLE D")
			}
			imgui.TableNextColumn()
			if imguiToggleButton("i", &sr.InterruptDisable, fgTrue, fgFalse, bg, bg, true, toggleButtonScaling) {
				win.img.term.pushCommand("CPU STATUS TOGGLE I")
			}
			imgui.TableNextColumn()
			if imguiToggleButton("z", &sr.Zero, fgTrue, fgFalse, bg, bg, true, toggleButtonScaling) {
				win.img.term.pushCommand("CPU STATUS TOGGLE Z")
			}
			imgui.TableNextColumn()
			if imguiToggleButton("c", &sr.Carry, fgTrue, fgFalse, bg, bg, true, toggleButtonScaling) {
				win.img.term.pushCommand("CPU STATUS TOGGLE C")
			}

			imgui.EndTable()
		}
	}

	imgui.Spacing()

	if imgui.CollapsingHeaderV(lab("Last Cycle"), imgui.TreeNodeFlagsDefaultOpen) {
		imgui.Spacing()
		res := win.img.cache.Dbg.LiveDisasmEntry
		if res.Address != "" {
			imgui.PushStyleColor(imgui.StyleColorText, win.img.cols.DisasmAddress)
			imgui.Text(res.Address)

			imgui.SameLine()
			imgui.PushStyleColor(imgui.StyleColorText, win.img.cols.DisasmBank)
			imgui.Text(litf("[bank %d]", res.Bank))

			imgui.PushStyleColor(imgui.StyleColorText, win.img.cols.DisasmOperator)
			imgui.Text(res.Operator)

			imgui.SameLine()
			imgui.PushStyleColor(imgui.StyleColorText, win.img.cols.DisasmOperand)
			imgui.Text(res.Operand.Resolve())

			imgui.PushStyleColor(imgui.StyleColorText, win.img.cols.DisasmCycles)
			imgui.Text(litf("%s cycles", res.Cycles()))

			if !win.img.cache.Dbg.LiveDisasmEntry.Result.Final {
				imgui.SameLine()
				imgui.PushStyleColor(imgui.StyleColorText, win.img.cols.DisasmCycles)

				switch win.img.cache.VCS.TIA.ClocksSinceCycle {
				case 1:
					imgui.Text(fmt.Sprintf("%c", fonts.Paw))
				case 2:
					imgui.Text(fmt.Sprintf("%c", fonts.Paw))
					imgui.SameLineV(0, 4)
					imgui.Text(fmt.Sprintf("%c", fonts.Paw))
				case 3:
					// only show paws for value 3 if we're in QuantumClock mode
					if win.img.dbg.Quantum() == govern.QuantumClock {
						imgui.Text(fmt.Sprintf("%c", fonts.Paw))
						imgui.SameLineV(0, 4)
						imgui.Text(fmt.Sprintf("%c", fonts.Paw))
						imgui.SameLineV(0, 4)
						imgui.Text(fmt.Sprintf("%c", fonts.Paw))
					}
				}
				imgui.PopStyleColor()
			}

			imgui.PopStyleColorV(5)
		} else {
			imgui.PushStyleColor(imgui.StyleColorText, win.img.cols.DisasmNotes)
			imgui.Text(lit("no execution yet"))
			imgui.Text("")
			imgui.Text("")
			imgui.PopStyleColor()
		}
	}

	imgui.EndGroup()

	if imgui.BeginPopupContextItem() {
		v := win.img.prefs.cpuColourStatus.Get().(bool)
		if imgui.Checkbox(lit("Coloured status switches"), &v) {
			win.img.prefs.cpuColourStatus.Set(v)
		}
		imgui.EndPopup()
	}
}

type register interface {
	Label() string
	String() string
	BitWidth() int
}

func (win *winCPU) drawRegister(reg register) {
	if reg == nil {
		return
	}

	label := reg.Label()

	imguiLabel(fmt.Sprintf("% 2s", label))
	imgui.SameLine()

	content := reg.String()
	bitwidth := reg.BitWidth()

	if imguiHexInput(fmt.Sprintf("##%s", label), bitwidth/4, &content) {
		win.img.term.pushCommand(fmt.Sprintf("CPU SET %s 0x%s", reg.Label(), content))
	}
}
