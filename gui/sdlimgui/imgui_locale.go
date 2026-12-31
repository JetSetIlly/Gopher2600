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
	"os"
	"strings"

	"github.com/jetsetilly/gopher2600/locale"
	"github.com/jetsetilly/gopher2600/logger"
	"github.com/jetsetilly/gopher2600/resources"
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

const defaultLanguage = "English"

func newLocales() (*locale.Locales, error) {
	var loc *locale.Locales

	pth, err := resources.JoinLoadPath("locale")
	if err != nil {
		if !os.IsNotExist(err) {
			return loc, err
		}
	}

	loc = locale.Initialise(pth, locale.Catalogue{
		Language:    defaultLanguage,
		Translation: localeEnglish,
	}, logger.Writer())

	lit = loc.Lit

	return loc, nil
}

var localeEnglish = map[string]string{
	// main debugger menu
	"Debugger":        "",
	"Select ROM":      "",
	"Reload":          "",
	"Save ROM":        "",
	"Arrange Windows": "",
	"Quit":            "",
	"VCS":             "",
	"Tools":           "",
	"Coprocessor":     "",

	// menu bar messages
	"Halt for": "",

	// window titles"
	"Control":                      "",
	"CPU":                          "",
	"Disassembly":                  "",
	"Preferences":                  "",
	"Log":                          "",
	"Terminal":                     "",
	"TIA":                          "",
	"TV Screen":                    "",
	"Collisions":                   "",
	"RAM":                          "",
	"Peripherals":                  "",
	"Ports":                        "",
	"TIA (Video)":                  "",
	"TIA (Audio)":                  "",
	"Timer":                        "",
	"Oscilloscope":                 "",
	"Audio Tracker":                "",
	"Timeline":                     "",
	"6507 Pinout":                  "",
	"AtariVox Activity":            "",
	"SaveKey EEPROM":               "",
	"SaveKey Activity":             "",
	"EEPROM":                       "",
	"Activity":                     "",
	"DPC Registers":                "",
	"DPC+ Registers":               "",
	"Static Areas":                 "",
	"Memory Faults":                "",
	"Registers":                    "",
	"Profiling":                    "",
	"Functions":                    "",
	"Globals":                      "",
	"Locals":                       "",
	"Source":                       "",
	"Coprocessor Disassembly":      "",
	"Coprocessor Memory Faults":    "",
	"Coprocessor Registers":        "",
	"Coprocessor Profiling":        "",
	"Coprocessor Functions":        "",
	"Coprocessor Global Variables": "",
	"Coprocessor Local Variables":  "",
	"Coprocessor Source":           "",
	"PlusROM Nick":                 "",
	"PlusROM Network":              "",
	"Cartridge RAM":                "",
	"Cassette Tape":                "",
	"Supercharger Registers":       "",
	"CDF Streams":                  "",
	"CDF Registers":                "",
	"PXE Symbols":                  "",
	"PXE Colours":                  "",

	// select ROM window
	"Cancel":          "",
	"Load %s":         "",
	"Reload %s":       "",
	"Parent":          "",
	"No ROM Selected": "",

	// select ROM window - cartridge information
	"Name":         "",
	"Mapper":       "",
	"Players":      "",
	"Manufacturer": "",
	"Note":         "",
	"Rarity":       "",

	// play screen overlay
	"Emulation: %s":         "",
	"Rendering: waiting":    "",
	"Rendering: %03.2f fps": "",
	"%s Clock: %.0f Mhz":    "",
	"%.1fx scaling":         "",
	"%d total scanlines":    "",
	"%2.2fms/frame":         "",
	"%dms audio queue":      "",
	"Used":                  "",
	"Reserved":              "",
	"GC Sweeps":             "",
	"GC CPU":                "",

	// log window
	"Clear log":         "",
	"Copy to clipboard": "",

	// terminal window
	"Word wrap":                      "",
	"Clear terminal":                 "",
	"Save output to file":            "",
	"Coprocessor Yield":              "",
	"could not save terminal output": "",
	"terminal output saved to %s":    "",

	// preferences window
	"Television":      "",
	"CRT":             "",
	"Playmode":        "",
	"Rewind":          "",
	"Cartridge":       "",
	"Fonts":           "",
	"Locale":          "",
	"ARM":             "",
	"Save All":        "",
	"Restore All":     "",
	"Set %s Defaults": "",

	// dbgscr window
	"Debug Colours":    "",
	"Cropping":         "",
	"Magnify on hover": "",
	"Auto":             "",
	"NTSC":             "",
	"PAL":              "",
	"PAL60":            "",
	"PAL-M":            "",
	"SECAM":            "",

	"Frame":    "",
	"Cycle":    "",
	"Clock":    "",
	"Scanline": "",

	"TV Screen Geometry": "",
	"Scanlines":          "",
	"Top":                "",
	"Bottom":             "",
	"for frame %d":       "",

	"No overlay":   "",
	"VBLANK/VSYNC": "",
	"WSYNC":        "",
	"HMOVE":        "",
	"RSYNC":        "",
	"UNSYNCED":     "",

	"No colour signal": "",

	"6507 program is running": "",
	"6507 is not ready":       "",

	"Background": "",
	"Playfield":  "",
	"Player 0":   "",
	"Player 1":   "",
	"Missile 0":  "",
	"Missile 1":  "",
	"Ball":       "",

	"[1st copy]":   "",
	"[2nd copy]":   "",
	"[3rd copy]":   "",
	"%s [bank %s]": "",

	"no new collision": "",

	"HMOVE delay: %d":                 "",
	"HMOVE ripple: %d":                "",
	"HMOVE latched":                   "",
	"no HMOVE":                        "",
	"no coprocessor":                  "",
	"%s is idle":                      "",
	"%s is feeding NOPs":              "",
	"%s feeding 6507":                 "",
	"%s and 6507 running in parallel": "",

	// control window
	"Run":                             "",
	"Halt":                            "",
	"Step":                            "",
	"Step Over":                       "",
	"Frame [+%d]":                     "",
	"Number of frames":                "",
	"One":                             "",
	"Two":                             "",
	"Three":                           "",
	"Instruction":                     "",
	"Performance":                     "",
	"running below requested FPS":     "",
	"running above requested FPS":     "",
	"running at requested FPS":        "",
	"below ideal frequency of %.0fHz": "",
	"above ideal frequency of %.0fHz": "",
	"ideal frequency %.0fHz":          "",
	"Capture input & run":             "",
	"Capture input & continue":        "",
	"RMB to release input":            "",
	"RMB to halt & release input":     "",

	// collisions window
	"Clear Collisions": "",

	// cpu window
	"Jammed":                   "",
	"Status Register":          "",
	"Last Cycle":               "",
	"[bank %d]":                "",
	"%s cycles":                "",
	"no execution yet":         "",
	"Coloured status switches": "",
	"%s Step Instruction":      "",

	// disassembly window
	"disassembling...":                         "",
	"Scroll to 6507 resume address":            "",
	"Non-Cartridge execution. No disassembly.": "",
	"Scroll to PC address":                     "",
	"bank":                                     "",
	"View":                                     "",
	"Viewing":                                  "",
	"bank %d":                                  "",
	"CPU Bugs":                                 "",
	"Page Faults":                              "",
	"Follow CPU":                               "",
	"Use Colour":                               "",
	"Show Sequential":                          "",
	"Group by Scanline":                        "",
	"Coprocessor is executing":                 "",
	"Executing non-cartridge addresses!":       "",
	"Nothing in disassembly yet":               "",
	"Bytecode":                                 "",
	"Address":                                  "",
	"Operator":                                 "",
	"Operand":                                  "",
	"breakpoint on %s":                         "",
	"coprocessor executing":                    "",
	"never been executed":                      "",
	"last took %s cycles":                      "",

	// ram window
	"in stack":                          "",
	"PC address in event of RTS: $%04x": "",

	// (byte grid)
	"previously $%02x, now $%02x": "",

	// peripherals window
	"Left":             "",
	"Right":            "",
	"None":             "",
	"24char":           "",
	"ASCII":            "",
	"no visualisation": "",
	"Stick":            "",
	"Paddles":          "",
	"Keypad":           "",
	"Gamepad":          "",
	"SaveKey":          "",
	"AtariVox":         "",

	// ports window
	"Latch":  "",
	"Ground": "",

	// tia (video)
	"Foreground":                     "",
	"Reflected":                      "",
	"Scoremode":                      "",
	"Priority":                       "",
	"Colour":                         "",
	"Vert. Delay":                    "",
	"New Gfx":                        "",
	"Old Gfx":                        "",
	"[currently moving]":             "",
	"drawing":                        "",
	"[prev. nusiz]":                  "",
	"latching":                       "",
	"2nd copy":                       "",
	"3rd copy":                       "",
	"Enabled":                        "",
	"Reset-to-Player":                "",
	"one copy":                       "",
	"two copies [close]":             "",
	"two copies [med]":               "",
	"three copies [close]":           "",
	"two copies [wide]":              "",
	"double size":                    "",
	"three copies [med]":             "",
	"quad size":                      "",
	"single width":                   "",
	"double width":                   "",
	"quad width":                     "",
	"double-quad width":              "",
	"Last reset at clock %03d":       "",
	"First copy draws at clock %03d": "",
	"(the scoremode flag affects the color of the playfield)":       "",
	"Changes take effect going forward and will likely not persist": "",

	// timer window
	"Ticks": "",

	// timeline window
	"Save Timeline to CSV":                "",
	"Set Comparison to Frame %d":          "",
	"Unlock Comparison Frame":             "",
	"Lock Comparison Frame (at frame %d)": "",
	"No rewind history":                   "",
	"Rewind between %d and %d":            "",
	"Comparing frame %d":                  "",
	"Frame %d":                            "",
	"%d Scanlines":                        "",
	"No VSYNC":                            "",
	"%.02f%% WSYNC":                       "",
	"%.02f%% Coproc":                      "",
	"Backward":                            "",
	"Forward":                             "",

	// oscilloscope window
	"Stereo":         "",
	"Mono":           "",
	"VCS Output":     "",
	"TV Output (%s)": "",

	// audio tracker window
	"Audio tracker history is empty": "",
	"Clear note history":             "",
	"Clock: %d":                      "",
	"Distortion":                     "",
	"Export to .tia":                 "",
	"Frame: %d":                      "",
	"Replay":                         "",
	"Rewind to frame %d":             "",
	"Scanline: %d":                   "",

	// 6507 pinout window
	"Cartridge is using a non-standard cartridge bus": "",
	"Bus":     "",
	"Data":    "",
	"Writing": "",
	"Reading": "",

	// savekey eeprom window
	"Page":                     "",
	"Scratchpad":               "",
	"No pages accessed yet":    "",
	"Show Accessed Pages Only": "",
	"Jump to Scratchpad":       "",
	"Save to disk":             "",

	// savekey/atarivox activity window
	"Stopped":         "",
	"Starting":        "",
	"Getting address": "",
	"Receiving":       "",
	"Ending":          "",

	// i2c trace
	"%s high": "",
	"%s low":  "",

	// preferences window
	"Monitor Sync":                       "",
	"Immediate updates":                  "",
	"Sync with vertical retrace":         "",
	"Adaptive VSYNC":                     "",
	"Swap Interval":                      "",
	"Active Pause Screen":                "",
	"Use Paddle On Mouse Capture":        "",
	"Enable Video Recording Hotkey":      "",
	"Notifications":                      "",
	"Controller Changes":                 "",
	"PlusROM Network Activity":           "",
	"Supercharger Tape Motion":           "",
	"Audio Mute Indicator":               "",
	"Visibility":                         "",
	"FPS Overlay":                        "",
	"Frame Queue Meter":                  "",
	"Audio Queue Meter":                  "",
	"Memory Usage":                       "",
	"Display":                            "",
	"Audio Muted (in debugger)":          "",
	"Open Terminal on Error":             "",
	"Show Tooltips":                      "",
	"Show Thumbnail in Timeline":         "",
	"Light Background for Debug Colours": "",
	"6507 Disassembly":                   "",
	"Use Symbols":                        "",
	"Listing in Colour":                  "",
	"Max Entries":                        "",
	"Randomisation":                      "",
	"Random State (on startup)":          "",
	"Random Pins":                        "",
	"Audio":                              "",
	"Muted":                              "",
	"Stereo Sound":                       "",
	"Discrete Channels":                  "",
	"Narrow":                             "",
	"Wide":                               "",
	"Very Wide":                          "",
	"Separation":                         "",
	"TIA Revision":                       "",
	"SpeakJet Emulation":                 "",
	"Volume Gain":                        "",
	"Use Festival Output":                "",
	"Festival Path":                      "",
	"Phonetic Subtitles":                 "",
	"GUI Font Size":                      "",
	"Terminal Font Size":                 "",
	"Code Font Size":                     "",
	"Line spacing in ARM Code window":    "",
	"Use Bevel":                          "",
	"Frequency":                          "",

	// preferences window - tia revisions
	"Late VDEL gfx":         "",
	"RESPx under HMOVE":     "",
	"Late RESPx":            "",
	"Early Scancounter":     "",
	"Late Playfield":        "",
	"Lost MOTCK":            "",
	"Players/Missiles/Ball": "",
	"HBLANK threshold":      "",

	// preferences window - television tab
	"Black & White":                  "",
	"Brightness":                     "",
	"Contrast":                       "",
	"Saturation":                     "",
	"Hue":                            "",
	"Naive SECAM Signal":             "",
	"Synchronisation":                "",
	"VSYNC Scanlines Required":       "",
	"%d scanlines":                   "",
	"Immediate synchronisation":      "",
	"Synchronised on start":          "",
	"Abort on bad VSYNC":             "",
	"Abort on changed VBLANK bounds": "",
	"NTSC Colour Signal":             "",
	"Phase Adjust":                   "",
	"PAL Colour Signal":              "",
	"Television settings not supported for %s": "",

	// preferences window - crt tab
	"Curve":                 "",
	"Blue Ambient Light":    "",
	"Shadow Mask":           "",
	"Interference/Ghosting": "",
	"Chromatic Aberration":  "",
	"Phosphor":              "",
	"Sharpness":             "",
	"Black Level":           "",
	"Rounded Corners":       "",
	"Shine":                 "",
	"Pixel Perfect":         "",

	"flat":                "",
	"a little curved":     "",
	"very curved":         "",
	"very fast":           "",
	"very high bloom":     "",
	"high bloom":          "",
	"low bloom":           "",
	"very low bloom":      "",
	"very high":           "",
	"high":                "",
	"low":                 "",
	"very low":            "",
	"very visible":        "",
	"visible":             "",
	"faint":               "",
	"very faint":          "",
	"very slow":           "",
	"slow":                "",
	"fast":                "",
	"very soft":           "",
	"soft":                "",
	"sharp":               "",
	"very sharp":          "",
	"very light":          "",
	"light":               "",
	"dark":                "",
	"extremely round":     "",
	"very round":          "",
	"quite rounded":       "",
	"hardly round at all": "",
	"extreme fade":        "",
	"high fade":           "",
	"tiny fade":           "",
	"no fade":             "",

	// preferences window - cartridge tab
	"Current ROM does not have an ARM coprocessor": "",
	"Immediate ARM Execution":                      "",
	"Driver":                                       "",
	"Clock Speed":                                  "",
	"Cycle Regulator":                              "",
	"Abort on Memory Fault":                        "",
	"Executable Memory Check":                      "",
	"Undefined Symbols Warning":                    "",
	"Set ARM Defaults":                             "",
	"PlusROM":                                      "",
	"Current ROM is not a PlusROM":                 "",
	"SARA":                                         "",
	"Current ROM does not have a SARA chip":        "",
	"Emulate Cycle Limitations":                    "",
	"Disabled":                                     "",
	"Partial":                                      "",
	"Full":                                         "",
	"Nick":                                         "",
	"Change your PlusROM nick with care":           "",

	// coprocessor disassembly
	"%s is an unsupported architecture":   "",
	"No disassembly available":            "",
	"No recent disassembly available":     "",
	"Coprocessor disassembly is disabled": "",
	"Disassembly Enabled":                 "",
	"Last Execution":                      "",
	"Executed in Immediate Mode":          "",
	"Recent execution unavailable":        "",
	"No sourcecode available":             "",
	"Total Cycles":                        "",
	"Cycles":                              "",

	// coproc globals window
	"No source files available":        "",
	"No global variable in the source": "",
	"Hotlist":                          "",
	"Type":                             "",
	"Value":                            "",
	"Hide unlocatable variables":       "",
	"Goto Definition":                  "",
	"Remove from Hotlist":              "",
	"Add to Hotlist":                   "",
	"Clear Hotlist":                    "",
	"Save Hotlist to CSV":              "",
	"Save Globals to CSV":              "",
	"Error on Resolve":                 "",
	"%d bytes":                         "",
	"is an array of %d elements":       "",
	"is a struct of %d members":        "",
	"Converted Value":                  "",
	"not locatable":                    "",

	// coproc memory faults window
	"No memory faults":                "",
	"Category":                        "",
	"Event":                           "",
	"Instruction Address":             "",
	"Function":                        "",
	"likely null pointer dereference": "",
	"No source for this instruction":  "",
	"Show Source in Tooltip":          "",
	"Clear":                           "",
	"Stack collision detected":        "",

	// coproc memory faults category strings
	"program memory":           "",
	"null dereference":         "",
	"stack collision":          "",
	"illegal address":          "",
	"misaligned addressing":    "",
	"unimplemented peripheral": "",
	"undefined symbol":         "",

	// coproc functions window
	"No functions defined": "",
	"File":                 "",

	// coproc locals window
	"No local variables currently visible": "",
	"Remove Strobe":                        "",
	"Set Strobe":                           "",
	"%s line %d":                           "",

	// coproc source window
	"Focus Yield Line":                     "",
	"Highlight Comments & String Literals": "",
	"Save Source to CSV":                   "",
	"No File Selected":                     "",
	"This function is inlined":             "",

	// coproc profiling window
	"Export Max Function Cycles to JSON": "",
	"Source Lines":                       "",
	"Focus":                              "",
	"Reset Now":                          "",
	"Statistics will be reset for the next TV frame": "",
	"Reset Statistics":              "",
	"Hide Unexecuted Items":         "",
	"Percentile Figures":            "",
	"Cumulative Figures":            "",
	"Cycles/Call":                   "",
	"frame":                         "",
	"Screen":                        "",
	"screen":                        "",
	"VBLANK":                        "",
	"Overscan":                      "",
	"overscan":                      "",
	"%s activity in most recent %s": "",
	"No %s activity in the most recent frame":                       "",
	"No %s activity during %s":                                      "",
	"No performance profile":                                        "",
	"No functions have been executed during VBLANK yet":             "",
	"No functions have been executed during the visible screen yet": "",
	"No functions have been executed during Overscan yet":           "",
	"No functions have been executed yet":                           "",
	"Line":                                                          "",
	"Avg":                                                           "",
	"Max":                                                           "",
	"Content":                                                       "",
	"No lines have been executed during VBLANK yet":                 "",
	"No lines have been executed during the visible screen yet":                   "",
	"No lines have been executed during overscan yet":                             "",
	"No lines have been executed yet":                                             "",
	"This entry represent all lines of code in %s":                                "",
	"%s contains no executable lines":                                             "",
	"This function has not been executed during VBLANK yet":                       "",
	"This function has not been executed during the visible screen yet":           "",
	"This function has not been executed during Overscan yet":                     "",
	"Ths function has not been executed yet":                                      "",
	"Function accounted for %.02f%% of ARM time in the VBLANK last frame":         "",
	"Function accounted for %.02f%% of ARM time in the Visible Screen last frame": "",
	"Function accounted for %.02f%% of ARM time in the Overscan last frame":       "",
	"Function accounted for %.02f%% of ARM time last frame":                       "",
	"Scale Statistics": "",
	"Executed in":      "",
	"Visible Screen":   "",

	// plusrom windows
	"ID":          "",
	"Hostname":    "",
	"Path":        "",
	"Send Buffer": "",

	// cartridge RAM window
	"mapped":    "",
	"unmapped":  "",
	"ready":     "",
	"%d cycle":  "",
	"%d cycles": "",

	// cartridge static memory window
	"Origin":            "",
	"Memtop":            "",
	"Dump to file":      "",
	"Current area '%s'": "",
	"All areas":         "",

	// cassette tape window
	"Counter": "",

	// supercharger registers window
	"last write $%02x to $%04x": "",
	"no writes yet":             "",
	"Delay":                     "",
	"RAM Write":                 "",
	"ROM Power":                 "",

	// DPC window
	"Random Number Generator": "",
	"Data Fetchers":           "",
	"Low":                     "",
	"High":                    "",

	// DPC+ registers window
	"Fast Fetch":          "",
	"Fractional Fetchers": "",
	"Increment":           "",
	"Count":               "",
	"Music Fetchers":      "",
	"Waveform":            "",
	"Freq":                "",

	// CDF registers window
	"Pointers":    "",
	"Increments":  "",
	"Sample Mode": "",

	// CDF streams window
	"Datastream":         "",
	"Pointer":            "",
	"from datastream %d": "",
	"Stream length":      "",
	"Track Screen Size":  "",
	"Clear Colours":      "",

	// PXE windows
	"Show Indicators":            "",
	"PXE memory not initialised": "",
	"Symbol":                     "",
	"Palette Index":              "",
	"No PXE symbols available":   "",
	"Colour symbols only":        "",

	// common translation in coprocessor windows (tooltips etc.)
	"Line: %d":       "",
	"Lines: %d - %d": "",

	// filter widget
	"no filter":      "",
	"Case Sensitive": "",
	"Prefix Only":    "",

	// fuzzy file
	"no matches": "",
	"%d entries": "",
	"one match":  "",
	"%d matches": "",

	// long messages
	"REWIND_CHANGE":            "Changing these values will cause the existing rewind history to be lost",
	"REWIND_HIGH_FREQ":         "Higher rewind frequencies may cause the rewind controls to feel sluggish",
	"ONE_BEVEL":                "There is currently only one bevel available. Future versions will allow a wider selection",
	"ATARIVOX_MUTE":            "Emulation audio is currently muted. There will be no AtariVox output even though the engine is currently enabled",
	"UNLOCATED_VARB":           "A unlocatable variable is a variable has been removed by the compiler's optimisation process",
	"NO_GLOBAL_HOTLIST":        "No global variables have been added to the hotlist",
	"COPROC_DISASM_CHANGED":    "State of execution has recently changed. Last execution details currently unavailable.",
	"CALLSTACK_INDETERMINATE":  "This function has been called as part of a call stack that could not be discerned accurately. The figures will be inaccurate.",
	"RELATIVE_PROFILING":       "When selected the values in the table are scaled so they are relative to the function rather than to the program as a whole.",
	"DRIVER_DESCRIPTION":       "Instructions that are executed outside of the ROM and in the driver",
	"MEMORY_FAULT_STACK":       "Results of memory access are unreliable after a stack collision",
	"IMMEDIATE_PROFILING_WARN": "Emulation in 'immediate ARM execution' mode. Profiling unavailable",
	"OPTIMISED_PROFILING_WARN": "Source compiled with optimisation. Some profiling results may be misleading",

	// modal windows
	"Undefined Symbols in ELF file":              "",
	"Continue with 'undefined function' handler": "",
	"MODAL_ELF_UNDEFINED_SYMBOLS":                "The ELF ROM contains an undefined symbol. Rather than aborting the loading process the symbol has been linked to the undefined symbol handler\n\nThe ROM will progress as expected until the symbol is accessed\n\nIf the symbol is accessed during execution a memory fault will be generated",

	"Unsupported DWARF Data":      "",
	"Continue without DWARF data": "",
	"MODAL_DWARF_WARNING_1":       "The DWARF data being loaded for your development purposes is not supported and will not be used\n\nIf you are using the GNU compiler to prepare the ROM, the debugging options should be:",
	"MODAL_DWARF_WARNING_2":       "For other compilers it's important that the emitted DWARF data complies with version 4 with no custom operators",

	"PlusROM First Installation":       "",
	"I'm happy with my nick":           "",
	"nick is not valid":                "",
	"MODAL_PLUSROM_FIRST_INSTALLATION": "This looks like your first time using a PlusROM cartridge\n\nBefore proceeding it is a good idea for you to set your 'nick'\n\nThis will be used to identify you when contacting the PlusROM server",
}
