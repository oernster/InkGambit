package winnable

import (
	"testing"

	"inkgambit/internal/domain/gambit"
)

func position(t *testing.T, fen string) gambit.Position {
	t.Helper()
	p, err := gambit.ReadFEN(fen)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func never() bool { return false }

// proves fails unless a line of moves is legal and ends in mate by a side.
func proves(t *testing.T, p gambit.Position, side gambit.Side, line []gambit.Move) {
	t.Helper()
	fen := p.FEN()
	for i, m := range line {
		next, err := p.Play(m)
		if err != nil {
			t.Fatalf("%s: move %d, %s: %v", fen, i+1, m.Text(), err)
		}
		p = next
	}
	if !p.Mate() || p.Turn() == side {
		t.Errorf("%s: the line of %d moves does not end in mate by %s", fen, len(line), side.Name())
	}
}

const (
	walled = "3k4/8/8/p2p2p1/P2P2P1/8/3K4/8 w - - 0 1"
	oneWay = "5b2/p7/Pp3k2/1Pp1pBp1/2P1P1P1/5K2/8/8 w - - 0 1"
)

// FR-025, FR-031, FR-075, FR-076: each position with what White and Black can still do.
func TestWhoCanStillMate(t *testing.T) {
	t.Parallel()
	for fen, want := range map[string][2]Answer{
		"8/8/4k3/4b3/8/3KB3/8/8 w - - 0 1":  {Cannot, Cannot},
		walled:                              {Cannot, Cannot},
		"k7/P1K5/8/8/8/8/8/8 b - - 0 1":     {Cannot, Cannot},
		oneWay:                              {Can, Cannot},
		"8/8/8/8/8/B7/8/kbK5 b - - 0 1":     {Can, Can},
		"8/8/8/8/6n1/7k/Q7/7K w - - 0 1":    {Can, Cannot},
		"8/8/8/8/6n1/7k/8/5R1K w - - 0 1":   {Can, Can},
		"k7/8/1K6/3N4/3N4/8/8/8 b - - 0 1":  {Can, Cannot},
		"8/8/8/2k5/3Pp3/8/8/4K3 b - d3 0 1": {Can, Can},
		"R5k1/5ppp/8/8/8/8/8/6K1 b - - 0 1": {Can, Cannot},
		"7k/5Q2/6K1/8/8/8/8/8 b - - 0 1":    {Cannot, Cannot},
		gambit.First.FEN():                  {Can, Can},
		"7k/8/8/p7/8/8/N7/K7 w - - 0 1":     {Can, Can}, // the pawn on a5 can shut its own king in
	} {
		p := position(t, fen)
		for _, side := range []gambit.Side{gambit.White, gambit.Black} {
			got := Look(p, side, Long, never)
			if got.Answer != want[side] {
				t.Errorf("%s: %s is answered %d after %d positions, want %d", fen, side.Name(), got.Answer, got.Positions, want[side])
			}
			if got.Answer == Can {
				proves(t, p, side, got.Line)
			}
		}
		if dead := want == [2]Answer{Cannot, Cannot}; Dead(p, Short, never) != dead {
			t.Errorf("%s: dead is %v", fen, !dead)
		}
	}
}

// FR-027: a limit that is reached leaves a position open, a search that is stopped as well.
func TestTheLimit(t *testing.T) {
	t.Parallel()
	if p := position(t, walled); Dead(p, 1, never) || !Dead(p, Short, never) {
		t.Error("the wall of pawns with a limit of 1 and without")
	}
	if got := Look(position(t, "8/8/4k3/4b3/8/3KB3/8/8 w - - 0 1"), gambit.White, 1, never); got.Answer != Cannot {
		t.Error("the count of pieces needs no search")
	}
	p := position(t, oneWay)
	if got := Look(p, gambit.White, Short, never); got.Answer != Undecided || got.Positions != Short || got.Line != nil {
		t.Errorf("with the short limit: %+v", got)
	}
	asked := 0
	got := Look(p, gambit.White, Long, func() bool { asked++; return asked == 2 })
	if got.Answer != Undecided || got.Positions == 0 || got.Positions >= Long || asked != 2 {
		t.Errorf("stopped: %+v after %d askings", got, asked)
	}
	again := Look(p, gambit.White, Long, never)
	if other := Look(p, gambit.White, Long, never); again.Positions != other.Positions || len(again.Line) != len(other.Line) {
		t.Error("one position is answered in two ways")
	}
}

// RULES.md, section 3: which pieces can mate whatever stands on the other side, the king alone among them.
func TestTooLittleToMate(t *testing.T) {
	t.Parallel()
	for fen, want := range map[string]bool{
		"4k3/8/8/8/8/8/8/4K3 w - - 0 1":       true,
		"4k3/8/8/8/8/8/8/N3K3 w - - 0 1":      true,
		"q3k3/8/8/8/8/8/8/N3K3 w - - 0 1":     true,
		"qq2k3/8/8/8/8/8/8/N3K3 w - - 0 1":    true,
		"r3k3/8/8/8/8/8/8/N3K3 w - - 0 1":     false,
		"b3k3/8/8/8/8/8/8/N3K3 w - - 0 1":     false,
		"n3k3/8/8/8/8/8/8/N3K3 w - - 0 1":     false,
		"4k3/p7/8/8/8/8/8/N3K3 w - - 0 1":     false,
		"4k3/8/8/8/8/8/8/NN2K3 w - - 0 1":     false,
		"4k3/8/8/8/8/8/8/NB2K3 w - - 0 1":     false,
		"4k3/8/8/8/8/8/8/B3K3 w - - 0 1":      true,
		"qr2k3/8/8/8/8/8/8/B3K3 w - - 0 1":    true,
		"4k3/8/8/8/8/8/1B6/B3K3 w - - 0 1":    true,
		"4k3/8/8/8/8/8/8/BB2K3 w - - 0 1":     false,
		"4k2b/8/8/8/8/8/8/B3K3 w - - 0 1":     true,
		"b3k3/8/8/8/8/8/8/B3K3 w - - 0 1":     false,
		"n3k3/8/8/8/8/8/8/B3K3 w - - 0 1":     false,
		"4k3/p7/8/8/8/8/8/B3K3 w - - 0 1":     false,
		"4k3/8/8/8/8/8/P7/4K3 w - - 0 1":      false,
		"4k3/8/8/8/8/8/8/R3K3 w - - 0 1":      false,
		"4k3/8/8/8/8/8/8/Q3K3 w - - 0 1":      false,
		"rnbqkbnr/8/8/8/8/8/8/4K3 w - - 0 1":  true,
		"rnbqkbnr/8/8/8/8/8/8/N3K3 w - - 0 1": false,
	} {
		if got := poor(position(t, fen), gambit.White); got != want {
			t.Errorf("%s: too little is %v", fen, got)
		}
	}
}
