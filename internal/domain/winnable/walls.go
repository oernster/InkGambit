package winnable

import (
	"math/bits"

	"inkgambit/internal/domain/gambit"
)

// squares is a set of them, a bit for each.
type squares uint64

func only(s gambit.Square) squares { return 1 << s }

func (q squares) has(s gambit.Square) bool { return q&only(s) != 0 }

// each calls do with every square of a set.
func (q squares) each(do func(gambit.Square)) {
	for ; q != 0; q &= q - 1 {
		do(gambit.Square(bits.TrailingZeros64(uint64(q))))
	}
}

// man is a piece of a position with every square it could ever come to, more of them rather than fewer.
type man struct {
	gambit.Piece
	start gambit.Square
	reach squares
}

// walls finds what can never move or be taken in a position, such as pawns that stand head to head, then
// where every other piece could ever come to. A move that the rules allow is never left out: each piece is
// moved as if all the others stood where it suits best.
type walls struct {
	men []man
	on  [gambit.Squares]int // which of men stood on a square at first, from 1
	// taken are the squares where each side could take something.
	taken [2]squares
}

// blocked reports a proof that a side can never mate because of what stands in the way. False proves nothing.
func blocked(p gambit.Position, side gambit.Side) bool {
	w := &walls{}
	for s := range gambit.Square(gambit.Squares) {
		if m := p.At(s); m != 0 {
			w.men = append(w.men, man{m, s, only(s)})
			w.on[s] = len(w.men)
		}
	}
	if passing := p.Passing(); passing != gambit.Nowhere {
		// The pawn that has just gone past the square can still be taken there.
		ahead := gambit.Of(p.Turn().Other(), gambit.Pawn).Ahead(passing)
		w.men[w.on[ahead]-1].reach |= only(passing)
	}
	return w.spread() && !w.mates(side)
}

// spread finds where every piece could come to; false where a pawn could reach the last rank, after which
// anything could happen.
func (w *walls) spread() bool {
	for grown := true; grown; {
		grown = false
		for i := range w.men {
			m := &w.men[i]
			before := m.reach
			before.each(func(from gambit.Square) { m.reach |= w.goes(m.Piece, from) })
			if m.reach == before {
				continue
			}
			grown = true
			w.taken[m.Side()] |= m.reach
			if m.Kind() == gambit.Pawn && m.reach&ends != 0 {
				return false
			}
		}
	}
	return true
}

// ends are the first and the last rank.
const ends squares = 0xFF000000000000FF

// fixed reports a piece that stood on a square at first and can neither leave it nor be taken there.
func (w *walls) fixed(s gambit.Square) bool {
	if w.on[s] == 0 {
		return false
	}
	m := w.men[w.on[s]-1]
	return m.reach == only(s) && !w.taken[m.Side().Other()].has(s)
}

// enters reports whether a piece could come to a square that it attacks.
func (w *walls) enters(m gambit.Piece, s gambit.Square) bool {
	if w.fixed(s) {
		// It can be taken, unless it is a king or one's own.
		there := w.men[w.on[s]-1]
		if there.Side() == m.Side() || there.Kind() == gambit.King {
			return false
		}
	}
	return m.Kind() != gambit.King || !w.guarded(s, m.Side().Other())
}

// guarded reports whether a pawn that never moves attacks a square for a side.
func (w *walls) guarded(s gambit.Square, by gambit.Side) bool {
	for _, from := range gambit.Of(by.Other(), gambit.Pawn).Steps(s) {
		if w.on[from] != 0 && w.men[w.on[from]-1].Piece == gambit.Of(by, gambit.Pawn) && w.fixed(from) {
			return true
		}
	}
	return false
}

// goes are the squares a piece could go to from another.
func (w *walls) goes(m gambit.Piece, from gambit.Square) (out squares) {
	if m.Kind() == gambit.Pawn {
		return w.pawn(m, from)
	}
	for _, to := range m.Steps(from) {
		if w.enters(m, to) {
			out |= only(to)
		}
	}
	for _, line := range m.Kind().Lines(from) {
		for _, to := range line {
			if w.enters(m, to) {
				out |= only(to)
			}
			if w.fixed(to) {
				break
			}
		}
	}
	return out
}

func (w *walls) pawn(m gambit.Piece, from gambit.Square) (out squares) {
	if one := m.Ahead(from); one != gambit.Nowhere && !w.fixed(one) {
		out |= only(one) // a double step comes to the same squares as two of these
	}
	for _, to := range m.Steps(from) {
		for _, other := range w.men {
			if other.Side() != m.Side() && other.Kind() != gambit.King && other.reach.has(to) {
				out |= only(to)
			}
		}
	}
	return out
}

// attacks are the squares a piece could ever attack, those of its lines up to the first piece that never
// moves.
func (w *walls) attacks(m man) (out squares) {
	m.reach.each(func(from gambit.Square) {
		for _, to := range m.Steps(from) {
			out |= only(to)
		}
		for _, line := range m.Kind().Lines(from) {
			for _, to := range line {
				out |= only(to)
				if w.fixed(to) {
					break
				}
			}
		}
	})
	return out
}

// mates reports whether a side could mate if everything went its way: some square the other king could come to
// can be attacked and each square around it can be attacked too, else held by a piece of that king's own.
func (w *walls) mates(side gambit.Side) bool {
	var checks, holds squares
	var king squares
	var own []squares
	for _, m := range w.men {
		switch {
		case m.Side() == side:
			reached := w.attacks(m)
			holds |= reached
			if m.Kind() != gambit.King {
				checks |= reached
			}
		case m.Kind() == gambit.King:
			king = m.reach
		default:
			own = append(own, m.reach)
		}
	}
	mated := false
	(king & checks).each(func(at gambit.Square) {
		var open []gambit.Square
		for _, next := range gambit.Of(side, gambit.King).Steps(at) {
			if !holds.has(next) {
				open = append(open, next)
			}
		}
		mated = mated || filled(open, own)
	})
	return mated
}

// filled reports whether each of some squares can be held by a piece of its own.
func filled(open []gambit.Square, own []squares) bool {
	holder := make([]int, len(own)) // the open square each piece holds, from 1
	// seat finds a piece for a square, moving others over to squares they can hold as well.
	var seat func(square int, asked []bool) bool
	seat = func(square int, asked []bool) bool {
		for i, reach := range own {
			if !reach.has(open[square]) || asked[i] {
				continue
			}
			asked[i] = true
			if holder[i] == 0 || seat(holder[i]-1, asked) {
				holder[i] = square + 1
				return true
			}
		}
		return false
	}
	for i := range open {
		if !seat(i, make([]bool, len(own))) {
			return false
		}
	}
	return true
}
