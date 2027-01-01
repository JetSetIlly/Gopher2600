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

package locale

import (
	"encoding/json"
	"fmt"
	"io"
	"iter"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// Catalogue represents a single set of translations for a language.
type Catalogue struct {
	Language    string            `json:"language"`
	Translation map[string]string `json:"translation"`
	isDefault   bool
}

// Locales is the collection of languages where a translation exists.
type Locales struct {
	available map[string]Catalogue
	sorted    []string
	active    string
}

// Language returns the currently selected language
func (loc *Locales) Language() string {
	return loc.available[loc.active].Language
}

// Count returns the number of available languages
func (loc *Locales) Count() int {
	return len(loc.sorted)
}

// All returns an iterator that returns the name of each available language
func (loc *Locales) All() iter.Seq[string] {
	return func(yield func(string) bool) {
		for _, l := range loc.sorted {
			if !yield(loc.available[l].Language) {
				return
			}
		}
	}
}

// Initialise the localisation system with the path to the catalogue files and a default catalogue.
// An optional io.Writer instance for writing log messages during initialisation is provided.
func Initialise(pth string, def Catalogue, logger io.Writer) *Locales {
	loc := &Locales{
		available: make(map[string]Catalogue),
	}

	def.isDefault = true
	loc.available[def.Language] = def
	loc.sorted = append(loc.sorted, def.Language)
	loc.active = def.Language

	dirs, err := os.ReadDir(pth)
	if err != nil {
		if logger != nil {
			logger.Write([]byte(fmt.Errorf("locale: %w", err).Error()))
		}
		return loc
	}

	load := func(pth string) (Catalogue, error) {
		var ctlg Catalogue

		d, err := os.ReadFile(pth)
		if err != nil {
			return ctlg, err
		}

		err = json.Unmarshal(d, &ctlg)
		if err != nil {
			return ctlg, err
		}

		return ctlg, nil
	}

	for _, d := range dirs {
		l, err := load(filepath.Join(pth, d.Name()))
		if err != nil {
			if logger != nil {
				logger.Write([]byte(fmt.Errorf("locale: %s: %w", d.Name(), err).Error()))
			}
		} else {
			// remove comments from translations
			for k := range l.Translation {
				if strings.HasPrefix(strings.TrimSpace(k), "//") {
					delete(l.Translation, k)
				}
			}

			// merge existing translations if necessary
			existing, ok := loc.available[l.Language]
			if ok {
				for k, v := range l.Translation {
					if _, ok := existing.Translation[k]; !ok {
						existing.Translation[k] = v
					} else {
						if logger != nil {
							fmt.Fprintf(logger, "locale: %s: duplicate key: %s", l.Language, k)
						}
					}
				}

				// update available map. no need to add to sorted because it's already there
				loc.available[l.Language] = existing

			} else {
				// new language loaded. make sure maps are allocated
				if l.Translation == nil {
					l.Translation = make(map[string]string)
				}

				// add to available map and sorted array. the sorting will take place before the
				// function returns
				loc.available[l.Language] = l
				loc.sorted = append(loc.sorted, l.Language)
			}
		}
	}

	slices.Sort(loc.sorted)

	// sanity check that nothing has gone wrong during loading
	if len(loc.sorted) != len(loc.available) {
		panic("serious error during loading of locales")
	}

	// check languages against default language, which acts as a reference
	for _, l := range loc.available {
		if len(l.Translation) == len(def.Translation) {
			continue // for loop
		}
		for k := range def.Translation {
			if _, ok := l.Translation[k]; !ok {
				fmt.Fprintf(logger, "locale: %s: missing key: %s", l.Language, k)
			}
		}
		for k := range l.Translation {
			if _, ok := def.Translation[k]; !ok {
				fmt.Fprintf(logger, "locale: %s: unused key: %s", l.Language, k)
			}
		}
	}

	return loc
}

// Set the localisation to the specified language.
func (loc *Locales) Set(language string) error {
	if _, ok := loc.available[language]; !ok {
		return fmt.Errorf("locale: language '%s' is not available", language)
	}
	loc.active = language
	return nil
}

func (loc *Locales) untranslated(s string) string {
	const (
		left  = '\u00ab'
		right = '\u00bb'
	)
	return fmt.Sprintf("%c%s%c", left, s, right)
}

// Lit translates the specified string using the currently selected language. Anything that can't be
// translated will be returned verbatim and wrapped in guillemets.
func (loc *Locales) Lit(s string) string {
	tr := loc.available[loc.active]
	if t, ok := tr.Translation[s]; ok {
		if t == "" {
			return s
		}
		return t
	}

	if tr.isDefault {
		return s
	}

	return loc.untranslated(s)
}
