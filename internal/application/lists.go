package application

import (
	"fmt"

	"remarkablepro-common/application/gamedesk"

	"inkgambit/internal/domain/control"
	"inkgambit/internal/domain/gambit"
	"inkgambit/internal/domain/sheet"
)

// Small is the board a game of the list has come to.
func Small(g Game) Shown {
	of, _ := written(g) // it was checked as it was read
	return drawn(of)
}

// About is a line on a game: what it counts for, its clock and how far it is.
func (t *Desk) About(g Game) string {
	clock := "no clock"
	if g.Clock.Timed() {
		clock = clockName(g.Clock)
	}
	of, _ := written(g)
	far := moved(of)
	if !g.Over() {
		far = fmt.Sprintf("move %d", of.Position().Number())
	}
	return fmt.Sprintf("%s, %s, %s", gamedesk.Counts(g), clock, far)
}

// Front is the front page.
func (t *Desk) Front() gamedesk.FrontView[Set] {
	return t.Desk.Front(func(g Game) []string {
		of, _ := written(g)
		clock := "no clock"
		if g.Clock.Timed() {
			clock = clockName(g.Clock)
		}
		return []string{fmt.Sprintf("Move %d", of.Position().Number()), of.Turn().Name() + " to move", gamedesk.Counts(g) + ", " + clock}
	})
}

// kin are the games whose ratings go together: those of one class of time.
func kin(c control.Class) func(Game) bool {
	return func(g Game) bool { return control.Of(g.Clock) == c }
}

// counts puts right what the list of players says of one: a game without a result counts nowhere (FR-128).
func (t *Desk) counts(s *gamedesk.Someone) {
	s.All = t.Book.Tally(s.ID, func(g Game, _ int) bool { return result(g) })
	if s.Played = "no games yet"; s.All.Games > 0 {
		y := s.All
		s.Played = fmt.Sprintf("%s: %d won, %d drawn, %d lost", gamedesk.Many(y.Games, "game"), y.Won, y.Drawn, y.Lost)
	}
}

// Player is the page of the player looked at.
func (t *Desk) Player() gamedesk.PlayerView {
	p, class := t.Looked(), t.s.Class
	count := func(name string, wanted func(g Game, seat int) bool) gamedesk.Figure {
		return gamedesk.Counted(name, t.Book.Tally(p.ID, func(g Game, seat int) bool { return result(g) && wanted(g, seat) }))
	}
	person := func(g Game) bool { return gamedesk.Machine(g) == gamedesk.None }
	as := func(side gambit.Side) gamedesk.Figure {
		return count("As "+side.Name(), func(g Game, seat int) bool { return person(g) && seat == int(side) })
	}
	people := gamedesk.Figures{Title: "Against people", Heads: gamedesk.Ended, Rows: []gamedesk.Figure{
		as(gambit.White), as(gambit.Black), count("Together", func(g Game, _ int) bool { return person(g) }),
	}}
	computer := gamedesk.Figures{Title: "Against the computer", Heads: gamedesk.Ended}
	for l, name := range levelNames() {
		computer.Rows = append(computer.Rows, count(name, func(g Game, seat int) bool { return !person(g) && g.Seats[1-seat].Level == l }))
	}
	v := t.PlayerView(kin(class))
	v.Tables, v.Title = []gamedesk.Figures{people, computer}, "Local "+gamedesk.Lower(class.Name())+" rating"
	v.Says = fmt.Sprintf("Worked out on this tablet from its own rated games, %d so far. Each kind of clock has its own rating.", v.Rated)
	v.Buttons = append(v.Buttons, gamedesk.Button{Label: "Rating: " + class.Name(), Act: OtherClass})
	return v
}

// PairsView is the page of the moves of a game (FR-055).
type PairsView struct {
	Info string
	Rows []sheet.Row
	// Last reports that the last of the rows is the last of the game.
	Last  bool
	Tools []gamedesk.Act
	gamedesk.Listing
}

// Pairs is that page with so many moves on it.
func (t *Desk) Pairs(each int) PairsView {
	g, rows := t.Sit.Game(), t.of.Rows()
	pages := max(1, (len(rows)+each-1)/each)
	at := min(t.S.List, pages-1)
	v := PairsView{Listing: gamedesk.Listing{Page: at, Pages: pages, From: at * each, To: min(len(rows), (at+1)*each), Of: len(rows)}}
	v.Rows, v.Last = rows[v.From:v.To], at == pages-1 && len(rows) > 0
	far := fmt.Sprintf("move %d", t.of.Position().Number())
	if g.Over() {
		far = moved(t.of)
	}
	v.Info = fmt.Sprintf("%s against %s, %s", t.Spoken(g, 0), t.Spoken(g, 1), far)
	v.Tools = []gamedesk.Act{gamedesk.GoHome, ToGame}
	if g.Over() || !g.Rated {
		v.Tools = append(v.Tools, gamedesk.Notes)
	}
	return v
}

// Board is the look of the squares and whether the figures and letters stand round them.
func (t *Desk) Board() (b Board, letters bool) { return t.s.Board, !t.s.Bare }
