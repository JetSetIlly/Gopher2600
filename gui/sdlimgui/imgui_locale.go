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
	"strings"
)

type language string

const (
	localeEnglish language = "English"
	localeCymru   language = "Cymru"
)

// lit() converts an English string to the current language
var lit func(string) string

// litf() should be used instead of a sprintf()/lit() combo to make code more readable
func litf(s string, a ...any) string {
	return fmt.Sprintf(lit(s), a...)
}

// lab() is similar to lit() but will return the string with the '###' string appended. this should
// be used when naming elements where the state is saved by the imgui ini system, or where the state
// will be affected when the locale changes. for example, window names should use lab() rather than
// lit() because otherwise the position of the window will depend on the currently selected language
//
// this is a convenience function that simplifies the addition of the '###' suffix
func lab(s string) string {
	return fmt.Sprintf("%s###%s", lit(s), strings.TrimSpace(s))
}

// llit converts short text into a longer text. also used to translate the shorter text into
// English in the event of an English locale
//
// the principle purpose of this is to keep long English text out of the source code where it would
// otherwise upset the formatting of the code
var llit func(string) string

// iconText is not directly related to localisation but is helpful when constructing strings for
// translation and not requiring the %c placeholder to be included
func iconText(s string, icon rune) string {
	return fmt.Sprintf("%c %s", icon, s)
}

// concat is not directly related to localisation but it is helpful for constructing strings
// consisted of several translated parts
func concat(a ...string) string {
	return strings.Join(a, " ")
}

type locale struct {
	language language
}

func (loc *locale) set(language language) {
	_untranslated := func(s string) string {
		const (
			left  = '\u00ab'
			right = '\u00bb'
		)
		return fmt.Sprintf("%c%s%c", left, s, right)
	}

	var litlongMap map[string]string
	_litlong := func(s string) string {
		if t, ok := litlongMap[s]; ok {
			if t != "" {
				return t
			}
		}
		return s
	}

	var litMap map[string]string
	_lit := func(s string) string {
		if t, ok := litMap[s]; ok {
			if t == "" {
				return s
			}
			return t
		}
		return _untranslated(s)
	}

	loc.language = language
	switch loc.language {
	case localeEnglish:
		lit = func(s string) string {
			return s
		}
		litlongMap = translationLongEnglish
		llit = _litlong

	case localeCymru:
		litMap = translationCymru
		litlongMap = translationLongCymru
		lit = _lit
		llit = _litlong
	default:
		lit = func(s string) string {
			return _untranslated(s)
		}
		llit = func(s string) string {
			return s
		}
	}
}

var translationCymru = map[string]string{
	// main debugger menu
	"Debugger":        "Dedebuggydd",
	"Select ROM":      "Dewis ROM",
	"Reload":          "Adfer",
	"Save ROM":        "Cadw ROM",
	"Arrange Windows": "Trefnu Ffenestriau",
	"Quit":            "Gadael",
	"VCS":             "",
	"Tools":           "Offerion",
	"Coprocessor":     "Coprosesur",

	// menu bar messages
	"Halt for": "Stopio am",

	// window titles
	"Control":                      "Cydlynu",
	"CPU":                          "",
	"Disassembly":                  "Disasleiddio",
	"Preferences":                  "Darganfodion",
	"Log":                          "Cofnodion",
	"Terminal":                     "",
	"TIA":                          "",
	"TV Screen":                    "Sgrin Teledu",
	"Collisions":                   "Cymalau",
	"RAM":                          "Cof",
	"Peripherals":                  "Dyfeisiau Allanol",
	"Ports":                        "Portiau",
	"TIA (Video)":                  "TIA (Fideo)",
	"TIA (Audio)":                  "TIA (Awdio)",
	"Timer":                        "Amserwr",
	"Oscilloscope":                 "Osciloscop",
	"Audio Tracker":                "Trafodwr Sain",
	"Timeline":                     "Llinell Amser",
	"6507 Pinout":                  "Piniau'r 6507",
	"AtariVox Activity":            "AtariVox Gweithgaredd",
	"SaveKey EEPROM":               "",
	"SaveKey Activity":             "SaveKey Gweithgaredd",
	"EEPROM":                       "",
	"Activity":                     "Gweithgaredd",
	"DPC Registers":                "DPC Cofnodwyr",
	"DPC+ Registers":               "DPC+ Cofnodwyr",
	"Static Areas":                 "Ardalau Statig",
	"Memory Faults":                "Gwallau Cof",
	"Registers":                    "Cofnodwyr",
	"Profiling":                    "Proffilio",
	"Functions":                    "Ffwythiannau",
	"Globals":                      "Gwahanolion",
	"Locals":                       "Lleol",
	"Source":                       "Ffynhonnell",
	"Coprocessor Disassembly":      "Coprosesur Disasleiddio",
	"Coprocessor Memory Faults":    "Coprosesur Gwallau Cof",
	"Coprocessor Registers":        "Coprosesur Cofnodwyr",
	"Coprocessor Profiling":        "Coprosesur Proffilio",
	"Coprocessor Functions":        "Coprosesur Ffwythiannau",
	"Coprocessor Global Variables": "Coprosesur Gwahanolion Cyffredinol",
	"Coprocessor Local Variables":  "Coprosesur Lleol Cyffredinol",
	"Coprocessor Source":           "Coprosesur Ffynhonnell",
	"PlusROM Nick":                 "Enw Bach PlusROM",
	"PlusROM Network":              "Rhwydwaith PlusROM",
	"Cartridge RAM":                "Cof Cartredh",
	"Cassette Tape":                "Casét",
	"Supercharger Registers":       "Cofnodwyr Supercharger",
	"CDF Streams":                  "CDF Strwythoedd",
	"CDF Registers":                "CDF Cofnodwyr",
	"PXE Symbols":                  "PXE Symblau",
	"PXE Colours":                  "PXE Lliwiau",

	// select ROM window
	"Cancel":          "Diddymu",
	"Load %s":         "Llwytho %s",
	"Reload %s":       "Adfer %s",
	"Parent":          "Dirpryd",
	"No ROM Selected": "Dim ROM wedi'i dewis",

	// select ROM window - cartridge information
	"Name":         "Enw",
	"Mapper":       "",
	"Players":      "Chwaraewyr",
	"Manufacturer": "Gwneuthurwr",
	"Note":         "Nodyn",
	"Rarity":       "Rarwedd",

	// play screen overlay
	"Emulation: %s":         "Gweithredu: %s",
	"Rendering: waiting":    "Rhaglennu: yn aros",
	"Rendering: %03.2f fps": "Rhaglennu: %03.2f ffrâm/eiliad",
	"%s Clock: %.0f Mhz":    "Cloc %s: %.0f MHz",
	"%.1fx scaling":         "Graddfaintio %.1fX",
	"%d total scanlines":    "%d llinellau scannio cyfan",
	"%2.2fms/frame":         "%2.2fms / ffrâm",
	"%dms audio queue":      "%dms cylch sain",
	"Used":                  "Defnyddiedig",
	"Reserved":              "Cynnil",
	"GC Sweeps":             "Parcio GC",
	"GC CPU":                "CPU ar gyfer GC",

	// log window
	"Clear log":         "Glanhau Cofnodion",
	"Copy to clipboard": "Copïo i'r Clipfwrdd",

	// terminal window
	"Word wrap":                      "Gwraidd Llinellau",
	"Clear terminal":                 "Glanhau'r Terminel",
	"Save output to file":            "Cadw Allbwn i Ffeil",
	"Coprocessor Yield":              "Ysgogi Copractor",
	"could not save terminal output": "Methu Cadw Allbwn y Terminel i Ffeil",
	"terminal output saved to %s":    "Cadwyd Allbwn y Terminel i %s",

	// preferences window
	"Television":      "Teledu",
	"CRT":             "",
	"Playmode":        "Ffordd Chwarae",
	"Rewind":          "Ad-dal",
	"Cartridge":       "Cartredh",
	"Fonts":           "Ffontiau",
	"Locale":          "",
	"ARM":             "",
	"Save All":        "Cadw Pob Un",
	"Restore All":     "Adfer Pob Un",
	"Set %s Defaults": "Gosod Rhagdybiaethau %s",

	// dbgscr window
	"Debug Colours":    "Lliwiau Gwylio",
	"Cropping":         "Crogi",
	"Magnify on hover": "Geffyllo ar Lwytho",
	"Auto":             "Awtomatig",
	"NTSC":             "",
	"PAL":              "",
	"PAL60":            "",
	"PAL-M":            "",
	"SECAM":            "",

	"Frame":    "Ffram",
	"Cycle":    "Cyngylch",
	"Clock":    "Cloch",
	"Scanline": "Llinell",

	"TV Screen Geometry": "Geometreg Sgrin Teledu",
	"Scanlines":          "Llinellau",
	"Top":                "Uwch",
	"Bottom":             "Ganrif",
	"for frame %d":       "ar gyfer y ffram %d",

	"No overlay":   "Dim Crych",
	"VBLANK/VSYNC": "",
	"WSYNC":        "",
	"HMOVE":        "",
	"RSYNC":        "",
	"UNSYNCED":     "ANGHYDSONIAD",

	"No colour signal": "Dim signal lliw",

	"6507 program is running": "gorchymynion 6507 yn rhedeg",
	"6507 is not ready":       "6507 ddim yn parod",

	"Background": "Cefndir",
	"Playfield":  "Chwaerfa Gêm",
	"Player 0":   "Chwaraewr 0",
	"Player 1":   "Chwaraewr 1",
	"Missile 0":  "Misiail 0",
	"Missile 1":  "Misiail 1",
	"Ball":       "Pelêl",

	"[1st copy]":   "[Copi 1]",
	"[2nd copy]":   "[Copi 2]",
	"[3rd copy]":   "[Copi 3]",
	"%s [bank %s]": "%s [bancau %s]",

	"no new collision": "dim cyffwrsoedd newydd",

	"HMOVE delay: %d":                 "HMOVE differiad: %d",
	"HMOVE ripple: %d":                "HMOVE rhyglu: %d",
	"HMOVE latched":                   "HMOVE cynhaliwyd",
	"no HMOVE":                        "dim HMOVE",
	"no coprocessor":                  "dim coprosesur",
	"%s is idle":                      "%s ddim yn gweithio",
	"%s is feeding NOPs":              "%s yn cyflwyno NOPau",
	"%s feeding 6507":                 "%s yn cyflwyno i'r 6507",
	"%s and 6507 running in parallel": "%s a'r 6507 yn gweithio'n gyfochrog",

	// control window
	"Run":                             "Gweithredu",
	"Halt":                            "Stopio",
	"Step":                            "Camu",
	"Step Over":                       "Camu Drosodd",
	"Frame [+%d]":                     "Ffram [+%d]",
	"Number of frames":                "Nifer o fframau",
	"One":                             "Un",
	"Two":                             "Dau",
	"Three":                           "Tri",
	"Instruction":                     "Gorchymyn",
	"Performance":                     "Cyflymder",
	"running below requested FPS":     "rhedeg isod y FPS gofynedig",
	"running above requested FPS":     "rhedeg uwchben y FPS gofynedig",
	"running at requested FPS":        "rhedeg ar y FPS gofynedig",
	"below ideal frequency of %.0fHz": "isod yr amledd ideol o %.0f",
	"above ideal frequency of %.0fHz": "uwch yr amledd ideol o %.0f",
	"ideal frequency %.0fHz":          "amledd ideol %.0fHz",
	"Capture input & run":             "Cael mewnbwn ac gweithredu",
	"Capture input & continue":        "Cael mewnbwn ac parhau",
	"RMB to release input":            "Rhyddhau RMB i adfer",
	"RMB to halt & release input":     "Rhyddhau RMB i stopio ac adfer",

	// collisions window
	"Clear Collisions": "Glanhau Cyffwrsoedd",

	// cpu window
	"Jammed":                   "Troseddiad",
	"Status Register":          "Cofnodr Statws",
	"Last Cycle":               "Cyngylch Diwethaf",
	"[bank %d]":                "[banc %d]",
	"%s cycles":                "%s cyngylchau",
	"no execution yet":         "dim gweithredu eto",
	"Coloured status switches": "Switcheu statws lliwus",
	"%s Step Instruction":      "%s Camu Gorchymyn",

	// disassembly window
	"disassembling...":                         "datgylchedd...",
	"Scroll to 6507 resume address":            "Gylchynu i gyfeiriad ail-ddechrau'r 6507",
	"Non-Cartridge execution. No disassembly.": "Gweithredu heb gartref. Ddim datgylchedd.",
	"Scroll to PC address":                     "Gylchynu i gyfeiriad y PC",
	"bank":                                     "banc",
	"View":                                     "Gweld",
	"Viewing":                                  "Yn gweld",
	"bank %d":                                  "banc %d",
	"CPU Bugs":                                 "buggiau CPU",
	"Page Faults":                              "Gwallau Tudalen",
	"Follow CPU":                               "Dilyn y CPU",
	"Use Colour":                               "Defnyddio lliw",
	"Show Sequential":                          "Dangos yn Dilynol",
	"Group by Scanline":                        "Grŵp yn ôl Llinell",
	"Coprocessor is executing":                 "Yn gweithredu'r coprosesur",
	"Executing non-cartridge addresses!":       "Gweithredu cyfeiriadau heb gartref!",
	"Nothing in disassembly yet":               "Dim yn datgylchedd eto",
	"Bytecode":                                 "Cod Byte",
	"Address":                                  "Cyfeiriad",
	"Operator":                                 "Gweithredydd",
	"Operand":                                  "Gwerth",
	"breakpoint on %s":                         "breakpoint ar %s",
	"coprocessor executing":                    "coprosesur yn gweithredu",
	"never been executed":                      "dyw ddim wedi gweithredu byth",
	"last took %s cycles":                      "cymryd %s cyngylch",

	// ram window
	"in stack":                          "yn y stac",
	"PC address in event of RTS: $%04x": "Cyfeiriad y PC ar y RTS: $%04x",

	// (byte grid)
	"previously $%02x, now $%02x": "Yn newid o $%02x i $%02x",

	// peripherals window
	"Left":             "Chwith",
	"Right":            "Dde",
	"None":             "Dim",
	"24char":           "",
	"ASCII":            "",
	"no visualisation": "Dim gweledigaeth",
	"Stick":            "Stic",
	"Paddles":          "Pedals",
	"Keypad":           "Pad Cyfluniadau",
	"Gamepad":          "Pad Gêm",
	"SaveKey":          "",
	"AtariVox":         "",

	// ports window
	"Latch":  "Cynhaliant",
	"Ground": "DDaear",

	// tia (video)
	"Foreground":                     "Yn y Blaen",
	"Reflected":                      "Adlewyrchedig",
	"Scoremode":                      "Modd Score",
	"Priority":                       "Priodoledd",
	"Colour":                         "Lliw",
	"Vert. Delay":                    "Daliad Ffertigol",
	"New Gfx":                        "Gwefryd Newydd",
	"Old Gfx":                        "Gwefryd Hen",
	"[currently moving]":             "[yn symud]",
	"drawing":                        "darlunio",
	"[prev. nusiz]":                  "[nusiz blaenorol]",
	"latching":                       "cynhaliant",
	"2nd copy":                       "copi 2",
	"3rd copy":                       "copi 3",
	"Enabled":                        "Galluog",
	"Reset-to-Player":                "Reset-to-Player",
	"one copy":                       "un copi",
	"two copies [close]":             "dau gopi [close]",
	"two copies [med]":               "dau gopi [med]",
	"three copies [close]":           "tri chopi [close]",
	"two copies [wide]":              "dau gopi [wide]",
	"double size":                    "dwywaith maint",
	"three copies [med]":             "tri chopi [med]",
	"quad size":                      "pedwarwaith maint",
	"single width":                   "lled sengl",
	"double width":                   "dwywaith lled",
	"quad width":                     "pedwarwaith lled",
	"double-quad width":              "pedwar-dwywaith lled",
	"Last reset at clock %03d":       "Ail-dychweliad diwethaf ar glock %03d",
	"First copy draws at clock %03d": "Yr ailgopiad cyntaf yn taro ar glock %03d.",
	"(the scoremode flag affects the color of the playfield)":       "(mae'r baner Scoremode yn effeithio ar liwiau'r maes chwarae)",
	"Changes take effect going forward and will likely not persist": "Newidiadau'n effeithio o hyn ymlaen, ni chaiff eu cadw.",

	// timer window
	"Ticks": "Tigi",

	// timeline window
	"Save Timeline to CSV":                "Gofnodi Llinell Amser i CSV",
	"Set Comparison to Frame %d":          "Gosod Cymharu i Ffram %d",
	"Unlock Comparison Frame":             "Rhyddhau Ffram Cymharu",
	"Lock Comparison Frame (at frame %d)": "Cloi Ffram Cymharu (ar ffram %d)",
	"No rewind history":                   "Dim Hanes Ad-dal",
	"Rewind between %d and %d":            "Ad-ddal Rhwng %d a %d",
	"Comparing frame %d":                  "Cymharu Ffram %d",
	"Frame %d":                            "Ffram %d",
	"%d Scanlines":                        "%d Llinellau Sgorio",
	"No VSYNC":                            "Dim VSYNC",
	"%.02f%% WSYNC":                       "%.02f%% Gwrthdaliad",
	"%.02f%% Coproc":                      "%.02f%% Coprosesur",
	"Backward":                            "Cefnol",
	"Forward":                             "Ymlaen",

	// oscilloscope window
	"Stereo":         "Stereofonig",
	"Mono":           "Unffônol",
	"VCS Output":     "Allbwm VCS",
	"TV Output (%s)": "Allbwn Teledu (%s)",

	// audio tracker window
	"Audio tracker history is empty": "Hanes y tracwr sain yn wag",
	"Clear note history":             "Glanhau hanes y nodyn",
	"Clock: %d":                      "Cloch: %d",
	"Distortion":                     "Torriannau",
	"Export to .tia":                 "Esgusgu i .tia",
	"Frame: %d":                      "Ffram: %d",
	"Replay":                         "Ail-gychwyn",
	"Rewind to frame %d":             "Ad-ddal i ffram %d",
	"Scanline: %d":                   "Llinell Sgorio: %d",

	// 6507 pinout window
	"Cartridge is using a non-standard cartridge bus": "Mae'r cartref yn defnyddio bus cartref anystandart",
	"Bus":     "Bus",
	"Data":    "Data",
	"Writing": "Sgrifennu",
	"Reading": "Darllen",

	// savekey eeprom window
	"Page":                     "Tudalen",
	"Scratchpad":               "Pad Scrabwch",
	"No pages accessed yet":    "Nid oes tudalennau wedi'u haelogi eto",
	"Show Accessed Pages Only": "Dangos Tudalennau Aelodiad yn Unig",
	"Jump to Scratchpad":       "Trosi i'r Pad Scrabwch",
	"Save to disk":             "Cadw ar Ddysg",

	// savekey/atarivox activity window
	"Stopped":         "Stopiwyd",
	"Starting":        "Yn dechrau",
	"Getting address": "Caiff cyfeiriad",
	"Receiving":       "Caiff derbyn",
	"Ending":          "Yn gorffen",

	// i2c trace
	"%s high": "%s uchel",
	"%s low":  "%s isel",

	// preferences window
	"Monitor Sync":                       "Sinc Monitwr",
	"Immediate updates":                  "Diweddariadau Cynnar",
	"Sync with vertical retrace":         "Cydgyfeirio â Rhewr Fertigol",
	"Adaptive VSYNC":                     "VSYNC Adaptydd",
	"Swap Interval":                      "Cyfnod Trosi",
	"Active Pause Screen":                "Sgrîn Gweithredol Paratoi",
	"Use Paddle On Mouse Capture":        "Defnyddio Paddle wrth Ryngwyneb Llygoden",
	"Enable Video Recording Hotkey":      "Galluogi Maethyn Cofnodi Fideo",
	"Notifications":                      "Rhybuddion",
	"Controller Changes":                 "Newidiadau Rheolyddwr",
	"PlusROM Network Activity":           "Gweithgaredd Rhwydwaith PlusROM",
	"Supercharger Tape Motion":           "Symudiad Bwledi Supercharger",
	"Audio Mute Indicator":               "Dangoswr Tawelhau Sain",
	"Visibility":                         "Ymddangosiad",
	"FPS Overlay":                        "Gorwedd FPS",
	"Frame Queue Meter":                  "Cyfrifwr Fframau",
	"Audio Queue Meter":                  "Cyfrifwr Dail Sain",
	"Memory Usage":                       "Defnyddio Cof",
	"Display":                            "Ymddangosiad",
	"Audio Muted (in debugger)":          "Sain wedi'i Thawelu (yn y Debugger)",
	"Open Terminal on Error":             "Agor Termau ar Gwall",
	"Show Tooltips":                      "Dangos Tooltips",
	"Show Thumbnail in Timeline":         "Dangos Llun Bach yn y Llinell Amser",
	"Light Background for Debug Colours": "Cefndir Golau ar gyfer Lliwiau'r Debugger",
	"6507 Disassembly":                   "Datgylchedd 6507",
	"Use Symbols":                        "Defnyddio Symbolau",
	"Listing in Colour":                  "Rhestr Lliwus",
	"Max Entries":                        "Faint Max Entri",
	"Randomisation":                      "Ail-drefnu",
	"Random State (on startup)":          "Cyflwr Arhapol (ar Gyflym)",
	"Random Pins":                        "Piniau Arhaphol",
	"Audio":                              "Sain",
	"Muted":                              "Tawel",
	"Stereo Sound":                       "Sain Stereofonig",
	"Discrete Channels":                  "Chanellau Discret",
	"Narrow":                             "Hŵl",
	"Wide":                               "Lled",
	"Very Wide":                          "Lled Eithafol",
	"Separation":                         "Gwaharddiant",
	"TIA Revision":                       "Ail-dargraffiad TIA",
	"SpeakJet Emulation":                 "Emlydd SpeakJet",
	"Volume Gain":                        "Cynyddu Cyfaint",
	"Use Festival Output":                "Defnyddio Allbwn Festival",
	"Festival Path":                      "Lôn Festival",
	"Phonetic Subtitles":                 "Isdeilliadau Ffonetig",
	"GUI Font Size":                      "Maint Ffôn Rhyngwyneb",
	"Terminal Font Size":                 "Maint Ffôn Termau",
	"Code Font Size":                     "Maint Ffôn Cod",
	"Line spacing in ARM Code window":    "Gofal Llinellau yn ffenestr Cod ARM",
	"Use Bevel":                          "Defnyddio Bevel",
	"Frequency":                          "Cyfradd",

	// preferences window - tia revisions
	"Late VDEL gfx":         "Gwefryd Diddymu VDEL Oherwydd Gwan",
	"RESPx under HMOVE":     "RESPx wrth HMOVE",
	"Late RESPx":            "RESPx Gwan",
	"Early Scancounter":     "Scancounter Cynnar",
	"Late Playfield":        "Playfield Oherwydd Gwan",
	"Lost MOTCK":            "MOTCK wedi'i Golli",
	"Players/Missiles/Ball": "Chwaraewyr / Misiail / Pelêl",
	"HBLANK threshold":      "Threshhold HBLANK",

	// preferences window - television tab
	"Black & White":                  "Du a Gwyn",
	"Brightness":                     "Gwlynn",
	"Contrast":                       "Gwrthgyferbyniad",
	"Saturation":                     "Cryfder Lliw",
	"Hue":                            "Llwydred",
	"Naive SECAM Signal":             "Signal SECAM Syml",
	"Synchronisation":                "Cydgyfeirio",
	"VSYNC Scanlines Required":       "Llinellau Sgorio VSYNC a Oes Angen nhw",
	"%d scanlines":                   "%d llinell sgori",
	"Immediate synchronisation":      "Cydgyfeirio Cyflym",
	"Synchronised on start":          "Cydgyfiredig ar Ddechrau",
	"Abort on bad VSYNC":             "Taro Allan ar VSYNC Gwallusgaredig",
	"Abort on changed VBLANK bounds": "Taro Allan Ar newid Cyfyngiadau VBLANK",
	"NTSC Colour Signal":             "Sianal Lliw NTSC",
	"Phase Adjust":                   "Addasu Cyfnodoldeb",
	"PAL Colour Signal":              "Sianal Lliw PAL",
	"Television settings not supported for %s": "Nid yw gosodiadau teledu yn cael eu cefnogi ar gyfer %s",

	// preferences window - crt tab
	"Curve":                 "Grom",
	"Blue Ambient Light":    "Golau Cefndir Las",
	"Shadow Mask":           "Masged Sêr Shadow",
	"Interference/Ghosting": "Gwirfoddiant/Gwyliau",
	"Chromatic Aberration":  "Gwyriadion Chromatig",
	"Phosphor":              "Fosfforeg",
	"Sharpness":             "Clirdechd",
	"Black Level":           "Lleoliad Du",
	"Rounded Corners":       "Corneli Grom",
	"Shine":                 "Gloes",
	"Pixel Perfect":         "Pwysau Perffaith",

	"flat":                "lledaidd",
	"a little curved":     "ychydig grom",
	"very curved":         "gormod cromi",
	"very fast":           "eithafol cyflym",
	"very high bloom":     "bloom eithafol uchel",
	"high bloom":          "bloom uchel",
	"low bloom":           "bloom isel",
	"very low bloom":      "dim bloom",
	"very high":           "eithafol uchel",
	"high":                "uchel",
	"low":                 "isel",
	"very low":            "eithafol isel",
	"very visible":        "eithafol",
	"visible":             "gweld",
	"faint":               "ychydig gweladwy",
	"very faint":          "dim gweladwy",
	"very slow":           "gormod araf",
	"slow":                "araf",
	"fast":                "cyflym",
	"very soft":           "gormod meddal",
	"soft":                "meddal",
	"sharp":               "clir",
	"very sharp":          "eithafol clir",
	"very light":          "dim du",
	"light":               "golau",
	"dark":                "du",
	"extremely round":     "eithafol grom",
	"very round":          "gormod cromi",
	"quite rounded":       "ychydig yn grom",
	"hardly round at all": "dim ond ychydig grom",
	"extreme fade":        "ffade eithafol",
	"high fade":           "fade uchel",
	"tiny fade":           "fade ychydig",
	"no fade":             "dim fade",

	// preferences window - cartridge tab
	"Current ROM does not have an ARM coprocessor": "Nid oes coprosesur ARM yn y ROM bresennol",
	"Immediate ARM Execution":                      "Gweithredu ARM Lefel",
	"Driver":                                       "Cyrraeddwr",
	"Clock Speed":                                  "Cyflymder Cloch",
	"Cycle Regulator":                              "Rheolydd Cyngylchau",
	"Abort on Memory Fault":                        "Taro Allan ar Gwall Cof",
	"Executable Memory Check":                      "Gwirio Cof Gweithredoladwy",
	"Undefined Symbols Warning":                    "Rhybudd Symbolau Anwybodedig",
	"Set ARM Defaults":                             "Gosod Gwerthoedd Rhagdybiaethol ARM",
	"PlusROM":                                      "PlusROM",
	"Current ROM is not a PlusROM":                 "Nid yw'r ROM bresennol yn PlusROM",
	"SARA":                                         "SARA",
	"Current ROM does not have a SARA chip":        "Nid oes cip SARA yn y ROM bresennol",
	"Emulate Cycle Limitations":                    "Ail-dargraffiadu Cyfyngiadau Cyngylch",
	"Disabled":                                     "Analluog",
	"Partial":                                      "Rhannol",
	"Full":                                         "Llawn",
	"Nick":                                         "Enw Bach",
	"Change your PlusROM nick with care":           "Newidiwch eich Enw Bach PlusROM yn ofalus",

	// coprocessor disassembly
	"%s is an unsupported architecture":   "Mae %s yn architectura nad yw wedi'i chynnal",
	"No disassembly available":            "Nid oes datgylchedd ar gael",
	"No recent disassembly available":     "Nid oes datgylchedd diweddar ar gael",
	"Coprocessor disassembly is disabled": "Mae datgylchedd y coprosesur wedi'i analluogi",
	"Disassembly Enabled":                 "Datgylchedd wedi'i allbwyntio",
	"Last Execution":                      "Diwethaf Gweithrediad",
	"Executed in Immediate Mode":          "Gweithredwyd yn y Modd Lefel",
	"Recent execution unavailable":        "Nid oes gweithrediad diweddar ar gael",
	"No sourcecode available":             "Nid oes cod ffynhonnell ar gael",
	"Total Cycles":                        "Cyfan Cyngylchau",
	"Cycles":                              "Cyngylchau",

	// coproc globals window
	"No source files available":        "Nid oes ffeiliau ffynhonnell ar gael",
	"No global variable in the source": "Nid oes newidwyr cyffredinol yn y ffynhonnell",
	"Hotlist":                          "Rhestr Gwres",
	"Type":                             "Math",
	"Value":                            "Gwerth",
	"Hide unlocatable variables":       "Cuddio newidwyr an-leoladwy",
	"Goto Definition":                  "Ei Feintio",
	"Remove from Hotlist":              "Tynnu o'r Rhestr Gwres",
	"Add to Hotlist":                   "Ychwanegu i'r Rhestr Gwres",
	"Clear Hotlist":                    "Clirio'r Rhestr Gwres",
	"Save Hotlist to CSV":              "Cadw'r Rhestr Gwres i Ffeil CSV",
	"Save Globals to CSV":              "Cadw'r Newidwyr Cyffredinol i Ffeil CSV",
	"Error on Resolve":                 "Gwall wrth Ddatrys",
	"%d bytes":                         "%d bytau",
	"is an array of %d elements":       "yn ffwythiant o %d elfennau",
	"is a struct of %d members":        "yn strwythur o %d aelodau",
	"Converted Value":                  "Gwerth Newidiedig",
	"not locatable":                    "an-leoladwy",

	// coproc memory faults window
	"No memory faults":                "Dim gwall cof",
	"Category":                        "Categori",
	"Event":                           "Digwyddiad",
	"Instruction Address":             "Cyfeiriad Gorchymyn",
	"Function":                        "Ffwythiant",
	"likely null pointer dereference": "Yn debyg mae'n dargyfeiriad pwyntir gwaelod",
	"No source for this instruction":  "Dim ffynhonnell ar gyfer y gorchymyn hwn",
	"Show Source in Tooltip":          "Dangos Ffynhonnell yn y Ddeialu",
	"Clear":                           "Clirio",
	"Stack collision detected":        "Gwrthdaro Stack wedi'i ddarganfod",

	// coproc memory faults category strings
	"program memory":           "cynnil cof rhaglenni",
	"null dereference":         "dargyfeiriad pwyntir gwaelod",
	"stack collision":          "gwrthdaro stack",
	"illegal address":          "cyfeiriad amhriodol",
	"misaligned addressing":    "cyfeiriad mewn safle anghyfesur",
	"unimplemented peripheral": "periferaid heb eu cyflwyno",
	"undefined symbol":         "symbol heb ei ddiffinio",

	// coproc functions window
	"No functions defined": "Dim ffwythiannau wedi'u diffinio",
	"File":                 "Ffeil",

	// coproc locals window
	"No local variables currently visible": "Dim newidynnau lleol yn weladwy ar hyn o bryd",
	"Remove Strobe":                        "Tynnu Strobe",
	"Set Strobe":                           "Gosod Strobe",
	"%s line %d":                           "%s llinell %d",

	// coproc source window
	"Focus Yield Line":                     "Llinell Ysgogi Ffocws",
	"Highlight Comments & String Literals": "Amlygu Cynrychioliad a Llythrennau String",
	"Save Source to CSV":                   "Cadw Ffynhonnell yn CSV",
	"No File Selected":                     "Dim Ffeil Wedi'i Dewis",
	"This function is inlined":             "Mae'r ffwythiant hwn wedi'i linio",

	// coproc profiling window
	"Export Max Function Cycles to JSON": "Esgusgo Cyfrifiadau Gweithrediad Ffwythiant Mwyaf i JSON",
	"Source Lines":                       "Llinellau Ffynhonnell",
	"Focus":                              "Canolbwyntio",
	"Reset Now":                          "Ailosod Nawr",
	"Statistics will be reset for the next TV frame": "Bydd ystadegau'n cael eu hailosodi ar gyfer ffram teledu nesaf",
	"Reset Statistics":              "Ailosod Ystadegau",
	"Hide Unexecuted Items":         "Cuddio Eitemau Di-waithredu",
	"Percentile Figures":            "Ffigurau Cantil",
	"Cumulative Figures":            "Ffigurau Cyfunol",
	"Cycles/Call":                   "Cyngylchau/Galwad",
	"frame":                         "ffram",
	"Screen":                        "Sgrin",
	"screen":                        "sgrin",
	"VBLANK":                        "VBLANK",
	"Overscan":                      "Overscan",
	"overscan":                      "overscan",
	"%s activity in most recent %s": "Gweithgaredd %s yn y %s ddiweddaraf",
	"No %s activity in the most recent frame":                       "Dim gweithgaredd %s yn y ffram ddiweddaraf",
	"No %s activity during %s":                                      "Dim gweithgaredd %s yn ystod %s",
	"No performance profile":                                        "Dim profil perfformiad",
	"No functions have been executed during VBLANK yet":             "Nid oes ffwythiannau wedi'u gweithredu yn ystod VBLANK eto",
	"No functions have been executed during the visible screen yet": "Nid oes ffwythiannau wedi'u gweithredu yn ystod y sgrin weladwy eto",
	"No functions have been executed during Overscan yet":           "Nid oes ffwythiannau wedi'u gweithredu yn ystod Overscan eto",
	"No functions have been executed yet":                           "Nid oes ffwythiannau wedi'u gweithredu eto",
	"Line":                                                          "Llinell",
	"Avg":                                                           "Cyfartaledd",
	"Max":                                                           "Mwyaf",
	"Content":                                                       "Cynnwys",
	"No lines have been executed during VBLANK yet":                 "Nid oes llinellau wedi'u gweithredu yn ystod VBLANK eto",
	"No lines have been executed during the visible screen yet":                   "Nid oes llinellau wedi'u gweithredu yn ystod y sgrin weladwy eto",
	"No lines have been executed during overscan yet":                             "Nid oes llinellau wedi'u gweithredu yn ystod Overscan eto",
	"No lines have been executed yet":                                             "Nid oes llinellau wedi'u gweithredu eto",
	"This entry represent all lines of code in %s":                                "Mae'r mynegiad hwn yn cynrychioli popeth o linellau cod ym mhob %s",
	"%s contains no executable lines":                                             "Does dim llinellau gweithredadwy yn %s",
	"This function has not been executed during VBLANK yet":                       "Nid oes y ffwythiant hwn wedi'i weithredu yn ystod VBLANK eto",
	"This function has not been executed during the visible screen yet":           "Nid oes y ffwythiant hwn wedi'i weithredu yn ystod y sgrin weladwy eto",
	"This function has not been executed during Overscan yet":                     "Nid oes y ffwythiant hwn wedi'i weithredu yn ystod Overscan eto",
	"Ths function has not been executed yet":                                      "Nid oes y ffwythiant hwn wedi'i weithredu eto",
	"Function accounted for %.02f%% of ARM time in the VBLANK last frame":         "Ychwanegodd y ffwythiant hwn %.02f% o amser ARM yn ystod VBLANK ar y ffram olaf",
	"Function accounted for %.02f%% of ARM time in the Visible Screen last frame": "Ychwanegodd y ffwythiant hwn %.02f% o amser ARM yn ystod y Sgrin Weladwy ar y ffram olaf",
	"Function accounted for %.02f%% of ARM time in the Overscan last frame":       "Ychwanegodd y ffwythiant hwn %.02f% o amser ARM yn ystod Overscan ar y ffram olaf",
	"Function accounted for %.02f%% of ARM time last frame":                       "Ychwanegodd y ffwythiant hwn %.02f% o amser ARM ar y ffram olaf",
	"Scale Statistics": "Graddio Ystadegau",
	"Executed in":      "Wedi'i weithredu yn",
	"Visible Screen":   "Sgrin Weladwy",

	// plusrom windows
	"ID":          "ID",
	"Hostname":    "Hosbwn",
	"Path":        "Lôn",
	"Send Buffer": "Buffer Anfon",

	// cartridge RAM window
	"mapped":    "mapiedig",
	"unmapped":  "annapiedig",
	"ready":     "parod",
	"%d cycle":  "%d cyngylch",
	"%d cycles": "%d cyngylchau",

	// cartridge static memory window
	"Origin":            "Gwreiddiol",
	"Memtop":            "Pen Cof",
	"Dump to file":      "Esgusgu i ffeil",
	"Current area '%s'": "Ardal bresennol '%s'",
	"All areas":         "Pob ardal",

	// cassette tape window
	"Counter": "Cyfrifwr",

	// supercharger registers window
	"last write $%02x to $%04x": "yr olaf wedi'i ysgrifennu $%02x i $%04x",
	"no writes yet":             "dim ysgrifeniadau eto",
	"Delay":                     "Daliad",
	"RAM Write":                 "Ysgrifenniad Cof",
	"ROM Power":                 "Pŵer ROM",

	// DPC window
	"Random Number Generator": "Genradydd Rhifau Anrhagweladwy",
	"Data Fetchers":           "Gofynwyr Data",
	"Low":                     "Isel",
	"High":                    "Uchel",

	// DPC+ registers window
	"Fast Fetch":          "Gwella Cyflymder",
	"Fractional Fetchers": "Cyfrifwyr Ffracsiynol",
	"Increment":           "Cynyddu",
	"Count":               "Cyfrif",
	"Music Fetchers":      "Cyfrifwyr Cerddoriaeth",
	"Waveform":            "Olwyn Dŵr",
	"Freq":                "Cyfradd",

	// CDF registers window
	"Pointers":    "Pwyntwyr",
	"Increments":  "Cynyddiadau",
	"Sample Mode": "Modd Ynys",

	// CDF streams window
	"Datastream":         "Strwyth Dŵr Data",
	"Pointer":            "Pwyntir",
	"from datastream %d": "o'r strwyth ddata %d",
	"Stream length":      "Hafaliad Strwyth Dŵr",
	"Track Screen Size":  "Maint Sgrin y Traeth",
	"Clear Colours":      "Glanhau Lliwiau",

	// PXE windows
	"Show Indicators":            "Dangos Arwyddion",
	"PXE memory not initialised": "Cof PXE heb ei chyflwyno eto",
	"Symbol":                     "Symblau",
	"Palette Index":              "Rhestr Palet",
	"No PXE symbols available":   "Dim symbolau PXE ar gael",
	"Colour symbols only":        "Symblau lliw yn unig",

	// common translation in coprocessor windows (tooltips etc.)
	"Line: %d":       "Llinell: %d",
	"Lines: %d - %d": "Llinellau: %d - %d",

	// filter widget
	"no filter":      "dim filtro",
	"Case Sensitive": "Sensitib i'r Gair",
	"Prefix Only":    "Dim ond y Rhagddodiad",

	// fuzzy file
	"no matches": "dim cyfatebion",
	"%d entries": "%d mynediadau",
	"one match":  "un cyfatebiad",
	"%d matches": "%d gyfatebion",
}

var translationLongEnglish = map[string]string{
	// long messages
	"REWIND_CHANGE":     "Changing these values will cause the existing rewind history to be lost",
	"REWIND_HIGH_FREQ":  "Higher rewind frequencies may cause the rewind controls to feel sluggish",
	"ONE_BEVEL":         "There is currently only one bevel available. Future versions will allow a wider selection",
	"ATARIVOX_MUTE":     "Emulation audio is currently muted. There will be no AtariVox output even though the engine is currently enabled",
	"UNLOCATED_VARB":    "A unlocatable variable is a variable has been removed by the compiler's optimisation process",
	"NO_GLOBAL_HOTLIST": "No global variables have been added to the hotlist",

	// coproc disassembly window
	"COPROC_DISASM_CHANGED": "State of execution has recently changed. Last execution details currently unavailable.",

	// coproc profiling window
	"CALLSTACK_INDETERMINATE": "This function has been called as part of a call stack that could not be discerned accurately. The figures will be inaccurate.",
	"RELATIVE_PROFILING":      "When selected the values in the table are scaled so they are relative to the function rather than to the program as a whole.",
	"DRIVER_DESCRIPTION":      "Instructions that are executed outside of the ROM and in the driver",

	// coproc memory faults window
	"MEMORY_FAULT_STACK": "Results of memory access are unreliable after a stack collision",

	// common translation in coprocessor windows (tooltips etc.)
	"IMMEDIATE_PROFILING_WARN": "Emulation in 'immediate ARM execution' mode. Profiling unavailable",
	"OPTIMISED_PROFILING_WARN": "Source compiled with optimisation. Some profiling results may be misleading",
}

var translationLongCymru = map[string]string{
	// long messages
	"REWIND_CHANGE":     "Bydd newid y gwerthoedd hyn yn achosi i'r hanes Ad-ddal bresennol golli ei ddigon",
	"REWIND_HIGH_FREQ":  "Mae cyfraddau Ad-ddal uwch yn gallu achosi i rheoliadau'r Ad-ddal edrych fel bod nhw'n wan",
	"ONE_BEVEL":         "O'r presennol, dim ond un bevel sydd ar gael. Bydd fersiynau dyfodol yn caniatáu dewis llawer ehangach",
	"ATARIVOX_MUTE":     "Mae sain yr emlydd wedi'i thawelu ar hyn o bryd. Ni fydd unrhyw allbwn AtariVox yn cael ei gynnal, er bod y peiriant wedi'i allbwyntio ar hyn o bryd",
	"UNLOCATED_VARB":    "Mae newidwr an-leoladwy yn newidwr wedi'i dynnu gan y broses optimeiddio'r cyfrifydd",
	"NO_GLOBAL_HOTLIST": "Nid oes unrhyw newidwyr cyffredinol wedi'u hychwanegu i'r Rhestr Gwres",

	// coproc disassembly window
	"COPROC_DISASM_CHANGED": "Mae cyflwr y gweithrediad wedi newid yn ddiweddar. Mae manylion diwethaf yr gweithrediad ar hyn o bryd heb eu cyrraedd",

	// coproc profiling window
	"CALLSTACK_INDETERMINATE": "Mae'r ffwythiant hwn wedi'i alw fel rhan o stoc gynnig nad ydynt yn cael eu dadansoddi'n gywir. Yn ddibrynhir ar gyfer cyfrifo. Bydd y ffigurau yn anghywir.",
	"RELATIVE_PROFILING":      "Pan yw'n cael ei ddewis, mae gwerthoedd y tabl wedi'u graddio fel bod nhw'n gymharol i'r ffwythiant yn hytrach na'r rhaglen yn ei gyfanradd.",
	"DRIVER_DESCRIPTION":      "Gorchymynion a weithredir allan o'r ROM ac yn y cyrraeddwr",

	// coproc memory faults window
	"MEMORY_FAULT_STACK": "Mae canlyniadau mynegiad cof yn anghywir ar ôl gwrthdaro stack",

	// common translation in coprocessor windows (tooltips etc.)
	"IMMEDIATE_PROFILING_WARN": "Ail-dargraffiad mewn modd gweithredu ARM llefel. Dim profil ar gael",
	"OPTIMISED_PROFILING_WARN": "Mae'r ffynhonnell wedi'i gofewyd gyda optimeiddio. Gall canlyniadau rhai profio fod yn amheus",
}

func init() {
	if len(translationLongCymru) != len(translationLongEnglish) {
		panic("different numer of entries in long translations for english and welsh")
	}
}
