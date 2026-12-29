// Package sheet is a game of chess as it is written down: every half-move from the first position on, how often
// a position has come, which draws can be claimed and how the game ended.
//
// A game is a value and is never changed. New begins one; Play adds an Action and answers another game; Turn
// says whose move it is, Ended how it stands, Claims what the side to move may claim. Texts are its actions in
// writing, one for each entry of the kept game; Replay makes the game again from them alone.
//
// An action is a move, the claim of a draw, the agreement on one or the finding that neither side can mate.
// That finding is a search of the package winnable, which the app makes after a move and plays as Dead once it
// is proved; a replay takes the word of the game for it. Resigning and a clock that runs out are no part of
// the sheet: the app keeps them beside the moves.
package sheet

import (
	"errors"
	"fmt"
	"slices"

	"inkgambit/internal/domain/gambit"
)

// How is the way a game ended by its own rules.
type How int

const (
	GoesOn      How = iota
	Mate            // won by the side that moved last; every other one is a draw
	Stalemate       // the side to move has no legal move and is not in check
	DeadEnd         // neither side can mate
	FifthTime       // a position has come five times
	SeventyFive     // 75 moves a side without a capture or a pawn's move
	ThirdTime       // claimed: a position has come three times
	FiftyMoves      // claimed: 50 moves a side without a capture or a pawn's move
	Agreed          // both agreed on a draw
	Hows            // the number of them
)

const (
	// thrice can be claimed, fivefold ends a game by itself (9.2 and 9.6.1 of the Laws).
	thrice   = 3
	fivefold = 5
	// fifty moves a side can be claimed, seventyFive end a game by themselves (9.3 and 9.6.2).
	fifty       = 50 * 2
	seventyFive = 75 * 2
	// opened is how many half-moves have to be made before a draw is offered (5.2.3).
	opened = 2
)

// Why an action is refused.
var (
	ErrOver  = errors.New("the game is over")
	ErrClaim = errors.New("no such draw can be claimed")
	ErrEarly = errors.New("a draw is agreed on once both sides have moved")
)

// Half is a half-move as it was played: the position after it, its offer of a draw.
type Half struct {
	Move  gambit.Move
	Offer Offer
	After gambit.Position
	bare  gambit.Position
}

// Game is a game as far as it has come.
type Game struct {
	first  gambit.Position
	halves []Half
	how    How
	// closing is the action that ended a game without being a move.
	closing *Action
}

// New is a game that begins with a position.
func New(first gambit.Position) Game {
	g := Game{first: first}
	g.settle()
	return g
}

// First is the position the game began with, Position the one on the board, At the one after so many
// half-moves; Len is how many there are and Halves are they.
func (g Game) First() gambit.Position    { return g.first }
func (g Game) Position() gambit.Position { return g.At(len(g.halves)) }
func (g Game) Len() int                  { return len(g.halves) }
func (g Game) Halves() []Half            { return slices.Clone(g.halves) }
func (g Game) At(half int) gambit.Position {
	if half == 0 {
		return g.first
	}
	return g.halves[half-1].After
}

// Turn is the side whose move it is, else would be.
func (g Game) Turn() gambit.Side { return g.Position().Turn() }

// Over reports whether the game has ended by its own rules.
func (g Game) Over() bool { return g.how != GoesOn }

// Ended is how the game stands and who has won it; Neither for a draw and while it goes on.
func (g Game) Ended() (How, gambit.Side) {
	if g.how == Mate {
		return Mate, g.Turn().Other()
	}
	return g.how, gambit.Neither
}

// Times is how often the position on the board has come.
func (g Game) Times() int { return 1 + g.came(g.Position().Bare(), len(g.halves)-1) }

// came is how often a position was there after so many half-moves or fewer. None before the last capture or
// pawn's move can be the same.
func (g Game) came(bare gambit.Position, half int) (n int) {
	for ; half >= 0; half-- {
		at := g.first
		if half > 0 {
			at = g.halves[half-1].bare
		} else {
			at = at.Bare()
		}
		if at == bare {
			n++
		}
		if half > 0 && g.halves[half-1].After.Quiet() == 0 {
			break
		}
	}
	return n
}

// Play is the game after an action, the same one where it is refused.
func (g Game) Play(a Action) (Game, error) {
	next := g
	next.halves = slices.Clip(g.halves)
	if err := next.plays(a); err != nil {
		return g, err
	}
	return next, nil
}

func (g *Game) plays(a Action) error {
	if g.Over() {
		return ErrOver
	}
	switch a.Does {
	case Moves:
		return g.moves(a)
	case Claims:
		if g.how = g.claimed(a.Move); g.how == GoesOn {
			return ErrClaim
		}
	case Agrees:
		if len(g.halves) < opened {
			return ErrEarly
		}
		g.how = Agreed
	case Dead:
		g.how = DeadEnd
	}
	g.closing = &a
	return nil
}

func (g *Game) moves(a Action) error {
	next, err := g.Position().Play(a.Move)
	if err != nil {
		return err
	}
	if a.Offer != NoOffer && len(g.halves)+1 < opened {
		return ErrEarly
	}
	g.halves = append(g.halves, Half{Move: a.Move, Offer: a.Offer, After: next, bare: next.Bare()})
	g.settle()
	return nil
}

// settle ends a game that the position on the board ends by itself. Mate comes first (FR-024).
func (g *Game) settle() {
	switch p := g.Position(); {
	case p.Mate():
		g.how = Mate
	case p.Stalemate():
		g.how = Stalemate
	case g.Times() >= fivefold:
		g.how = FifthTime
	case p.Quiet() >= seventyFive:
		g.how = SeventyFive
	}
}

// Claim is a draw that can be claimed: How it would end and the Action that claims it.
type Claim struct {
	How
	Action
}

// Claims are the draws the side to move may claim: the one the board gives, else each move that would bring
// one, to be claimed without being played (FR-019 to FR-021).
func (g Game) Claims() (out []Claim) {
	if g.Over() {
		return nil
	}
	asked := append([]gambit.Move{OnTheBoard}, g.Position().Legal()...)
	for _, m := range asked {
		if how := g.claimed(m); how != GoesOn {
			out = append(out, Claim{how, Action{Does: Claims, Move: m}})
			if m == OnTheBoard {
				return out
			}
		}
	}
	return out
}

// claimed is the draw that is right to claim with a move or with OnTheBoard; GoesOn where there is none.
func (g Game) claimed(m gambit.Move) How {
	p, times := g.Position(), g.Times()
	if m != OnTheBoard {
		next, err := p.Play(m)
		if err != nil {
			return GoesOn
		}
		p, times = next, 1+g.came(next.Bare(), len(g.halves))
	}
	switch {
	case times >= thrice:
		return ThirdTime
	case p.Quiet() >= fifty:
		return FiftyMoves
	}
	return GoesOn
}

// Claimed is the move a draw was claimed with, which was not played.
func (g Game) Claimed() (gambit.Move, bool) {
	if g.closing == nil || g.closing.Does != Claims || g.closing.Move == OnTheBoard {
		return OnTheBoard, false
	}
	return g.closing.Move, true
}

// Back is the game with only so many of its half-moves, going on from there.
func (g Game) Back(halves int) Game {
	g.halves, g.how, g.closing = g.halves[:halves:halves], GoesOn, nil
	g.settle()
	return g
}

// Replay is the game of texts from its first position on, as far as the rules allow them; the error names the
// first they do not.
func Replay(first gambit.Position, texts []string) (Game, error) {
	g := New(first)
	for i, text := range texts {
		a, err := Read(text)
		if err == nil {
			err = g.plays(a)
		}
		if err != nil {
			return g, fmt.Errorf("entry %d: %w", i+1, err)
		}
	}
	return g, nil
}
