package winnable

import "inkgambit/internal/domain/gambit"

// What makes a position seem farther from a mate. Only the order of a search rests on these, never its answer.
// They were tuned on random positions of sixteen kinds for the fewest positions looked at.
const (
	escape   = 3    // each square the king could still step to
	cornered = 7    // each step of the king from the nearest corner
	apart    = 7    // each step between the kings; each move from a pattern
	unmade   = 3    // each step of the nearest pawn from the last rank, where only a pawn could become enough
	burden   = 12   // each piece of the other side that could still help its king
	soldier  = 8    // each pawn of the other side
	moved    = 5    // a check that takes a move first
	shut     = 2    // each piece in the way of a check
	distant  = 14   // no check in sight
	unlike   = 600  // no pattern fits
	farthest = 2000 // more than any position comes to
)

// view is a position sorted for the guess: the kings, the men of the side that would mate and of the other.
type view struct {
	on            *gambit.Position
	king, mated   gambit.Square
	own, others   []spot
	heavy, pawns  int // rooks with queens and pawns among own
	soldiers      int // pawns among others
	left          int // how far the nearest pawn of own is from the last rank
	first, second [2 * gambit.Files]spot
}

// spot is a piece on its square.
type spot struct {
	gambit.Piece
	at gambit.Square
}

func seen(p *gambit.Position, side gambit.Side) *view {
	v := &view{on: p, king: p.King(side), mated: p.King(side.Other()), left: gambit.Files}
	v.own, v.others = v.first[:0], v.second[:0]
	for s := range gambit.Square(gambit.Squares) {
		m := p.At(s)
		switch k := m.Kind(); {
		case k == gambit.None || k == gambit.King:
		case m.Side() != side:
			v.others = append(v.others, spot{m, s})
			if k == gambit.Pawn {
				v.soldiers++
			}
		default:
			v.own = append(v.own, spot{m, s})
			if k == gambit.Pawn {
				v.pawns++
				v.left = min(v.left, gambit.Files-1-ranks(side, s))
			} else if k == gambit.Rook || k == gambit.Queen {
				v.heavy++
			}
		}
	}
	return v
}

// away guesses how far a position is from a mate by the side of a search. With nothing but minor pieces it
// steers for a pattern, else for a king alone in a corner with the other king and a check near.
func (l *looking) away(p *gambit.Position) int {
	v := seen(p, l.side)
	if v.heavy == 0 && v.pawns == 0 {
		return l.nearest(v)
	}
	out := apart*steps(v.mated, v.king) + burden*(len(v.others)-v.soldiers) + soldier*v.soldiers + v.checking(l.side)
	for _, at := range gambit.Of(l.side.Other(), gambit.King).Steps(v.mated) {
		if p.At(at).Side() != l.side.Other() && !p.Attacked(at, l.side) {
			out += escape
		}
	}
	if v.heavy == 0 {
		out += unmade * v.left
	}
	near := gambit.Files
	for _, corner := range corners {
		near = min(near, steps(v.mated, corner))
	}
	return min(farthest, out+cornered*near)
}

// checking guesses what it takes to attack the king.
func (v *view) checking(side gambit.Side) int {
	best := distant
	var lined, slanted squares // where a move along a line, along a slant could bring a piece
	for _, s := range v.own {
		switch s.Kind() {
		case gambit.Knight:
			best = min(best, moved*(hops[s.at][v.mated]-1))
		case gambit.Rook, gambit.Queen, gambit.Bishop:
			reached := v.ahead(s)
			if s.Kind() != gambit.Bishop {
				lined |= reached
			}
			if s.Kind() != gambit.Rook {
				slanted |= reached
			}
		}
	}
	for _, way := range []struct {
		kind  gambit.Kind
		reach squares
	}{{gambit.Rook, lined}, {gambit.Bishop, slanted}} {
		for _, line := range way.kind.Lines(v.mated) {
			cost := 0
			for _, s := range line {
				m := v.on.At(s)
				if m.Side() == side && (m.Kind() == way.kind || m.Kind() == gambit.Queen) {
					best = min(best, cost)
				} else if way.reach.has(s) {
					best = min(best, cost+moved)
				}
				if m != 0 {
					cost += shut
				}
			}
		}
	}
	return best
}

// ahead are the squares a rook, a bishop or a queen can go to.
func (v *view) ahead(s spot) (out squares) {
	for _, line := range s.Kind().Lines(s.at) {
		for _, to := range line {
			m := v.on.At(to)
			if m.Side() != s.Side() {
				out |= only(to)
			}
			if m != 0 {
				break
			}
		}
	}
	return out
}

// hops is how many moves a knight needs from one square to another.
var hops = hopping()

func hopping() (out [gambit.Squares][gambit.Squares]int) {
	knight := gambit.Of(gambit.White, gambit.Knight)
	for from := range out {
		seen := []gambit.Square{gambit.Square(from)}
		met := only(gambit.Square(from))
		for i := 0; i < len(seen); i++ {
			for _, to := range knight.Steps(seen[i]) {
				if !met.has(to) {
					met |= only(to)
					out[from][to] = out[from][seen[i]] + 1
					seen = append(seen, to)
				}
			}
		}
	}
	return out
}

// corners of the board.
var corners = []gambit.Square{
	gambit.At(0, 0), gambit.At(gambit.Files-1, 0), gambit.At(0, gambit.Files-1), gambit.At(gambit.Files-1, gambit.Files-1),
}

// ranks is how far a pawn has come.
func ranks(side gambit.Side, s gambit.Square) int {
	if side == gambit.White {
		return s.Rank()
	}
	return gambit.Files - 1 - s.Rank()
}

// steps is how many moves a king needs from one square to another.
func steps(a, b gambit.Square) int {
	return max(a.File()-b.File(), b.File()-a.File(), a.Rank()-b.Rank(), b.Rank()-a.Rank())
}
