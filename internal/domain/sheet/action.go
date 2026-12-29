package sheet

import (
	"errors"
	"fmt"
	"slices"
	"strings"

	"inkgambit/internal/domain/gambit"
)

// Does is what an action is.
type Does int

const (
	Moves  Does = iota
	Claims      // the side to move claims a draw, with Move the one it was about to make
	Agrees      // both agree on a draw
	Dead        // it is proved that neither side can mate
)

// OnTheBoard is the move of a claim that rests on the position as it stands.
var OnTheBoard = gambit.Move{}

// Offer is an offer of a draw by the side that made a move. It stands until it is refused, which the next move
// does as well (FR-029).
type Offer int

const (
	NoOffer Offer = iota
	Offered
	Refused
)

// Action is an entry of the sheet.
type Action struct {
	Does  Does
	Move  gambit.Move
	Offer Offer
}

// The words an action is written with, a move being its own.
const (
	claiming = "claim"
	agreeing = "agreed"
	dead     = "dead"
	offering = "="
	refusing = "=-"
)

// Text is an action in writing: e2e4, with an offer of a draw e2e4= and with a refused one e2e4=-, else claim,
// claim g1f3, agreed or dead.
func (a Action) Text() string {
	switch a.Does {
	case Claims:
		if a.Move == OnTheBoard {
			return claiming
		}
		return claiming + " " + a.Move.Text()
	case Agrees:
		return agreeing
	case Dead:
		return dead
	}
	return a.Move.Text() + [...]string{"", offering, refusing}[a.Offer]
}

// ErrText refuses a text that is no action.
var ErrText = errors.New("not an entry of a game")

// Read is the action of a text, whether or not the game allows it.
func Read(text string) (Action, error) {
	switch text {
	case claiming:
		return Action{Does: Claims, Move: OnTheBoard}, nil
	case agreeing:
		return Action{Does: Agrees}, nil
	case dead:
		return Action{Does: Dead}, nil
	}
	a, rest := Action{}, text
	if move, with := strings.CutPrefix(text, claiming+" "); with {
		a.Does, rest = Claims, move
	} else if move, refused := strings.CutSuffix(text, refusing); refused {
		a.Offer, rest = Refused, move
	} else if move, offered := strings.CutSuffix(text, offering); offered {
		a.Offer, rest = Offered, move
	}
	m, err := gambit.ReadMove(rest)
	a.Move = m
	// What reads as a move from a square to itself would be a claim without one.
	if err != nil || a.Text() != text {
		return Action{}, fmt.Errorf("%w: %.20q", ErrText, text)
	}
	return a, nil
}

// Texts are the entries of the game in writing.
func (g Game) Texts() []string {
	out := make([]string, 0, len(g.halves)+1)
	for _, h := range g.halves {
		out = append(out, Action{Move: h.Move, Offer: h.Offer}.Text())
	}
	if g.closing != nil {
		out = append(out, g.closing.Text())
	}
	return out
}

// Offers is the side whose offer of a draw stands; Neither where none does.
func (g Game) Offers() gambit.Side {
	if n := len(g.halves); n == 0 || g.Over() || g.halves[n-1].Offer != Offered {
		return gambit.Neither
	}
	return g.Turn().Other()
}

// MayOffer reports whether a draw can be offered: both sides have moved (5.2.3 of the Laws).
func (g Game) MayOffer() bool { return !g.Over() && len(g.halves) >= opened }

// Marked is the game with an offer of a draw put to its last move, else the answer to it. An offer of the side
// to move is put to the move it makes.
func (g Game) Marked(o Offer) (Game, error) {
	if g.Over() {
		return g, ErrOver
	}
	if len(g.halves) < opened {
		return g, ErrEarly
	}
	g.halves = slices.Clone(g.halves)
	g.halves[len(g.halves)-1].Offer = o
	return g, nil
}

// drawn is the sign of an offer of a draw.
const drawn = " (=)"

// Written is a half-move, counted from 0, as people read it, with (=) where a draw was offered.
func (g Game) Written(half int) string {
	h := g.halves[half]
	text := g.At(half).Written(h.Move)
	if h.Offer != NoOffer {
		text += drawn
	}
	return text
}

// Row is a move of both sides: its number and what each played. Half is White's half-move, counted from 0;
// below 0 where Black began.
type Row struct {
	Number       int
	White, Black string
	Half         int
}

// Waits stands for White's move where Black began.
const Waits = "..."

// Rows are the half-moves in pairs by number.
func (g Game) Rows() (out []Row) {
	for i := range g.halves {
		before := g.At(i)
		if before.Turn() == gambit.White {
			out = append(out, Row{Number: before.Number(), White: g.Written(i), Half: i})
			continue
		}
		if len(out) == 0 {
			out = append(out, Row{Number: before.Number(), White: Waits, Half: i - 1})
		}
		out[len(out)-1].Black = g.Written(i)
	}
	return out
}

// Taken are the pieces a side has taken, the most valuable first.
func (g Game) Taken(by gambit.Side) (out []gambit.Kind) {
	for i, h := range g.halves {
		before := g.At(i)
		if at := before.Takes(h.Move); at != gambit.Nowhere && before.Turn() == by {
			out = append(out, before.At(at).Kind())
		}
	}
	slices.SortFunc(out, func(a, b gambit.Kind) int { return int(b - a) })
	return out
}
