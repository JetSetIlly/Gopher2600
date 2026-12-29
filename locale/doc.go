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

// Package locale is used to coordinate the loading of catalogue files into a
// simple localisation system.
//
// The system is started with the Initialise() function. Provide a path to the
// catalogue files, along with a default Catalogue initialised by hand.
//
// The language to use during translation is specified with the Set() function.
// Available languages are returned by the All() iterator.
//
// # Catalogue format
//
// Language catalogues are JSON files with the following properties:
//
//	{
//		"language": "...",
//		"translation": {
//			...
//		}
//		"long": {
//			...
//		}
//	}
//
// A catalogue can be formed of several JSON files if necessary. The files are
// linked by the "language" property.
package locale
