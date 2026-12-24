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

package archivefs

import (
	"sync"
	"sync/atomic"
)

// SetSelectedFilename is called after a successful Set()
type FilenameSetter interface {
	SetSelectedFilename(string)
}

// Results are copies of archivefs path information that are safe to access asynchronously
type Results struct {
	Entries  []Entry
	Selected string
	IsDir    bool
	Dir      string
	Base     string

	// Complete field is set to true when all entries have been returned
	Complete bool
}

// Options are sent to the AsyncPath Set channel
type Options struct {
	Path  string
	Force bool
}

// AsyncPath provides asynchronous access to an archivefs
type AsyncPath struct {
	Set     chan Options
	Close   chan bool
	Destroy chan bool

	prep  chan Results
	entry chan Entry
	err   chan error

	// Results of most recent change of path settings
	results Results
	crit    sync.Mutex
	dirty   atomic.Bool
}

// NewAsyncPath is the preferred method of initialisation for the AsyncPath type
func NewAsyncPath() *AsyncPath {
	pth := AsyncPath{
		Set:     make(chan Options, 1),
		Close:   make(chan bool, 1),
		Destroy: make(chan bool, 1),

		// prep must be an unbuffered channel to make sure that content from
		// the Entry channel comes after a new response from the results channel
		prep:  make(chan Results),
		entry: make(chan Entry, 100),
		err:   make(chan error),
	}

	go func() {
		var afs Path
		var done bool

		// keep track of the most recent directory that has been read
		var currentDir string

		// cancel channel to communicate with any ongoing calls to Path.list()
		cancel := make(chan bool, 1)

		// lock actual setting process to prevent early draining of cancel channel
		var isSetting sync.Mutex

		for !done {
			select {
			case <-pth.Destroy:
				done = true

			case <-pth.Close:
				afs.Close()

			case options := <-pth.Set:
				// send cancel to existing list goroutine
				select {
				case cancel <- true:
				default:
				}

				go func() {
					isSetting.Lock()
					defer isSetting.Unlock()

					// drain cancel channel in case we sent a useless cancel
					// signal above
					select {
					case <-cancel:
					default:
					}

					// drain entry and err channels before starting a new list
					var listDrainDone bool
					for !listDrainDone {
						select {
						case <-pth.entry:
						case <-pth.err:
						default:
							listDrainDone = true
						}
					}

					err := afs.Set(options.Path, true)
					if err != nil {
						pth.err <- err
						return
					}

					result := Results{
						Entries:  nil,
						Complete: false,
						Selected: afs.String(),
						IsDir:    afs.IsDir(),
						Dir:      afs.Dir(),
						Base:     afs.Base(),
					}

					// directory hasn't changed so there's no need to
					// call the list() function
					if !options.Force && currentDir == result.Dir {
						result.Complete = true
						pth.prep <- result
						return
					}
					currentDir = result.Dir

					// this is a new directory being scanned. indicate that by
					// setting the Entries field to an empty list rather than nil
					result.Entries = []Entry{}
					pth.prep <- result

					// all communication happens over channels so launching another
					// goroutine is fine. in fact, we have to do this in order for
					// the Set channel to be serviced. if we don't service
					afs.list(pth.entry, pth.err, cancel)
				}()
			}
		}
	}()

	return &pth
}

// Results returns a copy of the most recent results. Returns false and an empty struct if the
// results haven't changed since the last call. The force argument causes the results to be returned
// regardless of whether they have changed.
func (pth *AsyncPath) Results(force bool) (Results, bool) {
	if !force && !pth.dirty.Load() {
		return Results{}, false
	}

	pth.crit.Lock()
	defer pth.crit.Unlock()
	pth.dirty.Store(false)

	cpy := pth.results
	cpy.Entries = make([]Entry, len(pth.results.Entries))
	copy(cpy.Entries, pth.results.Entries)

	return cpy, true
}

// Process results from previous push to Set channel
func (pth *AsyncPath) Process(setter FilenameSetter) error {
	done := false
	for !done {
		select {
		case err := <-pth.err:
			func() {
				pth.crit.Lock()
				defer pth.crit.Unlock()
				pth.dirty.Store(true)

				// drain pth.entry channel
				var done bool
				for !done {
					select {
					case ent := <-pth.entry:
						pth.results.Entries = append(pth.results.Entries, ent)
						select {
						case ent := <-pth.entry:
							pth.results.Entries = append(pth.results.Entries, ent)
						default:
							done = true
						}
					default:
						done = true
					}
				}
				Sort(pth.results.Entries)
				pth.results.Complete = true
			}()
			return err

		case ent := <-pth.entry:
			func() {
				pth.crit.Lock()
				defer pth.crit.Unlock()
				pth.dirty.Store(true)

				pth.results.Entries = append(pth.results.Entries, ent)
				select {
				case ent := <-pth.entry:
					pth.results.Entries = append(pth.results.Entries, ent)
				default:
					done = true
				}
				Sort(pth.results.Entries)
			}()

		case results := <-pth.prep:
			func() {
				pth.crit.Lock()
				defer pth.crit.Unlock()
				pth.dirty.Store(true)

				entries := pth.results.Entries
				pth.results = results
				if pth.results.Entries == nil {
					pth.results.Entries = entries
				}

				if setter != nil {
					if pth.results.IsDir {
						setter.SetSelectedFilename("")
					} else {
						setter.SetSelectedFilename(pth.results.Selected)
					}
				}
			}()
		default:
			done = true
		}
	}

	return nil
}
