// Package winnable finds out whether a side can still mate: whether any series of legal moves, the other side
// helping, ends in mate by it (FR-026). The Laws ask that of a dead position (5.2.2), of a side whose opponent
// gives up (5.1.2) and of one whose opponent runs out of time (6.9). The count of moves without a capture is
// left out of it.
//
// Look answers for one side. Can comes with the moves that lead to the mate, Cannot with certainty; Undecided
// is all that is said once its limit of positions is reached. A position gives the same answer on every machine
// unless it was stopped. Dead asks for both sides after a move: true ends the game as a draw.
//
// Cannot has three grounds: too little material, a wall that nothing gets past or every position that can
// still come having been looked at.
package winnable

import "inkgambit/internal/domain/gambit"

// Answer is what is known of a side.
type Answer int

const (
	Undecided Answer = iota
	Can
	Cannot
)

// Found is the answer with how many positions were looked at. Line are the moves to the mate where there is one.
type Found struct {
	Answer
	Line      []gambit.Move
	Positions int
}

// Stop reports whether a search has to end; nil for one that nothing stops.
type Stop func() bool

// Limits of positions (FR-027 and FR-028): after a move, else when a player asks or time runs out.
const (
	Short = 2000
	Long  = 100 * Short
)

// Look finds out whether a side can still mate. A limit of 1 leaves nothing but the count of pieces.
func Look(p gambit.Position, side gambit.Side, limit int, stop Stop) Found {
	switch {
	case poor(p, side):
		return Found{Answer: Cannot}
	case limit <= 1:
		return Found{}
	case blocked(p, side):
		return Found{Answer: Cannot}
	}
	return search(p, side, limit, stop, hopeless)
}

// hopeless reports that a side can never mate, by the count of pieces or by what stands in the way.
func hopeless(p gambit.Position, side gambit.Side) bool { return poor(p, side) || blocked(p, side) }

// Dead reports a proof that neither side can mate.
func Dead(p gambit.Position, limit int, stop Stop) bool {
	return Look(p, gambit.White, limit, stop).Answer == Cannot && Look(p, gambit.Black, limit, stop).Answer == Cannot
}

// count is how many pieces of each kind a side has.
type count [gambit.Kinds]int

// poor reports that a side has too little to mate whatever happens: a king alone; a knight against nothing but
// queens; bishops on squares of one colour against nothing but bishops on the same ones, rooks and queens. A
// queen next to its king can always take the knight. The two squares beside a bishop's last step to the king
// are out of reach of both the bishops and the other king, so a rook or a queen stands on each and can step
// between, which no bishop can prevent (RULES.md, section 3).
func poor(p gambit.Position, side gambit.Side) bool {
	var men [2]count
	var light, dark bool
	for s := range gambit.Square(gambit.Squares) {
		m := p.At(s)
		if m == 0 {
			continue
		}
		men[m.Side()][m.Kind()]++
		if m.Kind() == gambit.Bishop {
			light, dark = light || s.Light(), dark || !s.Light()
		}
	}
	own, other := men[side], men[side.Other()]
	if own[gambit.Pawn]+own[gambit.Rook]+own[gambit.Queen] > 0 {
		return false
	}
	switch minor := own[gambit.Knight] + own[gambit.Bishop]; {
	case minor == 0:
		return true
	case own[gambit.Knight] > 0:
		return minor == 1 && other[gambit.Pawn]+other[gambit.Knight]+other[gambit.Bishop]+other[gambit.Rook] == 0
	}
	return light != dark && other[gambit.Pawn]+other[gambit.Knight] == 0
}
