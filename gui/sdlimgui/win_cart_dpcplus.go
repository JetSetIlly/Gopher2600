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

	"github.com/jetsetilly/gopher2600/hardware/memory/cartridge/dpcplus"
	"github.com/jetsetilly/imgui-go/v5"
)

const winDPCplusRegistersID = "DPC+ Registers"

type winDPCplusRegisters struct {
	debuggerWin

	img *SdlImgui
}

func newWinDPCplusRegisters(img *SdlImgui) (window, error) {
	win := &winDPCplusRegisters{
		img: img,
	}

	return win, nil
}

func (win *winDPCplusRegisters) init() {
}

func (win *winDPCplusRegisters) id() string {
	return winDPCplusRegistersID
}

func (win *winDPCplusRegisters) debuggerDraw() bool {
	if !win.debuggerOpen {
		return false
	}

	// do not open window if there is no cartridge registers bus available
	bus := win.img.cache.VCS.Mem.Cart.GetRegistersBus()
	if bus == nil {
		return false
	}
	regs, ok := bus.GetRegisters().(dpcplus.Registers)
	if !ok {
		return false
	}

	imgui.SetNextWindowPosV(imgui.Vec2{X: 256, Y: 192}, imgui.ConditionFirstUseEver, imgui.Vec2{X: 0, Y: 0})
	if imgui.BeginV(win.debuggerID(win.id()), &win.debuggerOpen, imgui.WindowFlagsAlwaysAutoResize) {
		win.draw(regs)
	}

	win.debuggerGeom.update()
	imgui.End()

	return true
}

func (win *winDPCplusRegisters) draw(regs dpcplus.Registers) {
	// loop over data fetchers
	imgui.BeginGroup()
	imgui.Dummy(imgui.Vec2{})
	imguiColorText(lit("Data Fetchers"), win.img.cols.TitleBgActive)
	for i := range len(regs.Fetcher) {
		f := i

		imgui.PushFont(win.img.fonts.smallerGui)
		imguiLabel(fmt.Sprintf("%d.", f))
		imgui.PopFont()

		label := fmt.Sprintf("##d%dlow", i)
		low := fmt.Sprintf("%02x", regs.Fetcher[i].Low)
		imguiLabel(lit("Low"))
		if imguiHexInput(label, 2, &low) {
			win.img.dbg.PushFunction(func() {
				b := win.img.dbg.VCS().Mem.Cart.GetRegistersBus()
				b.PutRegister(fmt.Sprintf("datafetcher::%d::low", f), low)
			})
		}

		imgui.SameLine()
		label = fmt.Sprintf("##d%dhi", i)
		hi := fmt.Sprintf("%02x", regs.Fetcher[i].Hi)
		imguiLabel(lit("High"))
		if imguiHexInput(label, 2, &hi) {
			win.img.dbg.PushFunction(func() {
				b := win.img.dbg.VCS().Mem.Cart.GetRegistersBus()
				b.PutRegister(fmt.Sprintf("datafetcher::%d::hi", f), hi)
			})
		}

		imgui.SameLine()
		label = fmt.Sprintf("##d%dtop", i)
		top := fmt.Sprintf("%02x", regs.Fetcher[i].Top)
		imguiLabel(lit("Top"))
		if imguiHexInput(label, 2, &top) {
			win.img.dbg.PushFunction(func() {
				b := win.img.dbg.VCS().Mem.Cart.GetRegistersBus()
				b.PutRegister(fmt.Sprintf("datafetcher::%d::top", f), top)
			})
		}

		imgui.SameLine()
		label = fmt.Sprintf("##d%dbottom", i)
		bottom := fmt.Sprintf("%02x", regs.Fetcher[i].Bottom)
		imguiLabel(lit("Bottom"))
		if imguiHexInput(label, 2, &bottom) {
			win.img.dbg.PushFunction(func() {
				b := win.img.dbg.VCS().Mem.Cart.GetRegistersBus()
				b.PutRegister(fmt.Sprintf("datafetcher::%d::bottom", f), bottom)
			})
		}
	}
	imgui.EndGroup()

	imgui.SameLineV(0, 20)

	// loop over fractional fetchers
	imgui.BeginGroup()
	imgui.Dummy(imgui.Vec2{})
	imguiColorText(lit("Fractional Fetchers"), win.img.cols.TitleBgActive)
	for i := range len(regs.FracFetcher) {
		f := i

		imgui.PushFont(win.img.fonts.smallerGui)
		imguiLabel(fmt.Sprintf("%d.", f))
		imgui.PopFont()

		label := fmt.Sprintf("##f%dlow", i)
		low := fmt.Sprintf("%02x", regs.FracFetcher[i].Low)
		imguiLabel(lit("Low"))
		if imguiHexInput(label, 2, &low) {
			win.img.dbg.PushFunction(func() {
				b := win.img.dbg.VCS().Mem.Cart.GetRegistersBus()
				b.PutRegister(fmt.Sprintf("fractional::%d::low", f), low)
			})
		}

		imgui.SameLine()
		label = fmt.Sprintf("##f%dhi", i)
		hi := fmt.Sprintf("%02x", regs.FracFetcher[i].Hi)
		imguiLabel(lit("High"))
		if imguiHexInput(label, 2, &hi) {
			win.img.dbg.PushFunction(func() {
				b := win.img.dbg.VCS().Mem.Cart.GetRegistersBus()
				b.PutRegister(fmt.Sprintf("fractional::%d::hi", f), hi)
			})
		}

		imgui.SameLine()
		label = fmt.Sprintf("##f%dincrement", i)
		increment := fmt.Sprintf("%02x", regs.FracFetcher[i].Increment)
		imguiLabel(lit("Increment"))
		if imguiHexInput(label, 2, &increment) {
			win.img.dbg.PushFunction(func() {
				b := win.img.dbg.VCS().Mem.Cart.GetRegistersBus()
				b.PutRegister(fmt.Sprintf("fractional::%d::increment", f), increment)
			})
		}

		imgui.SameLine()
		label = fmt.Sprintf("##f%dcount", i)
		count := fmt.Sprintf("%02x", regs.FracFetcher[i].Count)
		imguiLabel(lit("Count"))
		if imguiHexInput(label, 2, &count) {
			win.img.dbg.PushFunction(func() {
				b := win.img.dbg.VCS().Mem.Cart.GetRegistersBus()
				b.PutRegister(fmt.Sprintf("fractional::%d::count", f), count)
			})
		}
	}
	imgui.EndGroup()

	imguiSeparator()
	imgui.Spacing()

	// loop over music fetchers
	imgui.BeginGroup()
	imguiColorText(lit("Music Fetchers"), win.img.cols.TitleBgActive)
	for i := range len(regs.MusicFetcher) {
		f := i

		imgui.PushFont(win.img.fonts.smallerGui)
		imguiLabel(fmt.Sprintf("%d.", f))
		imgui.PopFont()

		label := fmt.Sprintf("##m%dwaveform", i)
		waveform := fmt.Sprintf("%08x", regs.MusicFetcher[i].Waveform)
		imguiLabel(lit("Waveform"))
		if imguiHexInput(label, 8, &waveform) {
			win.img.dbg.PushFunction(func() {
				b := win.img.dbg.VCS().Mem.Cart.GetRegistersBus()
				b.PutRegister(fmt.Sprintf("music::%d::waveform", f), waveform)
			})
		}

		imgui.SameLine()
		label = fmt.Sprintf("##m%dfeq", i)
		freq := fmt.Sprintf("%08x", regs.MusicFetcher[i].Freq)
		imguiLabel(lit("Freq"))
		if imguiHexInput(label, 8, &freq) {
			win.img.dbg.PushFunction(func() {
				b := win.img.dbg.VCS().Mem.Cart.GetRegistersBus()
				b.PutRegister(fmt.Sprintf("music::%d::freq", f), freq)
			})
		}

		imgui.SameLine()
		label = fmt.Sprintf("##m%dcount", i)
		count := fmt.Sprintf("%08x", regs.MusicFetcher[i].Count)
		imguiLabel(lit("Count"))
		if imguiHexInput(label, 8, &count) {
			win.img.dbg.PushFunction(func() {
				b := win.img.dbg.VCS().Mem.Cart.GetRegistersBus()
				b.PutRegister(fmt.Sprintf("music::%d::count", f), count)
			})
		}
	}
	imgui.EndGroup()

	imguiSeparator()

	rng := fmt.Sprintf("%08x", regs.RNG.Value)
	imguiLabel(lit("Random Number Generator"))
	if imguiHexInput("##rng", 8, &rng) {
		win.img.dbg.PushFunction(func() {
			b := win.img.dbg.VCS().Mem.Cart.GetRegistersBus()
			b.PutRegister("rng", rng)
		})
	}

	imgui.SameLineV(0, 20)
	imguiLabel(lit("Fast Fetch"))
	ff := regs.FastFetch
	if imgui.Checkbox("##fastfetch", &ff) {
		win.img.dbg.PushFunction(func() {
			b := win.img.dbg.VCS().Mem.Cart.GetRegistersBus()
			b.PutRegister("fastfetch", fmt.Sprintf("%v", ff))
		})
	}
}
