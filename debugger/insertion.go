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
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/jetsetilly/gopher2600/archivefs"
	"github.com/jetsetilly/gopher2600/cartridgeloader"
	coproc_dwarf "github.com/jetsetilly/gopher2600/coprocessor/developer/dwarf"
	"github.com/jetsetilly/gopher2600/debugger/govern"
	"github.com/jetsetilly/gopher2600/gui"
	"github.com/jetsetilly/gopher2600/hardware/memory/cartridge"
	"github.com/jetsetilly/gopher2600/logger"
	"github.com/jetsetilly/gopher2600/notifications"
	"github.com/jetsetilly/gopher2600/setup"
)

// care should be taken that the debugger is not mid-instruction
func (dbg *Debugger) reloadCartridge() error {
	if dbg.cartload == nil {
		return nil
	}

	err := dbg.insertCartridge(dbg.cartload.Filename, nil)
	if err != nil {
		return err
	}

	// reset macro to beginning
	if dbg.macro != nil {
		err := dbg.macro.Reset()
		if err != nil {
			logger.Logf(logger.Allow, "debugger", "cannot reload macro: %s", err.Error())
		}
	}

	return nil
}

// insertCartridge makes sure that the cartridge loaded into vcs memory and the available
// disassembly/symbols are in sync. this is the glue that hold the cartridge and disassembly
// packages together.
//
// NEVER call vcs.InsertCartridge() or setup.InsertCartridge() except through this function.
func (dbg *Debugger) insertCartridge(filename string, validationHook func(*cartridgeloader.Loader) error) (rerr error) {
	if strings.TrimSpace(filename) == "" && dbg.cartload != nil {
		filename = dbg.cartload.Filename
	}

	var cartload cartridgeloader.Loader
	var err error

	if strings.TrimSpace(filename) == "" {
		mostRecent, err := dbg.mostRecentRomHistory()
		if err != nil {
			logger.Log(logger.Allow, "debuger", err)
		}
		if mostRecent == "" {
			wd, err := os.Getwd()
			if err == nil {
				dbg.fileSelection.Set <- archivefs.Options{Path: wd}
			}
		} else {
			dbg.fileSelection.Set <- archivefs.Options{Path: mostRecent}
		}
	} else {
		dbg.fileSelection.Set <- archivefs.Options{Path: filename}
		cartload, err = cartridgeloader.NewLoaderFromFilename(filename,
			dbg.opts.Mapping, dbg.opts.Bank,
			dbg.Properties, dbg.vcs.TV,
		)
		if err != nil {
			return err
		}
	}

	// call hook before attaching cartridge
	if validationHook != nil {
		err = validationHook(&cartload)
		if err != nil {
			return err
		}
	}

	// attching a cartridge implies the initialise state
	dbg.setState(govern.Initialising, govern.Normal)

	// set state after initialisation according to the emulation mode
	defer func() {
		switch dbg.Mode() {
		case govern.ModeDebugger:
			if dbg.runUntilHalt {
				dbg.setState(govern.Running, govern.Normal)
			} else {
				dbg.setState(govern.Paused, govern.Normal)
			}
		case govern.ModePlay:
			dbg.setState(govern.Running, govern.Normal)
		}
	}()

	// is this a new cartridge we're loading. value is used for dbg.reset()
	isNewCartridge := dbg.cartload == nil || cartload.Filename != dbg.cartload.Filename

	// stop optional sub-systems that shouldn't survive a new cartridge insertion
	dbg.endPlayback()
	dbg.endRecording()
	dbg.endComparison()
	dbg.bots.Quit()

	// close any existing loader before continuing
	if dbg.cartload != nil {
		err := dbg.cartload.Close()
		if err != nil {
			logger.Log(logger.Allow, "debuger", err)
		}
	}
	dbg.cartload = &cartload

	consoleHook := func() {
		err := dbg.setPeripherals()
		if err != nil {
			logger.Log(logger.Allow, "debugger", err)
		}

		dbg.CoProcDisasm.AttachCartridge(dbg.vcs.Mem.Cart)
		err = dbg.CoProcDev.AttachCartridge(dbg.vcs.Mem.Cart, cartload.Filename, dbg.opts.DWARF)
		if err != nil {
			logger.Log(logger.Allow, "debugger", err)
			if errors.Is(err, coproc_dwarf.UnsupportedDWARF) {
				err = dbg.gui.SetFeature(gui.ReqNotification, notifications.NotifyUnsupportedDWARF)
				if err != nil {
					logger.Log(logger.Allow, "debugger", err)
				}
			}
		}

		// attach current debugger as the yield hook for cartridge
		dbg.vcs.Mem.Cart.SetYieldHook(dbg)
	}

	// reset of vcs is implied with attach cartridge
	err = setup.InsertCartridge(dbg.vcs, cartload, consoleHook)
	if err != nil && !errors.Is(err, cartridge.Ejected) {
		logger.Log(logger.Allow, "debugger", err)
		// an error has occurred so attach the ejected cartridge
		if err := setup.InsertCartridge(dbg.vcs, cartridgeloader.Loader{}, nil); err != nil {
			return err
		}
	}

	// check for cartridge ejection
	if dbg.vcs.Mem.Cart.IsEjected() {
		// continue with emulation unless the NoEject flag is set
		if dbg.opts.NoEject {
			return fmt.Errorf("cartridge ejected")
		}
	} else {
		// any failure after this point has nothing to do with the cartridge itself. this is a good
		// time therefore, to record the filename
		err = dbg.addToRomHistory(cartload.Filename)
		if err != nil {
			logger.Log(logger.Allow, "debugger", err)
		}
	}

	// clear existing reflection and counter data
	dbg.ref.Clear()
	dbg.counter.Clear()

	// make sure everything is reset
	dbg.reset(isNewCartridge)

	// perform disassembly in the background
	//
	// this must be done after dbg.reset() because the reset process may mutate fields in the
	// cartridge which are then accessed during the disassembly. whether that would cause a race
	// depends on the size of the cartridge. placing it after the the reset avoids the possibility
	// altogether
	dbg.Disasm.Disassemble(cartload, true)

	// run preview emulation
	err = dbg.preview.Run(cartload)
	if err != nil {
		if !errors.Is(err, cartridgeloader.NoFilename) {
			return err
		}
	}

	// reset cartridge loader after using it in the preview
	cartload.Seek(0, io.SeekStart)

	// copy resizer from preview to main emulation
	if dbg.vcs.TV.IsAutoSpec() {
		dbg.vcs.TV.SetSpec(dbg.preview.Results().SpecID)
	}
	dbg.vcs.TV.SetResizer(dbg.preview.Results().Resizer)

	// activate bot if possible
	feedback, err := dbg.bots.ActivateBot(dbg.vcs.Mem.Cart.Hash)
	if err != nil {
		logger.Log(logger.Allow, "debugger", err)
	}

	// always ReqBotFeedback. if feedback is nil then the bot features will be disbaled
	err = dbg.gui.SetFeature(gui.ReqBotFeedback, feedback)
	if err != nil {
		return err
	}

	return nil
}

// InsertCartridge into running emulation. If filename argument is empty the currently inserted
// cartridge will be reinserted.
//
// It should not be run directly from the emulation/debugger goroutine, use insertCartridge() for
// that
func (dbg *Debugger) InsertCartridge(filename string) {
	dbg.PushFunctionImmediate(func() {
		switch dbg.Mode() {
		case govern.ModeDebugger:
			dbg.unwindLoop(func() error {
				err := dbg.insertCartridge(filename, nil)
				return err
			})
		case govern.ModePlay:
			_ = dbg.insertCartridge(filename, nil)
		}
	})
}
