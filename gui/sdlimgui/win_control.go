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

	"github.com/jetsetilly/gopher2600/coprocessor/developer/yield"
	"github.com/jetsetilly/gopher2600/debugger/govern"
	"github.com/jetsetilly/gopher2600/gui/fonts"

	"github.com/jetsetilly/imgui-go/v5"
)

const winControlID = "Control"

type winControl struct {
	debuggerWin
	repeaterButton
	img *SdlImgui

	frameStep        int
	frameText        string
	frameCommand     string
	frameBackCommand string
}

func newWinControl(img *SdlImgui) (window, error) {
	win := &winControl{
		repeaterButton: repeaterButton{img: img},
		img:            img,
		frameStep:      -1,
	}
	win.debuggerGeom.noFocusTracking = true
	return win, nil
}

func (win *winControl) init() {
}

func (win *winControl) id() string {
	return winControlID
}

func (win *winControl) debuggerDraw() bool {
	if !win.debuggerOpen {
		return false
	}

	imgui.SetNextWindowPosV(imgui.Vec2{X: 699, Y: 45}, imgui.ConditionFirstUseEver, imgui.Vec2{X: 0, Y: 0})
	imgui.SetNextWindowSize(imgui.Vec2{X: imguiTextWidth(36), Y: -1})
	if imgui.BeginV(win.debuggerID(win.id()), &win.debuggerOpen, imgui.WindowFlagsNone) {
		win.setFrameAmount(win.img.prefs.frameStepCount.Get().(int), false)
		win.draw()
	}

	win.debuggerGeom.update()
	imgui.End()

	return true
}

func (win *winControl) draw() {
	// running
	win.drawRunButton()

	// stepping
	imgui.Spacing()
	win.drawStep()

	// fps
	imguiSeparator()
	win.drawFPS()

	// mouse capture button
	imguiSeparator()
	win.drawMouseCapture()
}

func (win *winControl) drawRunButton() {
	dim := imgui.Vec2{X: imguiRemainingWinWidth(), Y: imgui.FrameHeight()}
	if win.img.dbg.State() == govern.Running {
		if imguiColourButton(win.img.cols.False, iconText(lit("Halt"), fonts.Halt), dim) {
			win.img.term.pushCommand("HALT")
		}
	} else {
		if imguiColourButton(win.img.cols.True, iconText(lit("Run"), fonts.Run), dim) {
			win.img.term.pushCommand("RUN")
		}
	}
}

func (win *winControl) setFrameAmount(n int, setPrefs bool) {
	// always do this step because the locale might have changed. this function used to compare n
	// with the current win.frameStep and returning early if the value hadn't changed
	win.frameStep = n
	if setPrefs {
		win.img.prefs.frameStepCount.Set(n)
	}
	switch win.frameStep {
	case 0, 1:
		win.frameText = lit("Frame")
		win.frameCommand = "STEP FRAME"
		win.frameBackCommand = "REWIND -1"
	case 2:
		win.frameText = litf("Frame [+%d]", win.frameStep)
		win.frameCommand = "STEP FRAME; STEP FRAME"
		win.frameBackCommand = "REWIND -2"
	case 3:
		win.frameText = litf("Frame [+%d]", win.frameStep)
		win.frameCommand = "STEP FRAME; STEP FRAME; STEP FRAME"
		win.frameBackCommand = "REWIND -3"
	default:
		panic("setFrameAmount() only allows values of 1, 2 or 3")
	}
}

const controlContextMenu = "controlContextMenu"

func (win *winControl) drawStep() {
	fillWidth := imgui.Vec2{X: -1, Y: imgui.FrameHeight()}

	if imgui.BeginTable("##step", 2) {
		imgui.TableSetupColumnV("##stepframescanline0", imgui.TableColumnFlagsWidthFixed, imguiDivideWinWidth(2), 0)
		imgui.TableSetupColumnV("##stepframescanline1", imgui.TableColumnFlagsWidthFixed, imguiDivideWinWidth(2), 1)
		imgui.TableNextRow()

		// step button
		imgui.BeginGroup()
		imgui.TableNextColumn()
		win.repeatButton(iconText("##Step", fonts.BackArrowDouble), func() {
			if win.img.dbg.State() == govern.Paused {
				win.img.term.pushCommand("STEP BACK")
			}
		})

		imgui.SameLineV(0.0, 0.0)
		win.repeatButtonV(lit("Step"), func() {
			if win.img.dbg.State() == govern.Paused {
				win.img.term.pushCommand("STEP")
			}
		}, fillWidth)
		imgui.EndGroup()

		imgui.TableNextColumn()

		imgui.SetNextItemWidth(-1)
		imguiComboBoxV("##quantum", lit(win.img.dbg.Quantum().String()), func() {
			if imgui.Selectable(lit(govern.QuantumInstruction.String())) {
				win.img.term.pushCommand("QUANTUM INSTRUCTION")
			}
			if imgui.Selectable(lit(govern.QuantumCycle.String())) {
				win.img.term.pushCommand("QUANTUM CYCLE")
			}
			if imgui.Selectable(lit(govern.QuantumClock.String())) {
				win.img.term.pushCommand("QUANTUM CLOCK")
			}
		}, false)

		imgui.EndTable()
	}

	win.repeatButtonV(iconText(lit("Step Over"), fonts.StepOver), func() {
		if win.img.dbg.State() == govern.Paused {
			win.img.term.pushCommand("STEP OVER")
		}
	}, fillWidth)

	if imgui.BeginTable("##stepframescanline", 2) {
		imgui.TableSetupColumnV("##stepframescanline0", imgui.TableColumnFlagsWidthFixed, imguiDivideWinWidth(2), 0)
		imgui.TableSetupColumnV("##stepframescanline1", imgui.TableColumnFlagsWidthFixed, imguiDivideWinWidth(2), 1)
		imgui.TableNextRow()
		imgui.TableNextColumn()

		imgui.BeginGroup()
		win.repeatButton(iconText("##Frame", fonts.UpArrowDouble), func() {
			if win.img.dbg.State() == govern.Paused {
				win.img.term.pushCommand(win.frameBackCommand)
			}
		})
		imgui.SameLineV(0.0, 0.0)
		win.repeatButtonV(win.frameText, func() {
			if win.img.dbg.State() == govern.Paused {
				win.img.term.pushCommand(win.frameCommand)
			}
		}, fillWidth)
		imgui.EndGroup()

		if imgui.IsItemHovered() && imgui.IsMouseClicked(1) {
			imgui.OpenPopup(controlContextMenu)
		}
		if imgui.BeginPopup(controlContextMenu) {
			imgui.Text(lit("Number of frames"))
			imgui.Spacing()
			imgui.Separator()
			imgui.Spacing()
			if imgui.MenuItemV(lit("One"), "", win.frameStep == 1, true) {
				win.setFrameAmount(1, true)
			}
			if imgui.MenuItemV(lit("Two"), "", win.frameStep == 2, true) {
				win.setFrameAmount(2, true)
			}
			if imgui.MenuItemV(lit("Three"), "", win.frameStep == 3, true) {
				win.setFrameAmount(3, true)
			}
			imgui.EndPopup()
		}

		imgui.TableNextColumn()

		imgui.BeginGroup()
		win.repeatButton(iconText("##Scanline", fonts.UpArrow), func() {
			if win.img.dbg.State() == govern.Paused {
				win.img.term.pushCommand("STEP BACK SCANLINE")
			}
		})
		imgui.SameLineV(0.0, 0.0)
		win.repeatButtonV(lit("Scanline"), func() {
			if win.img.dbg.State() == govern.Paused {
				win.img.term.pushCommand("STEP SCANLINE")
			}
		}, fillWidth)
		imgui.EndGroup()

		imgui.EndTable()
	}

	win.img.dbg.CoProcDev.BorrowYieldState(func(yld *yield.State) {
		if yld == nil {
			return
		}
		if yld.Reason.UserInitiated() {
			imgui.Spacing()
			imgui.Separator()
			imgui.Spacing()
			id := win.img.cache.VCS.Mem.Cart.GetCoProc().ProcessorID()
			win.repeatButtonV(litf("%s Step Instruction", id), func() {
				if win.img.dbg.State() == govern.Paused {
					win.img.term.pushCommand("COPROC STEP")
				}
			}, fillWidth)
		}
	})
}

func (win *winControl) drawFPS() {
	ideal := win.img.dbg.VCS().TV.GetIdealFPS()
	actual, _ := win.img.dbg.VCS().TV.GetActualFPS()
	frameInfo := win.img.cache.TV.GetFrameInfo()

	imgui.Text(lit("Performance"))
	imgui.Spacing()

	w := imguiRemainingWinWidth()
	imgui.PushItemWidth(w)
	defer imgui.PopItemWidth()

	// fps slider
	if imgui.SliderFloatV("##fps", &ideal, 1, 100, "%.0f fps", imgui.SliderFlagsNone) {
		win.img.dbg.PushFunction(func() { win.img.dbg.VCS().TV.SetFPS(ideal) })
	}

	// reset to specification rate on right mouse click
	if imgui.IsItemHoveredV(imgui.HoveredFlagsAllowWhenDisabled) && imgui.IsMouseDown(1) {
		win.img.dbg.PushFunction(func() { win.img.dbg.VCS().TV.SetFPS(-1) })
	}

	imgui.Spacing()
	if win.img.dbg.State() == govern.Running {
		if actual <= ideal*0.95 {
			imgui.Text(lit("running below requested FPS"))
		} else if actual > ideal*1.05 {
			imgui.Text(lit("running above requested FPS"))
		} else {
			imgui.Text(lit("running at requested FPS"))
		}
	} else if ideal < frameInfo.Spec.RefreshRate*0.95 {
		imgui.Text(fmt.Sprintf(lit("below ideal frequency of %.0fHz"), frameInfo.Spec.RefreshRate))
	} else if ideal > frameInfo.Spec.RefreshRate*1.05 {
		imgui.Text(fmt.Sprintf(lit("above ideal frequency of %.0fHz"), frameInfo.Spec.RefreshRate))
	} else {
		imgui.Text(fmt.Sprintf(lit("ideal frequency %.0fHz"), frameInfo.Spec.RefreshRate))
	}
}

func (win *winControl) drawMouseCapture() {
	imgui.BeginGroup()
	imgui.AlignTextToFramePadding()
	imgui.Text(string(fonts.Mouse))
	imgui.SameLine()
	if win.img.wm.dbgScr.isCaptured {
		imgui.AlignTextToFramePadding()
		label := lit("RMB to release input")
		if win.img.dbg.State() == govern.Running {
			label = lit("RMB to halt & release input")
		}
		imgui.Text(label)
	} else {
		label := lit("Capture input & run")
		if win.img.dbg.State() == govern.Running {
			label = lit("Capture input & continue")
		}
		if imgui.Button(label) {
			win.img.setCapturedRunning(true)
		}
	}
	imgui.EndGroup()
}
