package application

import (
	"errors"
	"slices"

	"remarkablepro-common/application/gamedesk"
	"remarkablepro-common/application/sitting"
	"remarkablepro-common/domain/played"

	"inkgambit/internal/domain/gambit"
	"inkgambit/internal/domain/sheet"
)

// plays answers a tap on a game's page that another app would answer in another way.
func (t *Desk) plays(a gamedesk.Act, at int) {
	switch a {
	case Square:
		t.taps(gambit.Square(at))
	case Becomes:
		if t.pawn != nil && at >= 0 && at < len(gambit.Promotions) {
			m := *t.pawn
			m.Becomes = gambit.Promotions[at]
			t.pawn = nil
			t.moves(m)
		}
	case LeavePawn:
		t.pawn = nil
	case PlaySeen:
		if t.seen != nil {
			t.makes(*t.seen)
		}
	case NotSeen:
		t.puts()
	case gamedesk.TryMove, gamedesk.LeaveTrying: // the clocks stand while moves are tried (FR-089)
		t.puts()
		t.Does(a, at)
		t.Sit.Stands(a == gamedesk.TryMove)
	case gamedesk.TryAgain:
		t.Does(a, at)
		t.Stands(false)
	case AsTwo:
		t.asTwo()
	case gamedesk.TakeBack:
		t.takesBack()
	case Fewer:
		t.goes = 1
	case gamedesk.PlayTried:
		t.playsTried()
	case WouldPlay:
		t.would = t.S.Page == gamedesk.Trying && !t.branch.Over()
	case gamedesk.Rematch:
		t.again()
	case TurnBoard:
		t.puts()
		if t.s.Round == 0 {
			t.s.Round = t.Sit.Game().ID
		} else {
			t.s.Round = 0
		}
	case ToMoves:
		t.S.Page, t.S.List = Written, len(t.of.Rows()) // the last page
	case ToGame:
		t.S.Page = gamedesk.Play
		if t.Sit.Game().Over() {
			t.S.Page = gamedesk.Replay
		}
	default:
		t.draws(a, at)
	}
}

// board is the game the taps are for: the one that is open, else the branch.
func (t *Desk) board() sheet.Game {
	if t.S.Page == gamedesk.Trying {
		return t.branch
	}
	return t.of
}

// taps answers a tap on a square (FR-042 to FR-045).
func (t *Desk) taps(at gambit.Square) {
	if at < 0 || at >= gambit.Squares || t.pawn != nil || t.seen != nil || t.would || t.S.Page != gamedesk.Trying && !t.Live() {
		return
	}
	p := t.board().Position()
	for _, m := range p.From(t.chosen) {
		if m.To == at {
			if m.Becomes != gambit.None {
				t.pawn = &gambit.Move{From: m.From, To: m.To}
				return
			}
			t.moves(m)
			return
		}
	}
	if at == t.chosen || p.At(at).Side() != p.Turn() {
		at = gambit.Nowhere
	}
	t.chosen = at
}

// moves makes a move, else shows it first (FR-048).
func (t *Desk) moves(m gambit.Move) {
	switch {
	case t.S.Page == gamedesk.Trying:
		t.branch, _ = t.branch.Play(sheet.Action{Move: m}) // it is one of the legal ones
		t.puts()
	case t.s.Asks:
		t.puts()
		t.seen = &m
	default:
		t.makes(m)
	}
}

// makes plays a move in the game itself, with an offer of a draw where one was made.
func (t *Desk) makes(m gambit.Move) {
	a := sheet.Action{Move: m}
	if t.offers {
		a.Offer = sheet.Offered
	}
	t.does(a)
}

// does puts an entry to the game: a move or what ends it. What the rules refuse leaves all as it was (FR-012). It
// answers whether it was put there.
func (t *Desk) does(a sheet.Action) (well bool) {
	next, err := t.of.Play(a)
	if err != nil {
		t.puts()
		t.Says = gamedesk.NotMade
		return false
	}
	page := t.S.Page
	switch err := t.Sit.Play(a.Text(), ended(next)); {
	case err == nil, errors.Is(err, sitting.ErrTime) && (t.Sit.Game().Over() || t.Sit.Game().Paused):
		if t.Shows(); page == Written && !t.Sit.Game().Over() {
			t.S.Page = page // the computer moves while its moves are read
		}
		return true
	default:
		t.puts()
		t.Asks(gamedesk.Nothing)
		t.Says = gamedesk.NotMade
	}
	return false
}

// playsTried plays the first of the moves tried in the game itself (FR-091).
func (t *Desk) playsTried() {
	if n := t.of.Len(); t.S.Page == gamedesk.Trying && t.branch.Len() > n {
		m := t.branch.Halves()[n].Move
		t.Shows()
		t.makes(m)
	}
}

// takesBack takes a move back: at once from a branch or from the computer, else once the other player agrees.
func (t *Desk) takesBack() {
	switch g := t.Sit.Game(); {
	case t.S.Page == gamedesk.Trying:
		if t.branch.Len() > t.of.Len() {
			t.branch = t.branch.Back(t.branch.Len() - 1)
		}
		t.puts()
		t.would = false
	case !t.canTakeBack():
	case gamedesk.Machine(g) != gamedesk.None:
		t.goes = t.of.Len() - t.back()
		t.goesBack()
	default:
		t.puts()
		t.goes = min(len(g.Seats), t.of.Len())
		t.Asks(gamedesk.AskBack)
	}
}

func (t *Desk) goesBack() {
	t.Saves(func() error { return t.Sit.Back(t.of.Len() - t.goes) })
}

// back is how many half-moves are left once the last one a person made is taken back; gamedesk.None where there is
// none.
func (t *Desk) back() int {
	g := t.Sit.Game()
	for i := t.of.Len() - 1; i >= 0; i-- {
		if int(t.of.At(i).Turn()) != gamedesk.Machine(g) {
			return i
		}
	}
	return gamedesk.None
}

func (t *Desk) canTakeBack() bool {
	g := t.Sit.Game()
	return !g.Over() && !g.Rated && t.back() != gamedesk.None
}

// again starts another game with the same choices and the colours changed over (FR-062).
func (t *Desk) again() {
	next := Game{Start: t.Sit.Game().Start}
	next.Seats = []played.Seat{next.Seats[1], next.Seats[0]}
	t.Begins(next)
}

// asTwo has a game against the computer go on between two people, a guest in its seat (FR-104).
func (t *Desk) asTwo() {
	g := t.Sit.Game()
	at := gamedesk.Machine(g)
	if at == gamedesk.None || g.Over() {
		return
	}
	g.Seats = slices.Clone(g.Seats)
	g.Seats[at] = played.Seat{Who: played.Guest}
	if g.Set.Lies == Its {
		g.Set.Lies = Stays
	}
	kept, err := t.Book.Save(g)
	if err != nil {
		t.Says = gamedesk.NotMade
		return
	}
	t.Opens(kept)
}

// flipped reports whether Black is near (FR-041 and FR-049).
func (t *Desk) flipped() bool {
	g, near := t.Sit.Game(), gambit.White
	machine := gamedesk.Machine(g)
	switch g.Set.Lies {
	case Turns:
		near = t.shown().Turn()
	case Its:
		near = gambit.Side(machine)
	case Stays:
		if machine != gamedesk.None {
			near = gambit.Side(1 - machine)
		}
	}
	return (near == gambit.Black) != (t.s.Round != 0)
}
