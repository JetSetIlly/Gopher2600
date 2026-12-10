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

package debugger

import (
	"fmt"
	"strings"

	"github.com/jetsetilly/gopher2600/hardware/television/specification"
)

// debugger keywords
const (
	cmdReload = "RELOAD"
	cmdReset  = "RESET"
	cmdQuit   = "QUIT"

	cmdRun        = "RUN"
	cmdStep       = "STEP"
	cmdHalt       = "HALT"
	cmdQuantum    = "QUANTUM"
	cmdScript     = "SCRIPT"
	cmdRewind     = "REWIND"
	cmdComparison = "COMPARISON"
	cmdGoto       = "GOTO"

	cmdInsert    = "INSERT"
	cmdCartridge = "CARTRIDGE"
	cmdPatch     = "PATCH"
	cmdDisasm    = "DISASM"
	cmdGrep      = "GREP"
	cmdSymbol    = "SYMBOL"
	cmdOnHalt    = "ONHALT"
	cmdOnStep    = "ONSTEP"
	cmdOnTrace   = "ONTRACE"
	cmdLast      = "LAST"
	cmdMemMap    = "MEMMAP"
	cmdCPU       = "CPU"
	cmdBus       = "BUS"
	cmdPeek      = "PEEK"
	cmdPoke      = "POKE"
	cmdSwap      = "SWAP"
	cmdRAM       = "RAM"
	cmdTIA       = "TIA"
	cmdRIOT      = "RIOT"
	cmdAudio     = "AUDIO"
	cmdTV        = "TV"
	cmdPlayer    = "PLAYER"
	cmdMissile   = "MISSILE"
	cmdBall      = "BALL"
	cmdPlayfield = "PLAYFIELD"

	cmdPlusROM = "PLUSROM"
	cmdCoProc  = "COPROC"
	cmdDWARF   = "DWARF"

	cmdScreenshot = "SCREENSHOT"

	// user input
	cmdPeripheral = "PERIPHERAL"
	cmdPanel      = "PANEL"
	cmdStick      = "STICK"
	cmdKeypad     = "KEYPAD"
	cmdKeyportari = "KEYPORTARI"

	// halt conditions
	cmdBreak = "BREAK"
	cmdTrap  = "TRAP"
	cmdWatch = "WATCH"
	cmdTrace = "TRACE"
	cmdList  = "LIST"
	cmdDrop  = "DROP"
	cmdClear = "CLEAR"

	// meta
	cmdLog      = "LOG"
	cmdMemUsage = "MEMUSAGE"
	cmdVersion  = "VERSION"
)

const cmdScreenshot = "SCREENSHOT"

var commandTemplate = []string{
	cmdReload,
	cmdReset,
	cmdQuit,

	cmdRun,
	cmdStep + " (BACK|OVER) (INSTRUCTION|CLOCK|SCANLINE|FRAME)",
	cmdHalt,
	cmdQuantum + " (INSTRUCTION|CYCLE|CLOCK)",
	cmdScript + " [RECORD %<new file>F|END|%<file>F]",
	cmdRewind + " [%<frame>N|(+|-)%<relative_frame>N|LAST|SUMMARY|PEEPHOLE]",
	cmdComparison + " [%<frame>N|LOCK|UNLOCK]",
	cmdGoto + " [%<clock>N] (%<scanline>N) (%<frame>N)",

	cmdInsert + " %<cartridge>F",
	cmdCartridge + " (PATH|NAME|MAPPER|CONTAINER|MAPPED|HASH|STATIC|REGISTERS|RAM|DUMP|SETBANK %<bank>S|{%<mapper specific>X})",
	cmdPatch + " %<patch file>S",
	cmdDisasm + " (BYTECODE|REDUX|SEQUENTIAL)",
	cmdGrep + " (OPERATOR|OPERAND|COPROC) %<search>S",
	cmdSymbol + " [LIST (LABELS|READ|WRITE)|%<symbol>X]",
	cmdOnHalt + " (OFF|ON|%<command>S {%<commands>S})",
	cmdOnStep + " (OFF|ON|%<command>S {%<commands>S})",
	cmdOnTrace + " (OFF|ON|%<command>S {%<commands>S})",
	cmdLast + " (DEFN|BYTECODE)",
	cmdMemMap + " (%<address>S)",
	cmdCPU + " (STATUS ([SET|UNSET|TOGGLE] [S|O|B|D|I|Z|C])|(SET [PC|A|X|Y|SP] [%<register value>S]))",
	cmdBus + " (DETAIL)",
	cmdPeek + " [%<address>S] {%<addresses>S}",
	cmdPoke + " %<address>S [%<value>N] {%<values>N}",
	cmdSwap + " %<address>S %<address>S",
	cmdRAM + " (STACK)",
	cmdTIA + " (HMOVE)",
	cmdRIOT + " (PORTS|TIMER)",
	cmdAudio,
	cmdTV + fmt.Sprintf(" (FRAME|VSYNC|SPEC (%s))", strings.Join(specification.ReqSpecList, "|")),
	cmdScreenshot + " %<file>F",
	cmdPlayer + " (0|1)",
	cmdMissile + " (0|1)",
	cmdBall,
	cmdPlayfield,

	cmdPlusROM + " (NICK [%<name>S]|ID [%<id>S]|HOST [%<host>S]|PATH [%<path>S])",
	cmdCoProc + " (ID|LIST [FAULTS|SOURCEFILES|FUNCTIONS]|TOP (%<top>N)|MEM [SUMMARY|DUMP {%<area>S}|LOAD %<area>S %<filename>S|SEARCH {%<value>N} {%<bitwidth>N}]|REGS %<group>S|SET %<register>N %<value>N|STEP)",
	cmdDWARF + " [FUNCTIONS|GLOBALS (DERIVATION|DUMP)|LOCALS (DERIVATION|RANGES)|FRAMEBASE (DERIVATION)|LINE %<file:line>S|CALLSTACK|CALLERS %<function>S]",

	cmdScreenshot + "(%<filename>S)",

	// user input
	cmdPeripheral + " ([LEFT|RIGHT] (AUTO|NONE|STICK|PADDLE|PADDLES|KEYPAD|GAMEPAD|SAVEKEY|ATARIVOX)|SWAP)",
	cmdPanel + " (SET [P0PRO|P1PRO|P0AM|P1AM|COL|BW]|TOGGLE [P0|P1|COL]|[HOLD|RELEASE] [SELECT|RESET])",
	cmdStick + " [LEFT|RIGHT] [LEFT|RIGHT|UP|DOWN|FIRE|NOLEFT|NORIGHT|NOUP|NODOWN|NOFIRE|SECOND|NOSECOND]",
	cmdKeypad + " [LEFT|RIGHT] [NONE|0|1|2|3|4|5|6|7|8|9|*|#]",
	cmdKeyportari + " (NONE|24CHAR|ASCII)",

	// halt conditions
	cmdBreak + " (TOGGLE|DROP) [%<address>S|%<target>S %<value>N] {& %<address>S|%<target>S %<value>S}",
	cmdTrap + " [%<address>S] {%<address>S}",
	cmdWatch + " (READ|WRITE (CHANGED)) (STRICT) (PHANTOM|GHOST) [%<address>S] (%<value>S)",
	cmdTrace + " (STRICT) (%<address>S)",
	cmdList + " [BREAKS|TRAPS|WATCHES|TRACES|ALL]",
	cmdDrop + " [BREAK|TRAP|WATCH|TRACE] %<number in list>N",
	cmdClear + " [BREAKS|TRAPS|WATCHES|TRACES|ALL]",

	// emulation
	cmdLog + " (LAST|RECENT|CLEAR)",
	cmdMemUsage + " (PROFILE)",
	cmdVersion + " (REVISION)",
}

// list of commands that should not be executed when recording/playing batch scripts.
var batchUnsafeTemplate = []string{
	cmdScript + " [RECORD %S]",
}
