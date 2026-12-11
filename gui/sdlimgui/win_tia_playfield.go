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
	"strconv"

	"github.com/jetsetilly/gopher2600/hardware/tia/video"
	"github.com/jetsetilly/imgui-go/v5"
)

func (win *winTIA) drawPlayfield() {
	playfield := win.img.cache.VCS.TIA.Video.Playfield
	player0 := win.img.cache.VCS.TIA.Video.Player0
	player1 := win.img.cache.VCS.TIA.Video.Player1

	// which PFx register is being used and the index into that register
	// used for drawing the index pointer
	pfx, pfxIdx, scanlineIdx := playfield.Indexes()

	imgui.Spacing()

	// foreground color indicator. when clicked popup palette is requested. on
	// selection in palette, missile color is changed too
	imgui.BeginGroup()

	imguiLabel(lit("Foreground"))
	fgCol := playfield.ForegroundColor
	if win.img.imguiTVColourSwatch(fgCol, 0.75) {
		win.popupPalette.request(&fgCol, func() {
			win.img.dbg.PushFunction(func() {
				realPlayfield := win.img.dbg.VCS().TIA.Video.Playfield
				realPlayfield.ForegroundColor = fgCol
				realBall := win.img.dbg.VCS().TIA.Video.Ball
				realBall.Color = fgCol
			})
		})
	}

	imgui.SameLine()

	// background color indicator. when clicked popup palette is requested
	imguiLabel(lit("Background"))
	bgCol := playfield.BackgroundColor
	if win.img.imguiTVColourSwatch(bgCol, 0.75) {
		win.popupPalette.request(&bgCol, func() {
			win.img.dbg.PushFunction(func() {
				realPlayfield := win.img.dbg.VCS().TIA.Video.Playfield
				realPlayfield.BackgroundColor = bgCol
			})
		})
	}
	imgui.EndGroup()

	imgui.Spacing()
	imgui.Spacing()

	// playfield control bits
	imgui.BeginGroup()
	imguiLabel(lit("Reflected"))
	ref := playfield.Reflected
	if imgui.Checkbox("##reflected", &ref) {
		win.img.dbg.PushFunction(func() {
			pf := win.img.dbg.VCS().TIA.Video.Playfield
			ctrlpf := pf.Ctrlpf & ^video.CTRLPFReflectedMask
			if ref {
				ctrlpf |= video.CTRLPFReflectedMask
			}
			pf.SetCTRLPF(ctrlpf, true)
		})
	}
	imgui.SameLine()
	imguiLabel(lit("Scoremode"))
	sm := playfield.Scoremode
	if imgui.Checkbox("##scoremode", &sm) {
		win.img.dbg.PushFunction(func() {
			pf := win.img.dbg.VCS().TIA.Video.Playfield
			ctrlpf := pf.Ctrlpf & ^video.CTRLPFScoremodeMask
			if sm {
				ctrlpf |= video.CTRLPFScoremodeMask
			}
			pf.SetCTRLPF(ctrlpf, true)
		})
	}
	imgui.SameLine()
	imguiLabel(lit("Priority"))
	pri := playfield.Priority
	if imgui.Checkbox("##priority", &pri) {
		win.img.dbg.PushFunction(func() {
			pf := win.img.dbg.VCS().TIA.Video.Playfield
			ctrlpf := pf.Ctrlpf & ^video.CTRLPFPriorityMask
			if pri {
				ctrlpf |= video.CTRLPFPriorityMask
			}
			pf.SetCTRLPF(ctrlpf, true)
		})
	}

	imgui.SameLine()
	imguiLabel("CTRLPF")
	imgui.SameLine()
	ctrlpf := fmt.Sprintf("%02x", playfield.Ctrlpf)
	if imguiHexInput("##ctrlpf", 2, &ctrlpf) {
		if v, err := strconv.ParseUint(ctrlpf, 16, 8); err == nil {
			win.img.dbg.PushFunction(func() {
				// update ball copy of CTRLPF too in addition to the playfield copy
				realPlayfield := win.img.dbg.VCS().TIA.Video.Playfield
				realPlayfield.SetCTRLPF(uint8(v), true)
				realBall := win.img.dbg.VCS().TIA.Video.Ball
				realBall.SetCTRLPF(uint8(v))
			})
		}
	}
	imgui.EndGroup()

	imgui.Spacing()
	imgui.Spacing()

	// playfield data
	imgui.BeginGroup()
	imguiLabel("PF0")
	imgui.SameLine()
	seq := newDrawlistSequence(imgui.Vec2{X: imgui.FrameHeight(), Y: imgui.FrameHeight()}, false)
	pf0d := playfield.PF0
	for i := range 4 {
		var col uint8
		if (pf0d<<i)&0x80 == 0x80 {
			col = playfield.ForegroundColor
		} else {
			col = playfield.BackgroundColor
			seq.nextItemDepressed = true
		}
		if seq.rectFill(win.img.getTVColour(col)) {
			pf0d ^= 0x80 >> i
			win.img.dbg.PushFunction(func() {
				realPlayfield := win.img.dbg.VCS().TIA.Video.Playfield
				realPlayfield.SetPF0(pf0d)
			})
		}
		seq.sameLine()
	}
	seq.end()
	if playfield.Region != video.RegionOffScreen && pfx == 0 {
		win.drawPlayfieldIndexPointer(pfxIdx, seq)
	}

	imgui.SameLine()
	imguiLabel("PF1")
	imgui.SameLine()
	seq.start()
	pf1d := playfield.PF1
	for i := range 8 {
		var col uint8
		if (pf1d<<i)&0x80 == 0x80 {
			col = playfield.ForegroundColor
		} else {
			col = playfield.BackgroundColor
			seq.nextItemDepressed = true
		}
		if seq.rectFill(win.img.getTVColour(col)) {
			pf1d ^= 0x80 >> i
			win.img.dbg.PushFunction(func() {
				realPlayfield := win.img.dbg.VCS().TIA.Video.Playfield
				realPlayfield.SetPF1(pf1d)
			})
		}
		seq.sameLine()
	}
	seq.end()
	if playfield.Region != video.RegionOffScreen && pfx == 1 {
		win.drawPlayfieldIndexPointer(pfxIdx, seq)
	}

	imgui.SameLine()
	imguiLabel("PF2")
	imgui.SameLine()
	seq.start()
	pf2d := playfield.PF2
	for i := range 8 {
		var col uint8
		if (pf2d<<i)&0x80 == 0x80 {
			col = playfield.ForegroundColor
		} else {
			col = playfield.BackgroundColor
			seq.nextItemDepressed = true
		}
		if seq.rectFill(win.img.getTVColour(col)) {
			pf2d ^= 0x80 >> i
			win.img.dbg.PushFunction(func() {
				realPlayfield := win.img.dbg.VCS().TIA.Video.Playfield
				realPlayfield.SetPF2(pf2d)
			})
		}
		seq.sameLine()
	}
	seq.end()
	if playfield.Region != video.RegionOffScreen && pfx == 2 {
		win.drawPlayfieldIndexPointer(pfxIdx, seq)
	}

	imgui.EndGroup()

	imgui.Spacing()
	imgui.Spacing()

	// playfield data for the scanline
	imgui.BeginGroup()
	imguiLabel(lit("Scanline"))

	seq = newDrawlistSequence(imgui.Vec2{X: imgui.FrameHeight() * 0.5, Y: imgui.FrameHeight()}, false)

	// first half of the playfield
	for _, v := range *playfield.LeftData {
		var col uint8
		if v {
			if playfield.Scoremode {
				col = player0.Color
			} else {
				col = playfield.ForegroundColor
			}
		} else {
			col = playfield.BackgroundColor
		}
		seq.rectFill(win.img.getTVColour(col))
		seq.sameLine()
	}

	// second half of the playfield
	for _, v := range *playfield.RightData {
		var col uint8
		if v {
			if playfield.Scoremode {
				col = player1.Color
			} else {
				col = playfield.ForegroundColor
			}
		} else {
			col = playfield.BackgroundColor
		}
		seq.rectFill(win.img.getTVColour(col))
		seq.sameLine()
	}
	seq.end()
	if playfield.Region != video.RegionOffScreen {
		win.drawPlayfieldIndexPointer(scanlineIdx, seq)
	}
	imgui.EndGroup()

	if playfield.Scoremode {
		imgui.Spacing()
		imgui.Spacing()
		imgui.Text(lit("(the scoremode flag affects the color of the playfield)"))
	}
}

func (win *winTIA) drawPlayfieldIndexPointer(idx int, seq *drawlistSequence) {
	p1 := imgui.Vec2{
		X: seq.offsetX(idx),
		Y: imgui.CursorScreenPos().Y,
	}

	dl := imgui.WindowDrawList()
	dl.AddCircleFilled(p1, imgui.FontSize()*0.20, win.img.cols.tiaPointer)
}
