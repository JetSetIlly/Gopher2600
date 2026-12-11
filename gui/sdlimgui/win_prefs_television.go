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
	"math"

	"github.com/jetsetilly/gopher2600/gui/fonts"
	"github.com/jetsetilly/gopher2600/hardware/television/colourgen"
	"github.com/jetsetilly/gopher2600/hardware/television/specification"
	"github.com/jetsetilly/imgui-go/v5"
)

func (win *winPrefs) drawTelevision() {
	pos := imgui.CursorScreenPos()
	pos.X += imgui.WindowWidth()
	defer func() {
		imgui.SetNextWindowPos(pos)
		if imgui.BeginV("##prefspalette", &win.playmodeOpen, imgui.WindowFlagsAlwaysAutoResize|imgui.WindowFlagsNoDecoration) {
			p := newPalette(win.img)
			p.draw(paletteNoSelection)
		}
		imgui.End()
	}()

	imgui.PushItemWidth(400)
	defer imgui.PopItemWidth()

	imgui.Spacing()
	win.drawColour()
	imgui.Spacing()
	imgui.Separator()
	imgui.Spacing()
	win.drawVSYNC()
}

func (win *winPrefs) drawColour() {
	var adjust *colourgen.Adjust
	var drawHue bool

	// select which adjustments settings to use
	switch win.img.cache.TV.GetFrameInfo().Spec.ID {
	case specification.SpecNTSC.ID, specification.SpecPAL_M.ID:
		adjust = &specification.ColourGen.AdjustNTSC
		drawHue = true
	case specification.SpecPAL.ID, specification.SpecPAL60.ID:
		adjust = &specification.ColourGen.AdjustPAL
		drawHue = true
	case specification.SpecSECAM.ID:
		adjust = &specification.ColourGen.AdjustSECAM
		drawHue = false
	}

	// a nil pointer means we don't currently support the television specification
	if adjust == nil {
		imgui.Textf("Television settings not supported for %s", win.img.cache.TV.GetFrameInfo().Spec.ID)
		return
	}

	imgui.Spacing()
	grayscale := specification.ColourGen.Grayscale.Get().(bool)
	if imgui.Checkbox(lit("Black & White"), &grayscale) {
		specification.ColourGen.Grayscale.Set(grayscale)
	}
	imgui.Spacing()
	imgui.Separator()
	imgui.Spacing()

	win.drawBrightness(adjust)
	imgui.Spacing()
	win.drawContrast(adjust)
	imgui.Spacing()

	if !grayscale {
		win.drawSaturation(adjust)

		if drawHue {
			imgui.Spacing()
			win.drawHue(adjust)
		}

		switch win.img.cache.TV.GetFrameInfo().Spec.ID {
		case specification.SpecNTSC.ID:
			imgui.Spacing()
			if imgui.CollapsingHeader(lab("NTSC Colour Signal")) {
				imgui.Spacing()
				win.drawNTSCPhaseAdj()
			}
		case specification.SpecPAL.ID:
			imgui.Spacing()
			if imgui.CollapsingHeader(lab("PAL Colour Signal")) {
				imgui.Spacing()
				win.drawPALPhaseAdj()
			}
		case specification.SpecSECAM.ID:
			imgui.Spacing()
			naive := specification.ColourGen.NaiveSECAM.Get().(bool)
			if imgui.Checkbox(lit("Naive SECAM Signal"), &naive) {
				specification.ColourGen.NaiveSECAM.Set(naive)
			}
		}
	}
}

func (win *winPrefs) drawBrightness(adjust *colourgen.Adjust) {
	imgui.BeginGroup()
	defer imgui.EndGroup()

	imgui.Text(iconText(lit("Brightness"), fonts.TVBrightness))

	f := float32(adjust.Brightness.Get().(float64))

	minv := float32(0.1)
	maxv := float32(1.9)
	label := fmt.Sprintf("%.0f", 100*(f-minv)/(maxv-minv))

	if imgui.SliderFloatV("##brightness", &f, minv, maxv, label, imgui.SliderFlagsNone) {
		adjust.Brightness.Set(f)
	}
}

func (win *winPrefs) drawContrast(adjust *colourgen.Adjust) {
	imgui.BeginGroup()
	defer imgui.EndGroup()

	imgui.Text(iconText(lit("Contrast"), fonts.TVContrast))

	f := float32(adjust.Contrast.Get().(float64))

	minv := float32(0.1)
	maxv := float32(1.90)
	label := fmt.Sprintf("%.0f", 100*(f-minv)/(maxv-minv))

	if imgui.SliderFloatV("##contrast", &f, minv, maxv, label, imgui.SliderFlagsNone) {
		adjust.Contrast.Set(f)
	}
}

func (win *winPrefs) drawSaturation(adjust *colourgen.Adjust) {
	imgui.BeginGroup()
	defer imgui.EndGroup()

	imgui.Text(iconText(lit("Saturation"), fonts.TVSaturation))

	f := float32(adjust.Saturation.Get().(float64))

	minv := float32(0.1)
	maxv := float32(1.90)
	label := fmt.Sprintf("%.0f", 100*(f-minv)/(maxv-minv))

	if imgui.SliderFloatV("##saturation", &f, minv, maxv, label, imgui.SliderFlagsNone) {
		adjust.Saturation.Set(f)
	}
}

func (win *winPrefs) drawHue(adjust *colourgen.Adjust) {
	imgui.BeginGroup()
	defer imgui.EndGroup()

	imgui.Text(iconText(lit("Hue"), fonts.TVHue))

	f := float32(adjust.Hue.Get().(float64))

	minv := float32(-180)
	maxv := float32(180)
	aminv := float32(math.Abs(float64(minv)))
	amaxv := float32(math.Abs(float64(maxv)))
	label := fmt.Sprintf("%.0f\u00b0", (f+minv+maxv)/(aminv+amaxv)*360)

	if imgui.SliderFloatV("##hue", &f, minv, maxv, label, imgui.SliderFlagsNone) {
		adjust.Hue.Set(f)
	}
}

func (win *winPrefs) drawNTSCPhaseAdj() {
	imgui.BeginGroup()
	defer imgui.EndGroup()

	f := float32(specification.ColourGen.AdjustNTSC.Phase.Get().(float64))

	imgui.AlignTextToFramePadding()
	imgui.Text(lit("Phase Adjust"))
	imgui.SameLineV(0, 5)

	if imgui.SliderFloatV("##ntscphaseadj", &f, -10, 10, "%0.2f", imgui.SliderFlagsNone) {
		specification.ColourGen.AdjustNTSC.Phase.Set(f)
	}
}

func (win *winPrefs) drawPALPhaseAdj() {
	imgui.BeginGroup()
	defer imgui.EndGroup()

	f := float32(specification.ColourGen.AdjustPAL.Phase.Get().(float64))

	imgui.AlignTextToFramePadding()
	imgui.Text(lit("Phase Adjust"))
	imgui.SameLineV(0, 5)

	if imgui.SliderFloatV("##palphaseadj", &f, -10, 10, "%0.2f", imgui.SliderFlagsNone) {
		specification.ColourGen.AdjustPAL.Phase.Set(f)
	}
}

func (win *winPrefs) drawVSYNC() {
	var label string

	if imgui.CollapsingHeader(lab("Synchronisation")) {
		imgui.Spacing()
		imgui.Text(lit("VSYNC Scanlines Required"))
		scanlines := int32(win.img.dbg.VCS().Env.Prefs.TV.VSYNCscanlines.Get().(int))

		if scanlines == 1 {
			label = litf("%d scanline", scanlines)
		} else {
			label = litf("%d scanlines", scanlines)
		}

		if imgui.SliderIntV("##vsyncScanlines", &scanlines, 0, 4, label, 1.0) {
			win.img.dbg.VCS().Env.Prefs.TV.VSYNCscanlines.Set(scanlines)
		}
		win.img.imguiTooltipSimple("Number of scanlines for valid VSYNC")

		imgui.Spacing()
		prefsCheckbox(&win.img.dbg.VCS().Env.Prefs.TV.VSYNCimmedateSync, lit("Immediate synchronisation"))
		win.img.imguiTooltipSimple("Whether the screen should synchroise immediately")

		drawDisabled(win.img.dbg.VCS().Env.Prefs.TV.VSYNCimmedateSync.Get().(bool), func() {
			prefsCheckbox(&win.img.dbg.VCS().Env.Prefs.TV.VSYNCsyncedOnStart, lit("Synchronised on start"))
			win.img.imguiTooltipSimple("No visible synchronisation on start")
		})

		prefsCheckbox(&win.img.dbg.VCS().Env.Prefs.TV.HaltChangedVSYNC, lit("Abort on bad VSYNC"))
		win.img.imguiTooltipSimple("Enter debugger when VSYNC is bad")

		prefsCheckbox(&win.img.dbg.VCS().Env.Prefs.TV.HaltChangedVBLANK, lit("Abort on changed VBLANK bounds"))
		win.img.imguiTooltipSimple("Enter debugger when use of VBLANK changes")
	}
}
