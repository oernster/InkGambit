package look

import "remarkablepro-common/ui/screens"

// player is the program that moves for the computer.
const player = "Stockfish 19"

// Credits are what About says of where things are from. A build without an engine says so there (FR-105).
func Credits(engine bool) []screens.Credit {
	terms := "GPL-3.0"
	if !engine {
		terms = "Not in this copy"
	}
	return []screens.Credit{
		{Project: "Computer player: " + player, Terms: terms},
		{Project: "Pictures of the pieces and the boards", Terms: "Drawn for InkGambit"},
		{Project: "Not connected with FIDE or Stockfish", Terms: "Rules in the app's own words"},
	}
}

// both is what stands before the licence where the engine is built in: whose program it is and where its source is.
const both = `InkGambit and ` + player + `

Both are free software under the GNU General Public License, version 3. Its text follows on these pages.

InkGambit is © Oliver Ernster.

` + player + ` is a program of its own that InkGambit carries inside it and starts. It is © 2004 to 2026 the Stockfish developers. It is their own build for this kind of processor, unchanged.

Its source is the file sf_19.tar.gz, which is attached to every release of InkGambit: github.com/oernster/InkGambit/releases. The makers keep the same source at github.com/official-stockfish/Stockfish under the tag sf_19.

The network it judges positions with, nn-1a298aa575a0.nnue, is inside the program. Its makers trained it on data of the Leela Chess Zero project, which is under the Open Database License.

`

// Licence is the text of the licence page: own, the app's licence, after a word on the engine where there is one.
func Licence(own string, engine bool) string {
	if !engine {
		return own
	}
	return both + own
}
