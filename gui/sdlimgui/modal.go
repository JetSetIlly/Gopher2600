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
	"github.com/jetsetilly/gopher2600/gui/fonts"
	"github.com/jetsetilly/gopher2600/hardware/memory/cartridge/plusrom/plusnet"
	"github.com/jetsetilly/gopher2600/logger"
	"github.com/jetsetilly/imgui-go/v5"
)

type modal int

const (
	modalNone modal = iota
	modalPlusROMFirstInstallation
	modalUnsupportedDWARF
	modalElfUndefinedSymbols
)

func (img *SdlImgui) modalDraw() {
	switch img.modal {
	case modalPlusROMFirstInstallation:
		img.modalDrawPlusROMFirstInstallation()
	case modalUnsupportedDWARF:
		img.modalDrawUnsupportedDWARF()
	case modalElfUndefinedSymbols:
		img.modalElfUndefinedSymbols()
	}
}

func (img *SdlImgui) modalActive() bool {
	return img.modal != modalNone
}

func (img *SdlImgui) modalDrawWindow(id string, f func()) {
	imgui.PushStyleVarFloat(imgui.StyleVarWindowBorderSize, 0.0)
	imgui.PushStyleColor(imgui.StyleColorWindowBg, imgui.Vec4{X: 0.1, Y: 0.1, Z: 0.15, W: 0.75})

	w, h := img.plt.windowSize()
	flgs := imgui.WindowFlagsNoMove
	flgs |= imgui.WindowFlagsNoResize
	flgs |= imgui.WindowFlagsNoNav
	flgs |= imgui.WindowFlagsNoTitleBar
	flgs |= imgui.WindowFlagsNoSavedSettings
	flgs |= imgui.WindowFlagsNoInputs

	imgui.SetNextWindowPos(imgui.Vec2{})
	imgui.SetNextWindowSize(imgui.Vec2{X: w, Y: h})

	imgui.BeginV("##modalBackground", nil, flgs)
	defer imgui.End()

	imgui.PopStyleColor()
	imgui.PopStyleVar()

	flgs = imgui.WindowFlagsAlwaysAutoResize
	flgs |= imgui.WindowFlagsNoMove
	flgs |= imgui.WindowFlagsNoCollapse
	flgs |= imgui.WindowFlagsNoSavedSettings

	w, y := img.plt.windowSize()
	pos := imgui.Vec2{X: w / 2, Y: y / 2}
	imgui.SetNextWindowPosV(pos, imgui.ConditionAlways, imgui.Vec2{X: 0.5, Y: 0.5})
	imgui.SetNextWindowFocus()

	if imgui.BeginV(id, nil, flgs) {
		f()
	}
	imgui.End()
}

func (img *SdlImgui) modalElfUndefinedSymbols() {
	img.modalDrawWindow(lab("Undefined Symbols in ELF file"), func() {
		img.imguiLongTextV(lit("MODAL_ELF_UNDEFINED_SYMBOLS"), 64)

		imgui.Spacing()
		imgui.Separator()
		imgui.Spacing()

		sz := imgui.ContentRegionAvail()
		sz.Y = img.fonts.guiSize
		sz.Y += imgui.CurrentStyle().CellPadding().Y * 2
		sz.Y += imgui.CurrentStyle().FramePadding().Y * 2
		if imgui.ButtonV(lit("Continue with 'undefined function' handler"), sz) {
			img.modal = modalNone
		}
	})
}

func (img *SdlImgui) modalDrawUnsupportedDWARF() {
	img.modalDrawWindow(lab("Unsupported DWARF Data"), func() {
		if imgui.BeginTable("##modalDWARFtable", 2) {
			imgui.TableNextRow()

			imgui.TableNextColumn()
			imgui.PushFont(img.fonts.veryLargeFontAwesome)
			imgui.Text(string(fonts.Developer))
			imgui.PopFont()
			imgui.SameLine()
			imgui.Text(" ")

			imgui.TableNextColumn()
			img.imguiLongTextV(lit("MODAL_DWARF_WARNING_1"), 64)
			imgui.Spacing()
			imgui.PushFont(img.fonts.code)
			imgui.Text("    -g3 -gdwarf-4 -gstrict-dwarf")
			imgui.PopFont()
			imgui.Spacing()
			imgui.Spacing()
			img.imguiLongTextV(lit("MODAL_DWARF_WARNING_2"), 64)

			imgui.EndTable()
		}

		imgui.Spacing()
		imgui.Separator()
		imgui.Spacing()
		sz := imgui.ContentRegionAvail()
		sz.Y = img.fonts.guiSize
		sz.Y += imgui.CurrentStyle().CellPadding().Y * 2
		sz.Y += imgui.CurrentStyle().FramePadding().Y * 2
		if imgui.ButtonV(lit("Continue without DWARF data"), sz) {
			img.modal = modalNone
		}
	})
}

func (img *SdlImgui) modalDrawPlusROMFirstInstallation() {
	img.modalDrawWindow(lab("PlusROM First Installation"), func() {
		nick := img.dbg.VCS().Env.Prefs.Cartridge.PlusROM.Nick.String()
		id := img.dbg.VCS().Env.Prefs.Cartridge.PlusROM.ID.String()

		img.imguiLongTextV(lit("MODAL_PLUSROM_FIRST_INSTALLATION"), 64)

		imgui.Spacing()
		imgui.Spacing()

		imgui.AlignTextToFramePadding()
		imgui.Text(lit("Nick"))
		imgui.SameLine()

		if imguiTextInput("##nick", plusnet.MaxNickLength, &nick, true) {
			err := img.dbg.VCS().Env.Prefs.Cartridge.PlusROM.Nick.Set(nick)
			if err != nil {
				logger.Logf(logger.Allow, "sdlimgui", "could not set plusrom nick: %v", err)
			}
			err = img.dbg.VCS().Env.Prefs.Cartridge.PlusROM.Save()
			if err != nil {
				logger.Logf(logger.Allow, "sdlimgui", "could not save preferences: %v", err)
			}
		}

		imgui.SameLine()
		imgui.AlignTextToFramePadding()
		imgui.Text("  " + lit("ID"))
		imgui.SameLine()
		imgui.Text(id)

		imgui.Spacing()
		imgui.Spacing()

		if len(nick) >= 1 {
			if imgui.Button(lit("I'm happy with my nick")) {
				err := img.dbg.VCS().Env.Prefs.Cartridge.PlusROM.Nick.Set(nick)
				if err != nil {
					logger.Logf(logger.Allow, "sdlimgui", "could not set preference value: %v", err)
				}
				err = img.dbg.VCS().Env.Prefs.Cartridge.PlusROM.Save()
				if err != nil {
					logger.Logf(logger.Allow, "sdlimgui", "could not save preferences: %v", err)
				}

				img.modal = modalNone
			}
		} else {
			imgui.AlignTextToFramePadding()
			imgui.Text(lit("nick is not valid"))
		}
	})
}
