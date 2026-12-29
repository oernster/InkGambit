// Package application is what InkGambit does, apart from any screen: the games being played and kept, the players,
// the computer's part and what is remembered between runs. A page asks for a view and answers a tap with Do.
package application

import (
	"slices"
	"time"

	"remarkablepro-common/application/gamedesk"
	"remarkablepro-common/domain/gameclock"
	"remarkablepro-common/domain/played"

	"inkgambit/internal/domain/control"
)

// What the app is called and says of itself.
const (
	Name  = "InkGambit"
	Motto = "Chess. The board, the clock and time to think."
)

// Lies is how the board lies.
type Lies int

const (
	Stays  Lies = iota // White is near; against the computer the person is
	Turns              // whoever is to move is near
	Facing             // two people face to face, the far one's pieces upside down
	Its                // the computer is near
	lies               // the number of them
)

// Set is what a game of chess asks before it begins, kept with it. From is the position it began with as a FEN,
// empty for the usual one.
type Set struct {
	From string `json:",omitempty"`
	Lies Lies
}

// Game is a game as it is kept. Its first seat has White.
type Game = played.Game[Set]

// Sides is who has White in a new game.
type Sides int

const (
	AsAbove Sides = iota
	ChangeOver
	ByLot
	sidesOf // the number of them
)

// Own is the choice of a time of one's own, after those offered.
var Own = len(control.Offered)

// Setup is what is chosen on the page of a new game. A seat keeps its player while someone else sits there.
type Setup struct {
	Seats [2]played.Seat // White's and Black's
	Sides Sides
	// Clock is one of those offered, else Own: Base with Extra a move, which is a delay where Late.
	Clock       int
	Base, Extra time.Duration
	Late        bool
	Rated       bool
	// Lies is for two people, Its for the computer.
	Lies Lies
	Its  bool
}

// Look is what the pieces look like, by its number in what is remembered; Board the same of the squares.
type Look int

const (
	Staunton Look = iota
	Plain
	HighContrast
	Looks // the number of them
)

type Board int

const (
	Wood Board = iota
	Green
	Hatched
	Boards // the number of them
)

// State is what is remembered between runs beside the games and the players.
type State struct {
	gamedesk.State
	Setup Setup
	Board Board
	// Bare leaves the figures and letters round the board out.
	Bare bool
	// Asks shows a move first and plays it on a second tap.
	Asks bool
	// Class is the class of time a player's ratings show for.
	Class control.Class
	// Round is the game whose board was turned by hand.
	Round int
}

// The time of one's own first offered.
const (
	firstBase  = 20 * time.Minute
	firstExtra = 10 * time.Second
)

// firstSetup is what a new install offers.
func firstSetup() Setup {
	return Setup{Seats: [2]played.Seat{{Player: 1}, {Player: 2}}, Base: firstBase, Extra: firstExtra}
}

// sound puts right what was read from a file and this app could not have written. Nothing at all is a new install.
func (t *Desk) sound() {
	if s := t.s.Setup; !s.sound() || !t.SoundSeats(s.Seats[:], len(s.Seats)) {
		t.s.Setup = firstSetup()
	}
	if t.s.Board < 0 || t.s.Board >= Boards {
		t.s.Board = Wood
	}
	if t.s.Class <= control.Untimed || t.s.Class >= control.Classes {
		t.s.Class = control.Rapid
	}
	if t.s.Page == Written { // which is of a game that is open
		t.s.Page = gamedesk.Play
	}
}

func (s Setup) sound() bool {
	return s.Sides >= 0 && s.Sides < sidesOf && s.Clock >= 0 && s.Clock <= Own && s.Lies >= 0 && s.Lies < Its &&
		slices.Contains(control.Minutes, s.Base) && slices.Contains(control.Seconds, s.Extra)
}

// clock is the clock that is chosen.
func (s Setup) clock() gameclock.Setting {
	switch {
	case s.Clock < Own:
		return control.Offered[s.Clock]
	case s.Late:
		return control.Late(s.Base, s.Extra)
	}
	return control.Own(s.Base, s.Extra)
}

// against reports whether the computer has a seat.
func (s Setup) against() bool {
	return slices.ContainsFunc(s.Seats[:], func(s played.Seat) bool { return s.Who == played.Machine })
}
