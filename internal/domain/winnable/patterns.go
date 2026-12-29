package winnable

import "inkgambit/internal/domain/gambit"

// pattern is a mate in a corner by minor pieces: both kings, the piece that gives check and one more, either a
// second minor piece or a piece that stands in its own king's way.
type pattern struct {
	mated, king   gambit.Square
	checks, helps spot
}

// nearby is how far the king that mates stands from the other at the most.
const nearby = 3

// patterns are those mates for a side.
func patterns(side gambit.Side) (out []pattern) {
	king, other := gambit.Of(side, gambit.King), side.Other()
	minors := []gambit.Piece{gambit.Of(side, gambit.Knight), gambit.Of(side, gambit.Bishop)}
	inWay := []gambit.Piece{gambit.Of(other, gambit.Pawn), gambit.Of(other, gambit.Knight), gambit.Of(other, gambit.Bishop), gambit.Of(other, gambit.Rook)}
	for _, corner := range corners {
		next := sees(king, corner)
		// A second minor piece holds a square from afar, a piece in the way by standing on it.
		var checks, helps []spot
		for _, m := range minors {
			sees(m, corner).each(func(s gambit.Square) { checks = append(checks, spot{m, s}) })
			var from squares
			next.each(func(s gambit.Square) { from |= sees(m, s) })
			from.each(func(s gambit.Square) { helps = append(helps, spot{m, s}) })
		}
		for _, m := range inWay {
			next.each(func(s gambit.Square) { helps = append(helps, spot{m, s}) })
		}
		for at := range gambit.Square(gambit.Squares) {
			if far := steps(corner, at); far < 2 || far > nearby {
				continue
			}
			for _, c := range checks {
				held := sees(king, at) | sees(c.Piece, c.at)
				for _, h := range helps {
					holds := sees(h.Piece, h.at)
					if h.Side() == other {
						holds = only(h.at)
					}
					// Few are left after this look at an empty board to be tried by the rules.
					if p := (pattern{corner, at, c, h}); next&^(held|holds) == 0 && p.mates(side) {
						out = append(out, p)
					}
				}
			}
		}
	}
	return out
}

// sees are the squares a piece attacks from another on an empty board.
func sees(m gambit.Piece, from gambit.Square) (out squares) {
	for _, to := range m.Steps(from) {
		out |= only(to)
	}
	for _, line := range m.Kind().Lines(from) {
		for _, to := range line {
			out |= only(to)
		}
	}
	return out
}

// mates reports whether a pattern is one by the rules.
func (c pattern) mates(side gambit.Side) bool {
	men := map[gambit.Square]gambit.Piece{
		c.mated: gambit.Of(side.Other(), gambit.King), c.king: gambit.Of(side, gambit.King),
		c.checks.at: c.checks.Piece, c.helps.at: c.helps.Piece,
	}
	const all = 4
	p, err := gambit.Place(side.Other(), men)
	return err == nil && len(men) == all && p.Mate()
}

// nearest is how far a position is from the nearest pattern.
func (l *looking) nearest(v *view) int {
	if l.patterns == nil {
		l.patterns = patterns(l.side)
	}
	// The pattern that was nearest last time is most often so again, which rules most others out at once.
	best := l.from(v, l.last, farthest)
	for i := range l.patterns {
		if cost := l.from(v, i, best); cost < best {
			best, l.last = cost, i
		}
	}
	return best
}

// from is how far a position is from a pattern, as far as it can be below a bound.
func (l *looking) from(v *view, at, bound int) int {
	c := &l.patterns[at]
	cost := apart * (steps(v.king, c.king) + steps(v.mated, c.mated))
	others := len(v.others) - v.soldiers
	switch {
	case cost >= bound:
		return bound
	case c.helps.Side() == l.side:
		return min(bound, cost+burden*others+apart*both(v.own, c.checks, c.helps))
	}
	cost += burden*max(0, others-1) + apart*closest(v.own, c.checks)
	if cost >= bound {
		return bound
	}
	return min(bound, cost+apart*closest(v.others, c.helps))
}

// closest is how many moves the nearest of some men needs to a spot, both how many two of them need to two.
func closest(men []spot, to spot) int {
	best := unlike
	for _, m := range men {
		best = min(best, trip(m, to))
	}
	return best
}

func both(men []spot, one, two spot) int {
	best := unlike
	for i, a := range men {
		for j, b := range men {
			if i != j {
				best = min(best, trip(a, one)+trip(b, two))
			}
		}
	}
	return best
}

// made is how many moves more a pawn needs once it has become a piece.
const made = 2

// trip guesses how many moves a piece needs to stand where another of its kind does, a pawn by becoming one.
func trip(m, to spot) int {
	file, rank := m.at.File()-to.at.File(), m.at.Rank()-to.at.Rank()
	switch {
	case m.Kind() == gambit.Pawn && to.Kind() == gambit.Pawn:
		left := ranks(m.Side(), to.at) - ranks(m.Side(), m.at)
		if file != 0 || left < 0 {
			return unlike
		}
		return left
	case m.Kind() == gambit.Pawn:
		return gambit.Files - 1 - ranks(m.Side(), m.at) + made
	case m.Kind() != to.Kind() || m.Kind() == gambit.Bishop && m.at.Light() != to.at.Light():
		return unlike
	case m.Kind() == gambit.Knight:
		return hops[m.at][to.at]
	case m.at == to.at:
		return 0
	case m.Kind() == gambit.Bishop && (file == rank || file == -rank), m.Kind() == gambit.Rook && (file == 0 || rank == 0):
		return 1
	}
	return 2
}
