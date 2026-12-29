package application

import (
	"fmt"
	"time"

	"remarkablepro-common/application/gamedesk"
	"remarkablepro-common/application/sitting"
	"remarkablepro-common/domain/played"

	"inkgambit/internal/domain/control"
	"inkgambit/internal/domain/gambit"
	"inkgambit/internal/domain/levels"
	"inkgambit/internal/domain/sheet"
	"inkgambit/internal/domain/winnable"
)

// Keeper is where the state is kept.
type Keeper interface {
	Read() (State, error)
	Write(State) error
}

// Written is the page of the moves of a game.
const Written = gamedesk.OwnPage

// What a tap asks for besides what it asks for in every game's app.
const (
	Square  gamedesk.Act = gamedesk.Own + iota // of the board
	Becomes                                    // what the pawn turns into, one of gambit.Promotions
	LeavePawn
	PlaySeen // the move that is shown before it is played
	NotSeen
	ToDraw // what can be claimed or offered
	Claim
	Offer
	Accept
	Refuse
	NobodyWins
	Settle
	Fewer // half-moves to take back
	WouldPlay
	AsTwo
	TurnBoard
	ToMoves
	ToGame
	Abandon

	SetSides
	SetClock
	SetBase  // 1 up, 0 down
	SetExtra // the same
	SetLate
	SetKind
	SetLies
	SetIts
	SetAsks
	SetBoard
	SetBare
	TryEngine
	OtherClass
)

// Questions of this app.
const (
	askDraw  gamedesk.Ask = gamedesk.OwnAsk + iota
	askLook               // a longer look at whether anybody can still win
	askFound              // what it found
	askLeave
)

// Settles is how long the panel takes to show another picture: a tap before that was meant for the old one (FR-046).
const Settles = 600 * time.Millisecond

// Desk is the app as it runs. Only the run loop uses it.
type Desk struct {
	*gamedesk.Desk[Set]
	state Keeper
	s     State

	of     sheet.Game // the game that is open
	claims []sheet.Claim
	// chosen is the piece whose moves are shown; seen a move shown before it is played, pawn one that waits for
	// its new piece.
	chosen     gambit.Square
	seen, pawn *gambit.Move
	offers     bool // the next move carries an offer of a draw
	goes       int  // half-moves a question takes back
	found      string
	// can is what is known of whether each side can still mate, checked that it was looked for.
	can     [2]winnable.Answer
	checked bool
	// value is what the computer's last search in the game Valued gave its side.
	value, valued int
	// branch is the game with the moves tried in it; would says that the computer is asked for one.
	branch sheet.Game
	would  bool
	// without is why there is no computer to play against, empty while nothing speaks against it.
	without string

	was   picture
	since time.Time
}

// picture is what the board shows, apart from what is marked on it.
type picture struct {
	game, half, step int
	page             gamedesk.Page
	ask              gamedesk.Ask
	seen, flip       bool
}

// Open is the app as it was left; without is why this build holds no computer to play against, if so.
func Open(d gamedesk.Deps[Set], state Keeper, without string) *Desk {
	t := &Desk{state: state, without: without, chosen: gambit.Nowhere}
	s, err := state.Read()
	t.s = s
	t.Desk = gamedesk.Open(t.made(), d, t, &t.s.State)
	t.sound()
	t.Settle(err)
	return t
}

// Watch of a running clock: every 10 s, every second in its last minute (FR-074).
var watch = sitting.Watch{Pace: 10 * time.Second, Hurry: time.Second, Little: time.Minute}

// made is how the app is made up of what is shared.
func (t *Desk) made() gamedesk.Set[Set] {
	var of []gamedesk.Level
	for i, l := range levels.All {
		of = append(of, gamedesk.Level{Name: fmt.Sprintf("level %d", i+1), Does: l.Name})
	}
	clocks := gamedesk.Narrowing[Set]{Under: "by clock", Choices: []gamedesk.Wanted[Set]{{Button: "Any clock"}}}
	for c := range control.Classes {
		w := gamedesk.Wanted[Set]{Button: c.Name(), Before: gamedesk.Lower(c.Name()) + " ", Wants: func(g Game, _ int) bool { return control.Of(g.Clock) == c }}
		if c == control.Untimed {
			w.Before, w.After = "", " without a clock"
		}
		clocks.Choices = append(clocks.Choices, w)
	}
	results := gamedesk.ByResult[Set]()
	for i := range results.Choices {
		if results.Choices[i].Button == "Draws" {
			results.Choices[i].Wants = func(g Game, _ int) bool { return result(g) && g.End.Winner == played.Nobody }
		}
	}
	return gamedesk.Set[Set]{
		Name: Name, Noun: "game", Pages: int(Written) + 1, Looks: int(Looks), Lessons: Lessons,
		Rules: sitting.Rules[Set]{Turn: turn, Late: t.late, Watch: watch}, Levels: of, Steps: halves,
		Narrowings: []gamedesk.Narrowing[Set]{{Under: "by player", Player: true}, clocks, results, gamedesk.ByKind[Set]()},
		GoingFirst: true, Row: t.lists, Someone: t.counts,
		Kin:  func(one, other Game) bool { return control.Of(one.Clock) == control.Of(other.Clock) },
		Pool: kin(control.Rapid), PoolName: "Rapid rating, 10 to 60 minutes a player",
	}
}

// Seats, Remember, Opened, Side and About are what the shared desk asks of this app.
func (t *Desk) Seats() []played.Seat { return t.s.Setup.Seats[:] }
func (t *Desk) Remember() error      { return t.state.Write(t.s) }
func (t *Desk) Side(at int) string   { return gambit.Side(at).Name() }

func (t *Desk) Opened() {
	g := t.Sit.Game()
	t.of, _ = written(g) // it was checked as it was read
	t.claims = t.of.Claims()
	t.puts()
	t.branch, t.would, t.offers, t.found = t.of, false, false, ""
	t.can, t.checked = [2]winnable.Answer{}, false
	if t.s.Round != g.ID {
		t.s.Round = 0
	}
}

// puts lets go of whatever is chosen on the board.
func (t *Desk) puts() { t.chosen, t.seen, t.pawn = gambit.Nowhere, nil, nil }

// Look is the look in use.
func (t *Desk) Look() Look { return Look(t.S.Look) }

// Stands stops the clock for another screen, else lets it go on; it stays stopped where the computer has failed and
// while moves are tried.
func (t *Desk) Stands(on bool) {
	if !t.Failed && t.S.Page != gamedesk.Trying {
		t.Desk.Stands(on)
	}
}

// Do does what a tap asks and remembers it.
func (t *Desk) Do(a gamedesk.Act, at int) {
	if a == Square && t.Now().Sub(t.since) < Settles {
		return // it was meant for what the board showed before
	}
	switch t.Touched(); {
	case a >= SetSides || a == gamedesk.Start:
		t.sets(a, at)
	case a >= gamedesk.Own || a >= gamedesk.TakeBack && a < gamedesk.Start || a == gamedesk.Yes || a == gamedesk.No || a >= gamedesk.TryMove && a <= gamedesk.TryAgain:
		if t.Sit != nil {
			t.plays(a, at)
		}
	default:
		t.Does(a, at)
	}
	t.looks()
	t.Keep()
}

// looks notes the moment from which the board shows something else.
func (t *Desk) looks() {
	now := picture{page: t.S.Page, ask: t.Ask, seen: t.seen != nil}
	if t.Sit != nil {
		now.game, now.half, now.step, now.flip = t.Sit.Game().ID, t.of.Len()+t.branch.Len(), t.S.Step, t.flipped()
	}
	if now != t.was {
		t.was, t.since = now, t.Now()
	}
}
