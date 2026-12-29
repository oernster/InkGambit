package winnable

import (
	"flag"
	"math/rand/v2"
	"testing"

	"inkgambit/internal/domain/gambit"
)

// long asks for the comparisons over far more positions, run by hand before a release.
var long = flag.Bool("long", false, "compare the proofs that a side cannot mate over far more positions")

// hemmed calls do with every way to put a white king and one more white piece, which gives check, round a
// black king whose own pieces, all of one kind, stand on none, some or all of the squares next to it. A piece
// farther off shuts no king in, so no other position has to be looked at.
func hemmed(minor, own gambit.Kind, corner bool, do func(gambit.Position)) {
	king := gambit.Of(gambit.Black, gambit.King)
	for at := range gambit.Square(gambit.Squares) {
		if corner && at != 0 {
			return
		}
		next := king.Steps(at)
		for which := range 1 << len(next) {
			men := map[gambit.Square]gambit.Piece{at: king}
			for i, s := range next {
				if which&(1<<i) != 0 {
					men[s] = gambit.Of(gambit.Black, own)
				}
			}
			for white := range gambit.Square(gambit.Squares) {
				if men[white] != 0 {
					continue
				}
				men[white] = gambit.Of(gambit.White, gambit.King)
				sees(gambit.Of(gambit.White, minor), at).each(func(from gambit.Square) {
					if men[from] != 0 {
						return
					}
					men[from] = gambit.Of(gambit.White, minor)
					if p, err := gambit.Place(gambit.Black, men); err == nil {
						do(p)
					}
					delete(men, from)
				})
				delete(men, white)
			}
		}
	}
}

// RULES.md, section 3: no number of queens can shut their own king in so that a knight mates it; neither can
// queens or rooks for a bishop. A rook beside a king can do so for a knight.
func TestNoMateByAMinorPiece(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		minor, own gambit.Kind
		any        bool
	}{
		{gambit.Knight, gambit.Queen, false}, {gambit.Bishop, gambit.Queen, false}, {gambit.Bishop, gambit.Rook, false},
		{gambit.Knight, gambit.Rook, true}, {gambit.Bishop, gambit.Knight, true},
	} {
		mates, tried := 0, 0
		hemmed(c.minor, c.own, !*long, func(p gambit.Position) {
			tried++
			if p.Mate() {
				mates++
			}
		})
		if tried == 0 || mates > 0 != c.any {
			t.Errorf("a %s against a king with a %s: %d mates in %d positions", c.minor.Name(), c.own.Name(), mates, tried)
		}
		t.Logf("a %s against a king with a %s: %d mates in %d positions", c.minor.Name(), c.own.Name(), mates, tried)
	}
}

// wall is a position with pawns that stand head to head on most files, none of which another could take, with
// a few other pieces.
func wall(r *rand.Rand) (gambit.Position, bool) {
	men := map[gambit.Square]gambit.Piece{}
	put := func(s gambit.Square, m gambit.Piece) {
		if men[s] == 0 {
			men[s] = m
		}
	}
	rank := 2 + r.IntN(3)
	for file := range gambit.Files {
		if rank = min(5, max(1, rank+2*r.IntN(2)-1)); r.IntN(8) > 0 {
			put(gambit.At(file, rank), gambit.Of(gambit.White, gambit.Pawn))
			put(gambit.At(file, rank+1), gambit.Of(gambit.Black, gambit.Pawn))
		}
	}
	for _, s := range []gambit.Side{gambit.White, gambit.Black} {
		put(gambit.Square(r.IntN(gambit.Squares)), gambit.Of(s, gambit.King))
		for range r.IntN(3) {
			kind := []gambit.Kind{gambit.Bishop, gambit.Bishop, gambit.Knight, gambit.Rook, gambit.Pawn}[r.IntN(5)]
			put(gambit.Square(r.IntN(gambit.Squares)), gambit.Of(s, kind))
		}
	}
	p, err := gambit.Place(gambit.Side(r.IntN(2)), men)
	return p, err == nil
}

// Whatever is called hopeless at a look is searched as if it were not: no mate is ever found. Where every
// position that can come is met, the search says the same.
func TestTheWallsAreNeverWrong(t *testing.T) {
	t.Parallel()
	tries, limit := 3000, 2000
	if *long {
		tries, limit = 300_000, 20_000
	}
	r := rand.New(rand.NewPCG(1, 2))
	hopes := func(gambit.Position, gambit.Side) bool { return false }
	called, whole := 0, 0
	for range tries {
		p, ok := wall(r)
		if !ok {
			continue
		}
		for _, side := range []gambit.Side{gambit.White, gambit.Black} {
			if poor(p, side) || !blocked(p, side) {
				continue
			}
			called++
			switch got := search(p, side, limit, never, hopes); got.Answer {
			case Can:
				t.Errorf("%s: %s cannot mate, it is said, yet does in %d moves", p.FEN(), side.Name(), len(got.Line))
			case Cannot:
				whole++
			}
		}
	}
	if whole == 0 {
		t.Error("no position was searched to its end")
	}
	t.Logf("%d answers by a wall alone, %d of them with every position met", called, whole)
}

// The double step just made is remembered: that pawn can be taken, which opens the wall.
func TestAWallThatOpensInPassing(t *testing.T) {
	t.Parallel()
	shut := position(t, "4k3/8/8/p1p1p1p1/PpPpPpPp/1P1P1P1P/8/4K3 b - - 0 1")
	open := position(t, "4k3/8/8/p1p1p1p1/PpPpPpPp/1P1P1P1P/8/4K3 b - c3 0 1")
	if !blocked(shut, gambit.Black) || blocked(open, gambit.Black) {
		t.Errorf("blocked is %v without the step, %v after it", blocked(shut, gambit.Black), blocked(open, gambit.Black))
	}
}
