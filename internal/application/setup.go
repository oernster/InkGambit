package application

import (
	"fmt"

	"remarkablepro-common/application/gamedesk"
	"remarkablepro-common/domain/gameclock"
	"remarkablepro-common/domain/played"

	"inkgambit/internal/domain/control"
	"inkgambit/internal/domain/gambit"
	"inkgambit/internal/domain/levels"
)

// sets answers a tap on the page of a new game, on that of the sets and boards and on a player's.
func (t *Desk) sets(a gamedesk.Act, at int) {
	s, up := &t.s.Setup, at == 1
	switch a {
	case SetSides:
		s.Sides = Sides(at)
	case SetClock:
		s.Clock = at
	case SetBase:
		s.Base = gameclock.Step(control.Minutes, s.Base, up)
	case SetExtra:
		s.Extra = gameclock.Step(control.Seconds, s.Extra, up)
	case SetLate:
		s.Late = up
	case SetKind:
		s.Rated = up
	case SetLies:
		s.Lies = Lies(at)
	case SetIts:
		s.Its = up
	case SetAsks:
		t.s.Asks = up
	case SetBoard:
		t.s.Board = Board(at)
	case SetBare:
		t.s.Bare = up
	case TryEngine:
		t.without = ""
	case OtherClass:
		if t.s.Class++; t.s.Class >= control.Classes {
			t.s.Class = control.Classical
		}
	case gamedesk.Start:
		t.starts()
	}
}

// starts begins a game with what is chosen.
func (t *Desk) starts() {
	s := t.s.Setup
	if t.unfit() != "" {
		return
	}
	g := Game{Start: played.Start[Set]{Set: Set{Lies: s.Lies}, Seats: gamedesk.Taken(s.Seats[:]), Clock: s.clock(), Rated: s.Rated && !s.against()}}
	if s.against() {
		if g.Set.Lies = Stays; s.Its {
			g.Set.Lies = Its
		}
	}
	if s.Sides == ChangeOver || s.Sides == ByLot && t.Seed()%2 == 1 {
		g.Seats[0], g.Seats[1] = g.Seats[1], g.Seats[0]
	}
	if t.Begins(g); s.Sides == ByLot && t.Says == "" {
		t.Says = "By lot " + t.Spoken(t.Sit.Game(), int(gambit.White)) + " has White."
	}
}

// unfit is why no game can start from what is chosen; empty where one can.
func (t *Desk) unfit() string {
	s := t.s.Setup
	if s.against() && t.without != "" {
		return "There is no computer to play against. Choose who plays instead."
	}
	return gamedesk.Unfit(s.Seats[:], s.Rated && !s.against())
}

// SetupView is the page of a new game.
type SetupView struct {
	Seats [2]gamedesk.SeatView
	// Computer reports that the computer has one of the seats.
	Computer      bool
	Sides, Clocks []gamedesk.Choice
	Base, Extra   gamedesk.Dial // without a value unless the time is one's own
	Late          []gamedesk.Choice
	ClockNote     string
	Kinds         []gamedesk.Choice
	KindNote      string
	Lies          []gamedesk.Choice // for SetLies, else for SetIts against the computer
	Asks          bool
	// Without is why no computer can be chosen and Stands why no game can start, empty for nothing.
	Without, Stands string
}

// clockName is a clock as its button has it.
func clockName(c gameclock.Setting) string {
	if !c.Timed() {
		return "None"
	}
	return fmt.Sprintf("%d + %d", int(c.Base.Minutes()), int(c.Extra.Seconds()))
}

// lined puts a second line to choices.
func lined(of []gamedesk.Choice, lines ...string) []gamedesk.Choice {
	for i := range of {
		of[i].Under = lines[i]
	}
	return of
}

// Setup is the page of a new game as it stands.
func (t *Desk) Setup() SetupView {
	s := t.s.Setup
	v := SetupView{Computer: s.against(), Asks: t.s.Asks, Without: t.without, Stands: t.unfit()}
	for i := range v.Seats {
		of := t.SeatView(i, t.Side(i), false)
		if last := len(of.Who) - 1; t.without != "" && !of.Who[last].On {
			of.Who, of.Acts = of.Who[:last], of.Acts[:last] // the computer (FR-105)
		}
		for l := range of.Levels {
			of.Levels[l].Name = gamedesk.Said(fmt.Sprint(l + 1))
		}
		v.Seats[i] = of
	}
	v.Sides = gamedesk.Choices(int(s.Sides), "As above", "Change over", "By lot")
	names := []string{}
	for _, c := range control.Offered {
		names = append(names, clockName(c))
	}
	v.Clocks = gamedesk.Choices(s.Clock, append(names, "Own")...)
	if s.Clock == Own {
		v.Base, v.Extra = gamedesk.Dialled(control.Minutes, s.Base), gamedesk.Dialled(control.Seconds, s.Extra)
		late := 0
		if s.Late {
			late = 1
		}
		if s.Extra > 0 {
			v.Late = lined(gamedesk.Choices(late, "Added", "Delay"), "to each move", "before the clock runs")
		}
	}
	if c := s.clock(); control.Slow(c) {
		v.ClockNote = control.Of(c).Name() + ". The screen takes about half a second to show a move, which counts at this speed."
	}
	t.kinds(&v)
	return v
}

// kinds fills in what a game counts for and how the board lies.
func (t *Desk) kinds(v *SetupView) {
	s := t.s.Setup
	if v.Computer {
		its := 0
		if s.Its {
			its = 1
		}
		v.Kinds = lined(gamedesk.Choices(0, "Casual"), "rated games are for two people")
		v.Lies = lined(gamedesk.Choices(its, "Your side", "Its side"), "nearest to you", "nearest to you")
		return
	}
	rated := 0
	if s.Rated {
		rated, v.KindNote = 1, "A rated game changes the ratings kept on this tablet. They are local, not official."
	}
	v.Kinds = lined(gamedesk.Choices(rated, "Casual", "Rated"), "taking back allowed", "no help, no pause")
	v.Lies = lined(gamedesk.Choices(int(s.Lies), "Stays", "Turns", "Face to face"), "both on one side", "to whoever moves", "tablet flat between")
}

// LookView is what a set is called and made of.
type LookView struct {
	Name, What string
	On         bool
}

var looks = [Looks]struct{ name, what string }{
	{"Staunton", "Turned pieces in pale and dark wood"},
	{"Plain", "Flat shapes on green and cream"},
	{"Colour", "Blue pieces for Black, yellow for White"},
}

// EquipmentView is the page of sets and boards.
type EquipmentView struct {
	Sets    []LookView
	Boards  []gamedesk.Choice
	Letters []gamedesk.Choice
}

// Equipment is the page of sets and boards.
func (t *Desk) Equipment() (v EquipmentView) {
	for i, l := range looks {
		v.Sets = append(v.Sets, LookView{l.name, l.what, Look(i) == t.Look()})
	}
	v.Boards = lined(gamedesk.Choices(int(t.s.Board), "Wood", "Green", "Cyan"), "walnut, maple", "and cream", "and white")
	bare := 0
	if t.s.Bare {
		bare = 1
	}
	v.Letters = gamedesk.Choices(bare, "Shown", "Left out")
	return v
}

// levelNames are how strong the computer can be, for the page that lists results against it.
func levelNames() (out []string) {
	for i, l := range levels.All {
		out = append(out, fmt.Sprintf("Level %d, %s", i+1, l.Name))
	}
	return out
}
