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

	"github.com/jetsetilly/gopher2600/gui/fonts"
	"github.com/jetsetilly/gopher2600/hardware/memory/cartridge/plusrom"
	"github.com/jetsetilly/imgui-go/v5"
)

const winPlusROMNetworkID = "PlusROM Network"
const winPlusROMNetworkMenu = "Network"

type winPlusROMNetwork struct {
	debuggerWin

	img *SdlImgui
}

func newWinPlusROMNetwork(img *SdlImgui) (window, error) {
	win := &winPlusROMNetwork{
		img: img,
	}

	return win, nil
}

func (win *winPlusROMNetwork) init() {
}

func (win *winPlusROMNetwork) id() string {
	return winPlusROMNetworkID
}

func (win *winPlusROMNetwork) debuggerDraw() bool {
	if !win.debuggerOpen {
		return false
	}

	// do not open window if this is not a plusrom cartridge
	plus, ok := win.img.cache.VCS.Mem.Cart.GetContainer().(*plusrom.PlusROM)
	if !ok {
		return false
	}

	imgui.SetNextWindowPosV(imgui.Vec2{X: 659, Y: 35}, imgui.ConditionFirstUseEver, imgui.Vec2{X: 0, Y: 0})
	if imgui.BeginV(win.debuggerID(win.id()), &win.debuggerOpen, imgui.WindowFlagsAlwaysAutoResize) {
		win.draw(plus)
	}

	win.debuggerGeom.update()
	imgui.End()

	return true
}

func (win *winPlusROMNetwork) draw(plus *plusrom.PlusROM) {
	addrinfo := plus.GetAddrInfo()
	host := addrinfo.Host
	path := addrinfo.Path
	send := plus.GetSendState()

	imgui.AlignTextToFramePadding()
	imgui.Text(lit("Hostname"))
	imgui.SameLine()
	imgui.PushItemWidth(imguiRemainingWinWidth())
	if imgui.InputText("##hostname", &host) {
		win.img.term.pushCommand(fmt.Sprintf("PLUSROM HOST %s", host))
	}
	imgui.PopItemWidth()

	imgui.AlignTextToFramePadding()
	imgui.Text("    " + lit("Path"))
	imgui.SameLine()
	imgui.PushItemWidth(imguiRemainingWinWidth())
	if imgui.InputText("##path", &path) {
		win.img.term.pushCommand(fmt.Sprintf("PLUSROM PATH %s", path))
	}
	imgui.PopItemWidth()

	if send.Cycles > 0 {
		imgui.PushFont(win.img.fonts.gopher2600Icons)
		imgui.Text(fmt.Sprintf("%c", fonts.Wifi))
		imgui.PopFont()
	}

	imguiSeparator()

	if imgui.CollapsingHeaderV(lab("Send Buffer"), imgui.TreeNodeFlagsDefaultOpen) {
		// whether we've pushed an alpha value onto the style stack. this is used to (a) pop the
		// value and (b) make sure we don't push it more than once
		var alpha bool

		before := func(idx int) {
			if send.Cycles > 0 {
				if idx >= int(send.SendLen) {
					imgui.PushStyleVarFloat(imgui.StyleVarAlpha, imgui.CurrentStyle().DisabledAlpha())
					alpha = true
				}
			} else if idx >= int(send.WritePtr) {
				imgui.PushStyleVarFloat(imgui.StyleVarAlpha, imgui.CurrentStyle().DisabledAlpha())
				alpha = true
			}
		}

		after := func(idx int) bool {
			if alpha {
				imgui.PopStyleVar()
				alpha = false
			}
			return false
		}

		commit := func(idx int, value uint8) {
			win.img.dbg.PushFunction(func() {
				win.img.dbg.VCS().Mem.Cart.GetContainer().(*plusrom.PlusROM).SetSendBuffer(idx, value)
			})
		}

		win.img.drawByteGrid("##plusCartSendBuffer", byteGridConfig{
			data:   send.Buffer[:],
			commit: commit,
			before: before,
			after:  after,
		})
	}
}
