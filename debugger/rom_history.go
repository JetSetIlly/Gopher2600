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
	"os"
	"slices"
	"strings"

	"github.com/jetsetilly/gopher2600/resources"
)

const (
	romHistoryFile         = "romHistory"
	romHistoryFileMaxLines = 10
)

// add file to top of the ROM history file, indicating that it is the most recent ROM to be opened.
// if the file is already within the history file, the entry will be moved to the top. the number of
// entries in the history file will be cropped to the romHistoryFileMaxLines entry
func (dbg *Debugger) addToRomHistory(filename string) error {
	if filename == "" {
		return nil
	}

	pth, err := resources.JoinPath(romHistoryFile)
	if err != nil {
		return fmt.Errorf("rom history: %w", err)
	}

	// read current rom history file
	d, err := os.ReadFile(pth)
	if err != nil {
		if !os.IsNotExist(err) {
			return fmt.Errorf("rom history: %w", err)
		}
	}
	lns := strings.Split(string(d), "\n")

	// make sure new entry appears only once at the top of the file
	if i := slices.Index(lns, filename); i > -1 {
		lns = slices.Delete(lns, i, i+1)
	}
	lns = slices.Insert(lns, 0, filename)

	// crop number of entries in history
	lns = lns[:min(romHistoryFileMaxLines, len(lns))]

	// write new set of lines to rom history file
	e := strings.Join(lns, "\n")
	err = os.WriteFile(pth, []byte(e), 0644)
	if err != nil {
		return fmt.Errorf("rom history: %w", err)
	}

	return nil
}

// returns the filename of the most recently opened ROM. more often than not, this is the first
// entry/line in the history file. however, if that file no longer exists the next most recent
// is returned
func (dbg *Debugger) mostRecentRomHistory() (string, error) {
	pth, err := resources.JoinPath(romHistoryFile)
	if err != nil {
		return "", fmt.Errorf("rom history: %w", err)
	}

	d, err := os.ReadFile(pth)
	if err != nil {
		if !os.IsNotExist(err) {
			return "", fmt.Errorf("rom history: %w", err)
		}
	}
	lns := strings.Split(string(d), "\n")

	for i := range len(lns) {
		_, err := os.Stat(lns[i])
		if err == nil {
			return lns[i], nil
		}
	}

	return "", nil
}
