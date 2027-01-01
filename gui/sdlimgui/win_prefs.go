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

	"github.com/jetsetilly/gopher2600/debugger/govern"
	"github.com/jetsetilly/gopher2600/gui/fonts"
	"github.com/jetsetilly/gopher2600/hardware/television/specification"
	"github.com/jetsetilly/gopher2600/logger"
	"github.com/jetsetilly/gopher2600/prefs"
	"github.com/jetsetilly/imgui-go/v5"
)

const winPrefsID = "Preferences"

type winPrefs struct {
	playmodeWin
	debuggerWin

	img *SdlImgui
}

func newWinPrefs(img *SdlImgui) (window, error) {
	win := &winPrefs{
		img: img,
	}

	return win, nil
}

func (win *winPrefs) init() {
}

func (win *winPrefs) id() string {
	return winPrefsID
}
func (win *winPrefs) playmodeDraw() bool {
	if !win.playmodeOpen {
		return false
	}

	imgui.SetNextWindowPosV(imgui.Vec2{X: 100, Y: 40}, imgui.ConditionFirstUseEver, imgui.Vec2{X: 0, Y: 0})
	if imgui.BeginV(win.playmodeID(win.id()), &win.playmodeOpen, imgui.WindowFlagsAlwaysAutoResize) {
		win.draw()
	}

	win.playmodeWin.playmodeGeom.update()
	imgui.End()

	return true
}

func (win *winPrefs) debuggerDraw() bool {
	if !win.debuggerOpen {
		return false
	}

	imgui.SetNextWindowPosV(imgui.Vec2{X: 29, Y: 61}, imgui.ConditionFirstUseEver, imgui.Vec2{X: 0, Y: 0})

	if imgui.BeginV(win.debuggerID(win.id()), &win.debuggerOpen, imgui.WindowFlagsAlwaysAutoResize) {
		win.draw()
	}

	win.debuggerWin.debuggerGeom.update()
	imgui.End()

	return true
}

func (win *winPrefs) draw() {
	var setDef func()
	var setDefLabel = ""

	// tab-bar to switch between different "areas" of the TIA
	imgui.BeginTabBar("##prefsTabBar")
	if imgui.BeginTabItem(lab("VCS")) {
		win.drawVCS()
		imgui.EndTabItem()
	}

	if imgui.BeginTabItem(lab("Television")) {
		win.drawTelevision()
		imgui.EndTabItem()
		setDef = func() {
			specification.ColourGen.SetDefaults(false, win.img.cache.TV.GetFrameInfo().Spec.ID)
			win.img.dbg.VCS().Env.Prefs.TV.SetDefaults()
		}
		setDefLabel = lit("Television")
	}

	if win.img.rnd.supportsCRT() {
		if imgui.BeginTabItem(lab("CRT")) {
			win.drawCRT()
			imgui.EndTabItem()
			setDef = win.img.crt.SetDefaults
			setDefLabel = lit("CRT")
		}
	}

	if imgui.BeginTabItem(lab("Playmode")) {
		win.drawPlaymodeTab()
		imgui.EndTabItem()
	}

	if win.img.mode.Load().(govern.Mode) == govern.ModeDebugger {
		if imgui.BeginTabItem(lab("Debugger")) {
			win.drawDebuggerTab()
			imgui.EndTabItem()
		}
	}

	if imgui.BeginTabItem(lab("Rewind")) {
		win.drawRewindTab()
		imgui.EndTabItem()
		setDef = win.img.dbg.Rewind.Prefs.SetDefaults
		setDefLabel = lit("Rewind")
	}

	if imgui.BeginTabItem(lab("Cartridge")) {
		win.drawCartridge()
		imgui.EndTabItem()
		setDefLabel = lit("ARM")
	}

	if imgui.BeginTabItem(lab("Fonts")) {
		win.drawFontsTab()
		imgui.EndTabItem()
	}

	if win.img.locale.Count() > 1 {
		if imgui.BeginTabItem(lab("Locale")) {
			win.drawLocaleTab()
			imgui.EndTabItem()
		}
	}

	imgui.EndTabBar()

	imguiSeparator()
	win.drawDiskButtons()

	// draw "Set Defaults" button
	if setDef != nil {
		imgui.SameLine()
		if win.setDefaultButton(litf("Set %s Defaults", setDefLabel)) {
			// some preferences are sensitive to the goroutine SetDefaults() is
			// called within
			win.img.dbg.PushFunction(setDef)
		}
	}
}

func (win *winPrefs) drawDisplay() {
	monitorSync := win.img.prefs.monitorSync.Get().(bool)
	if imgui.Checkbox(lit("Monitor Sync"), &monitorSync) {
		win.img.prefs.monitorSync.Set(monitorSync)
	}
	imgui.Spacing()

	var glSwapInterval string

	const (
		descImmediate           = "Immediate updates"
		descWithVerticalRetrace = "Sync with vertical retrace"
		descAdaptive            = "Adaptive VSYNC"
	)

	switch win.img.prefs.glSwapInterval.Get().(int) {
	default:
		glSwapInterval = descImmediate
	case 1:
		glSwapInterval = descWithVerticalRetrace
	case -1:
		glSwapInterval = descAdaptive
	}

	imguiComboBox(lit("Swap Interval"), lit(glSwapInterval), func() {
		if imgui.Selectable(lit(descImmediate)) {
			win.img.prefs.glSwapInterval.Set(syncImmediateUpdate)
		}
		if imgui.Selectable(lit(descWithVerticalRetrace)) {
			win.img.prefs.glSwapInterval.Set(syncWithVerticalRetrace)
		}
		if imgui.Selectable(lit(descAdaptive)) {
			win.img.prefs.glSwapInterval.Set(syncAdaptive)
		}
	})
}

func (win *winPrefs) drawPlaymodeTab() {
	imgui.Spacing()

	activePause := win.img.prefs.activePause.Get().(bool)
	if imgui.Checkbox(lit("Active Pause Screen"), &activePause) {
		win.img.prefs.activePause.Set(activePause)
	}
	win.img.imguiTooltipSimple(`An 'active' pause screen is one that tries to present
a television image that is sympathetic to the display kernel
of the ROM.`)

	paddleOnMouseCapture := win.img.prefs.paddleOnMouseCapture.Get().(bool)
	if imgui.Checkbox(lit("Use Paddle On Mouse Capture"), &paddleOnMouseCapture) {
		win.img.prefs.paddleOnMouseCapture.Set(paddleOnMouseCapture)
	}
	win.img.imguiTooltipSimple(`The left player be given a paddle automatically
when the mouse is captured (with the right mouse button)`)

	enableVideoHotkey := win.img.prefs.enableVideoHotkey.Get().(bool)
	if imgui.Checkbox(lit("Enable Video Recording Hotkey"), &enableVideoHotkey) {
		win.img.prefs.enableVideoHotkey.Set(enableVideoHotkey)
	}
	win.img.imguiTooltipSimple(`Toggle video recording with CTRL+V`)

	imgui.Spacing()
	if imgui.CollapsingHeader(lab("Notifications")) {
		controllerNotifications := win.img.prefs.controllerNotifcations.Get().(bool)
		if imgui.Checkbox(lit("Controller Changes"), &controllerNotifications) {
			win.img.prefs.controllerNotifcations.Set(controllerNotifications)
		}

		plusromNotifications := win.img.prefs.plusromNotifications.Get().(bool)
		if imgui.Checkbox(lit("PlusROM Network Activity"), &plusromNotifications) {
			win.img.prefs.plusromNotifications.Set(plusromNotifications)
		}

		superchargerNotifications := win.img.prefs.superchargerNotifications.Get().(bool)
		if imgui.Checkbox(lit("Supercharger Tape Motion"), &superchargerNotifications) {
			win.img.prefs.superchargerNotifications.Set(superchargerNotifications)
		}

		audioMuteNotification := win.img.prefs.audioMuteNotification.Get().(bool)
		if imgui.Checkbox(lit("Audio Mute Indicator"), &audioMuteNotification) {
			win.img.prefs.audioMuteNotification.Set(audioMuteNotification)
		}

		visibility := float32(win.img.prefs.notificationVisibility.Get().(float64)) * 100
		if imgui.SliderFloatV(lit("Visibility"), &visibility, 0.0, 100.0, "%.0f%%", imgui.SliderFlagsNone) {
			win.img.prefs.notificationVisibility.Set(visibility / 100)
		}
	}

	imgui.Spacing()
	if imgui.CollapsingHeader(lab("FPS Overlay")) {
		frameQueueMeter := win.img.prefs.frameQueueMeterInOverlay.Get().(bool)
		if imgui.Checkbox(lit("Frame Queue Meter"), &frameQueueMeter) {
			win.img.prefs.frameQueueMeterInOverlay.Set(frameQueueMeter)
		}

		audioQueueMeter := win.img.prefs.audioQueueMeterInOverlay.Get().(bool)
		if imgui.Checkbox(lit("Audio Queue Meter"), &audioQueueMeter) {
			win.img.prefs.audioQueueMeterInOverlay.Set(audioQueueMeter)
		}

		memoryUsageInOverlay := win.img.prefs.memoryUsageInOverlay.Get().(bool)
		if imgui.Checkbox(lit("Memory Usage"), &memoryUsageInOverlay) {
			win.img.prefs.memoryUsageInOverlay.Set(memoryUsageInOverlay)
		}
	}

	imgui.Spacing()
	if imgui.CollapsingHeader(lab("Display")) {
		imgui.Spacing()
		win.drawDisplay()
	}
}

func (win *winPrefs) drawDebuggerTab() {
	imgui.Spacing()

	audioMute := win.img.prefs.audioMuteDebugger.Get().(bool)
	if imgui.Checkbox(lit("Audio Muted (in debugger)"), &audioMute) {
		win.img.prefs.audioMuteDebugger.Set(audioMute)
	}

	termOnError := win.img.prefs.terminalOnError.Get().(bool)
	if imgui.Checkbox(lit("Open Terminal on Error"), &termOnError) {
		err := win.img.prefs.terminalOnError.Set(termOnError)
		if err != nil {
			logger.Logf(logger.Allow, "sdlimgui", "could not set preference value: %v", err)
		}
	}

	showTooltips := win.img.prefs.showTooltips.Get().(bool)
	if imgui.Checkbox(lit("Show Tooltips"), &showTooltips) {
		win.img.prefs.showTooltips.Set(showTooltips)
	}

	showTimelineThumbnail := win.img.prefs.showTimelineThumbnail.Get().(bool)
	if imgui.Checkbox(lit("Show Thumbnail in Timeline"), &showTimelineThumbnail) {
		win.img.prefs.showTimelineThumbnail.Set(showTimelineThumbnail)
	}

	lightBackgroundDebugColor := win.img.prefs.lightBackgroundDebugColor.Get().(bool)
	if imgui.Checkbox(lit("Light Background for Debug Colours"), &lightBackgroundDebugColor) {
		win.img.prefs.lightBackgroundDebugColor.Set(lightBackgroundDebugColor)
	}

	imgui.Spacing()

	if imgui.CollapsingHeader(lab("6507 Disassembly")) {
		imgui.Spacing()

		usesymbols := win.img.dbg.Disasm.Prefs.Symbols.Get().(bool)
		if imgui.Checkbox(lit("Use Symbols"), &usesymbols) {
			win.img.dbg.Disasm.Prefs.Symbols.Set(usesymbols)
		}

		colorDisasm := win.img.prefs.disasmColour.Get().(bool)
		if imgui.Checkbox(lit("Listing in Colour"), &colorDisasm) {
			win.img.prefs.disasmColour.Set(colorDisasm)
		}
	}
}

func (win *winPrefs) drawRewindTab() {
	imgui.Spacing()

	win.img.imguiLongText(lit("REWIND_CHANGE"))
	imgui.Spacing()

	rewindMaxEntries := int32(win.img.dbg.Rewind.Prefs.MaxEntries.Get().(int))
	if imgui.SliderIntV(lit("Max Entries"), &rewindMaxEntries, 10, 500, fmt.Sprintf("%d", rewindMaxEntries), imgui.SliderFlagsNone) {
		win.img.dbg.PushFunction(func() {
			win.img.dbg.Rewind.Prefs.MaxEntries.Set(rewindMaxEntries)
		})
	}

	imgui.Spacing()
	imgui.Spacing()

	win.img.imguiLongText(lit("REWIND_HIGH_FREQ"))
	imgui.Spacing()

	rewindFreq := int32(win.img.dbg.Rewind.Prefs.Freq.Get().(int))
	if imgui.SliderIntV(lit("Frequency"), &rewindFreq, 1, 5, fmt.Sprintf("%d", rewindFreq), imgui.SliderFlagsNone) {
		win.img.dbg.PushFunction(func() {
			win.img.dbg.Rewind.Prefs.Freq.Set(rewindFreq)
		})
	}

}

func (win *winPrefs) drawVCS() {
	imgui.Spacing()

	if imgui.CollapsingHeaderV(lab("Randomisation"), imgui.TreeNodeFlagsDefaultOpen) {
		randState := win.img.dbg.VCS().Env.Prefs.RandomState.Get().(bool)
		if imgui.Checkbox(lit("Random State (on startup)"), &randState) {
			win.img.dbg.VCS().Env.Prefs.RandomState.Set(randState)
		}

		randPins := win.img.dbg.VCS().Env.Prefs.RandomPins.Get().(bool)
		if imgui.Checkbox(lit("Random Pins"), &randPins) {
			win.img.dbg.VCS().Env.Prefs.RandomPins.Set(randPins)
		}
	}

	imgui.Spacing()
	if imgui.CollapsingHeaderV(lab("Audio"), imgui.TreeNodeFlagsNone) {
		// enable options
		imgui.AlignTextToFramePadding()
		imgui.Text(lit("Muted"))
		imgui.SameLineV(0, 15)

		audioEnabledPlaymode := win.img.prefs.audioMutePlaymode.Get().(bool)
		if imgui.Checkbox(lit("Playmode"), &audioEnabledPlaymode) {
			win.img.prefs.audioMutePlaymode.Set(audioEnabledPlaymode)
		}

		imgui.SameLineV(0, 15)
		audioEnabledDebugger := win.img.prefs.audioMuteDebugger.Get().(bool)
		if imgui.Checkbox(lit("Debugger"), &audioEnabledDebugger) {
			win.img.prefs.audioMuteDebugger.Set(audioEnabledDebugger)
		}

		// stereo options
		stereo := win.img.audio.Prefs.Stereo.Get().(bool)
		if imgui.Checkbox(lit("Stereo Sound"), &stereo) {
			win.img.audio.Prefs.Stereo.Set(stereo)
		}

		drawDisabled(!stereo, func() {
			imgui.SameLineV(0, 15)
			discrete := win.img.audio.Prefs.Discrete.Get().(bool)
			if imgui.Checkbox(lit("Discrete Channels"), &discrete) {
				win.img.audio.Prefs.Discrete.Set(discrete)
			}

			// seperation values assume that there are three levels of effect
			// support by sdlaudio
			separation := int32(win.img.audio.Prefs.Separation.Get().(int))
			seperationLabel := ""
			switch separation {
			case 1:
				seperationLabel = "Narrow"
			case 2:
				seperationLabel = "Wide"
			case 3:
				seperationLabel = "Very Wide"
			}
			if imgui.SliderIntV(lit("Separation"), &separation, 1, 3, lit(seperationLabel), 1.0) {
				win.img.audio.Prefs.Separation.Set(separation)
			}
		})

	}

	imgui.Spacing()
	if imgui.CollapsingHeaderV(lab("TIA Revision"), imgui.TreeNodeFlagsNone) {
		win.drawTIARev()
	}

	imgui.Spacing()
	if imgui.CollapsingHeader(lab("AtariVox")) {
		imgui.Spacing()
		speakjet := win.img.dbg.VCS().Env.Prefs.AtariVox.SpeakJetEnabled.Get().(bool)
		if imgui.Checkbox(lit("SpeakJet Emulation"), &speakjet) {
			win.img.dbg.VCS().Env.Prefs.AtariVox.SpeakJetEnabled.Set(speakjet)
			win.img.dbg.PushFunction(win.img.dbg.VCS().RIOT.Ports.RestartPeripherals)
		}

		drawDisabled(!speakjet, func() {
			gain := float32(win.img.dbg.VCS().Env.Prefs.AtariVox.SpeakJetGain.Get().(float64))
			if imgui.SliderFloatV(lit("Volume Gain"), &gain, 1.0, 5.0, "%.1f", imgui.SliderFlagsNone) {
				win.img.dbg.VCS().Env.Prefs.AtariVox.SpeakJetGain.Set(gain)
			}
		})

		var festival bool
		drawDisabled(speakjet, func() {
			imgui.Spacing()
			festival = win.img.dbg.VCS().Env.Prefs.AtariVox.FestivalEnabled.Get().(bool)
			if imgui.Checkbox(lit("Use Festival Output"), &festival) {
				win.img.dbg.VCS().Env.Prefs.AtariVox.FestivalEnabled.Set(festival)
				win.img.dbg.PushFunction(win.img.dbg.VCS().RIOT.Ports.RestartPeripherals)
			}

			if festival {
				imgui.Spacing()
				imguiLabel(lit("Festival Path"))
				binary := win.img.dbg.VCS().Env.Prefs.AtariVox.FestivalBinary.Get().(string)
				if imgui.InputTextV("##festivalbinary", &binary, imgui.InputTextFlagsEnterReturnsTrue, nil) {
					win.img.dbg.VCS().Env.Prefs.AtariVox.FestivalBinary.Set(binary)
					win.img.dbg.PushFunction(win.img.dbg.VCS().RIOT.Ports.RestartPeripherals)
				}
			}
		})

		// muted warning
		if speakjet || festival {
			var muted bool
			switch win.img.mode.Load().(govern.Mode) {
			case govern.ModePlay:
				muted = win.img.prefs.audioMutePlaymode.Get().(bool)
			case govern.ModeDebugger:
				muted = win.img.prefs.audioMuteDebugger.Get().(bool)
			}
			if muted {
				imgui.PushStyleColor(imgui.StyleColorText, win.img.cols.Warning)
				imgui.AlignTextToFramePadding()
				imgui.Text(fmt.Sprintf(" %c", fonts.Warning))
				imgui.PopStyleColor()
				imgui.SameLine()
				win.img.imguiLongText(lit("ATARIVOX_MUTE"))
			}
		}

		// subtitling
		imgui.Spacing()
		subtitles := win.img.dbg.VCS().Env.Prefs.AtariVox.SubtitlesEnabled.Get().(bool)
		if imgui.Checkbox(lit("Phonetic Subtitles"), &subtitles) {
			win.img.dbg.VCS().Env.Prefs.AtariVox.SubtitlesEnabled.Set(subtitles)
			win.img.dbg.PushFunction(win.img.dbg.VCS().RIOT.Ports.RestartPeripherals)
		}
	}
}

func (win *winPrefs) drawLocaleTab() {
	imgui.Spacing()

	for l := range win.img.locale.All() {
		if imgui.RadioButton(l, l == win.img.locale.Language()) {
			err := win.img.locale.Set(l)
			if err != nil {
				logger.Log(logger.Allow, "sdlimgui", err.Error())
			} else {
				win.img.prefs.language.Set(l)
			}
		}
	}
}

func (win *winPrefs) drawFontsTab() {
	imgui.Spacing()

	var resetFonts bool

	const (
		minFontSize = 8
		maxFontSize = 30
	)

	// flags to be used in float slider
	sliderFlags := imgui.SliderFlagsAlwaysClamp | imgui.SliderFlagsNoInput

	// gui font
	guiSize := int32(win.img.prefs.guiFontSize.Get().(int))
	if imgui.SliderIntV("##guiFontSize", &guiSize, minFontSize, maxFontSize, "%dpt", sliderFlags) {
		win.img.prefs.guiFontSize.Set(guiSize)
	}
	if imgui.IsItemDeactivatedAfterEdit() {
		resetFonts = true
	}
	imgui.SameLineV(0, 5)

	guiSizeS := fmt.Sprintf("%d", guiSize)
	if imguiDecimalInput(lit("GUI Font Size"), 3, &guiSizeS) {
		if sz, err := strconv.ParseInt(guiSizeS, 10, 32); err == nil {
			if sz >= minFontSize && sz <= maxFontSize {
				win.img.prefs.guiFontSize.Set(sz)
				resetFonts = true
			}
		}
	}

	imgui.Spacing()

	// terminal font
	terminalSize := int32(win.img.prefs.terminalFontSize.Get().(int))
	if imgui.SliderIntV("##terminalFontSize", &terminalSize, minFontSize, maxFontSize, "%dpt", sliderFlags) {
		win.img.prefs.terminalFontSize.Set(terminalSize)
	}
	if imgui.IsItemDeactivatedAfterEdit() {
		resetFonts = true
	}
	imgui.SameLineV(0, 5)

	terminalSizeS := fmt.Sprintf("%d", terminalSize)
	if imguiDecimalInput(lit("Terminal Font Size"), 3, &terminalSizeS) {
		if sz, err := strconv.ParseInt(terminalSizeS, 10, 32); err == nil {
			if sz >= minFontSize && sz <= maxFontSize {
				win.img.prefs.terminalFontSize.Set(sz)
				resetFonts = true
			}
		}
	}

	imgui.Spacing()

	// code font
	codeSize := int32(win.img.prefs.codeFontSize.Get().(int))
	if imgui.SliderIntV("##codeFontSize", &codeSize, minFontSize, maxFontSize, "%dpt", sliderFlags) {
		win.img.prefs.codeFontSize.Set(codeSize)
	}
	if imgui.IsItemDeactivatedAfterEdit() {
		resetFonts = true
	}
	imgui.SameLineV(0, 5)

	codeSizeS := fmt.Sprintf("%d", codeSize)
	if imguiDecimalInput(lit("Code Font Size"), 3, &codeSizeS) {
		if sz, err := strconv.ParseInt(codeSizeS, 10, 32); err == nil {
			if sz >= minFontSize && sz <= maxFontSize {
				win.img.prefs.codeFontSize.Set(sz)
				resetFonts = true
			}
		}
	}

	imgui.Spacing()

	// code line spacing
	lineSpacing := int32(win.img.prefs.codeFontLineSpacing.Get().(int))
	if imgui.SliderInt(lit("Line spacing in ARM Code window"), &lineSpacing, 0, 5) {
		win.img.prefs.codeFontLineSpacing.Set(lineSpacing)
	}

	// reset fonts if prefs have changed
	if resetFonts {
		win.img.resetFonts = resetFontFrames
	}
}

func (win *winPrefs) drawDiskButtons() {
	if imgui.Button(lit("Save All")) {
		err := win.img.prefs.save()
		if err != nil {
			logger.Logf(logger.Allow, "sdlimgui", "could not save (imgui debugger) preferences: %v", err)
		}
		err = win.img.crt.Save()
		if err != nil {
			logger.Logf(logger.Allow, "sdlimgui", "could not save (display/crt) preferences: %v", err)
		}
		err = specification.ColourGen.Save()
		if err != nil {
			logger.Logf(logger.Allow, "sdlimgui", "could not save (television/colour) preferences: %v", err)
		}
		err = win.img.audio.Prefs.Save()
		if err != nil {
			logger.Logf(logger.Allow, "sdlimgui", "could not save (sdlaudio) preferences: %v", err)
		}
		win.img.dbg.PushFunction(func() {
			err = win.img.dbg.VCS().Env.Prefs.Save()
			if err != nil {
				logger.Logf(logger.Allow, "sdlimgui", "could not save (vcs) preferences: %v", err)
			}
			err = win.img.dbg.VCS().Env.Prefs.TV.Save()
			if err != nil {
				logger.Logf(logger.Allow, "sdlimgui", "could not save (tv) preferences: %v", err)
			}
			err = win.img.dbg.VCS().Env.Prefs.Cartridge.Save()
			if err != nil {
				logger.Logf(logger.Allow, "sdlimgui", "could not save (cartridge) preferences: %v", err)
			}
			err = win.img.dbg.VCS().Env.Prefs.Cartridge.ARM.Save()
			if err != nil {
				logger.Logf(logger.Allow, "sdlimgui", "could not save (arm) preferences: %v", err)
			}
			err = win.img.dbg.VCS().Env.Prefs.Cartridge.PlusROM.Save()
			if err != nil {
				logger.Logf(logger.Allow, "sdlimgui", "could not save (plusrom) preferences: %v", err)
			}
			err = win.img.dbg.VCS().Env.Prefs.AtariVox.Save()
			if err != nil {
				logger.Logf(logger.Allow, "sdlimgui", "could not save (atarivox) preferences: %v", err)
			}
			err = win.img.dbg.VCS().Env.Prefs.Revision.Save()
			if err != nil {
				logger.Logf(logger.Allow, "sdlimgui", "could not save (tia revisions) preferences: %v", err)
			}
			err = win.img.dbg.Rewind.Prefs.Save()
			if err != nil {
				logger.Logf(logger.Allow, "sdlimgui", "could not save (rewind) preferences: %v", err)
			}
			if win.img.mode.Load().(govern.Mode) == govern.ModeDebugger {
				err = win.img.dbg.Disasm.Prefs.Save()
				if err != nil {
					logger.Logf(logger.Allow, "sdlimgui", "could not save (disasm) preferences: %v", err)
				}
			}
		})
	}

	imgui.SameLine()
	if imgui.Button(lit("Restore All")) {
		err := win.img.prefs.load()
		if err != nil {
			logger.Logf(logger.Allow, "sdlimgui", "could not restore (imgui debugger) preferences: %v", err)
		}
		err = win.img.crt.Load()
		if err != nil {
			logger.Logf(logger.Allow, "sdlimgui", "could not restore (display/crt) preferences: %v", err)
		}
		err = specification.ColourGen.Load()
		if err != nil {
			logger.Logf(logger.Allow, "sdlimgui", "could not restore (television/colour) preferences: %v", err)
		}
		err = win.img.audio.Prefs.Load()
		if err != nil {
			logger.Logf(logger.Allow, "sdlimgui", "could not restore (sdlaudio) preferences: %v", err)
		}
		win.img.dbg.PushFunction(func() {
			err = win.img.dbg.VCS().Env.Prefs.Load()
			if err != nil {
				logger.Logf(logger.Allow, "sdlimgui", "could not restore (vcs) preferences: %v", err)
			}
			err = win.img.dbg.VCS().Env.Prefs.TV.Load()
			if err != nil {
				logger.Logf(logger.Allow, "sdlimgui", "could not restore (tv) preferences: %v", err)
			}
			err = win.img.dbg.VCS().Env.Prefs.Cartridge.Load()
			if err != nil {
				logger.Logf(logger.Allow, "sdlimgui", "could not restore (cartridge) preferences: %v", err)
			}
			err = win.img.dbg.VCS().Env.Prefs.Cartridge.ARM.Load()
			if err != nil {
				logger.Logf(logger.Allow, "sdlimgui", "could not restore (arm) preferences: %v", err)
			}
			err = win.img.dbg.VCS().Env.Prefs.Cartridge.PlusROM.Load()
			if err != nil {
				logger.Logf(logger.Allow, "sdlimgui", "could not restore (plusrom) preferences: %v", err)
			}
			err = win.img.dbg.VCS().Env.Prefs.AtariVox.Load()
			if err != nil {
				logger.Logf(logger.Allow, "sdlimgui", "could not restore (atarivox) preferences: %v", err)
			}
			err = win.img.dbg.VCS().Env.Prefs.Revision.Load()
			if err != nil {
				logger.Logf(logger.Allow, "sdlimgui", "could not restore (tia revisions) preferences: %v", err)
			}
			err = win.img.dbg.Rewind.Prefs.Load()
			if err != nil {
				logger.Logf(logger.Allow, "sdlimgui", "could not restore (rewind) preferences: %v", err)
			}
			if win.img.mode.Load().(govern.Mode) == govern.ModeDebugger {
				err = win.img.dbg.Disasm.Prefs.Load()
				if err != nil {
					logger.Logf(logger.Allow, "sdlimgui", "could not restore (disasm) preferences: %v", err)
				}
			}
		})

		win.img.resetFonts = resetFontFrames
	}
}

func (win *winPrefs) setDefaultButton(text string) bool {
	imgui.PushStyleColor(imgui.StyleColorButton, win.img.cols.PrefsDefaultButton)
	imgui.PushStyleColor(imgui.StyleColorButtonActive, win.img.cols.PrefsDefaultButtonActive)
	imgui.PushStyleColor(imgui.StyleColorButtonHovered, win.img.cols.PrefsDefaultButtonHovered)
	defer imgui.PopStyleColorV(3)
	return imgui.Button(text)
}

func prefsCheckbox(p *prefs.Bool, id string) {
	v := p.Get().(bool)
	if imgui.Checkbox(id, &v) {
		p.Set(v)
	}
}
