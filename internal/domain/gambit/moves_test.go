package gambit

import (
	"errors"
	"flag"
	"slices"
	"strings"
	"testing"
)

// long asks for the counts one move deeper, run by hand before a release.
var long = flag.Bool("long", false, "count the sequences of moves one move deeper")

func position(t *testing.T, fen string) Position {
	t.Helper()
	p, err := ReadFEN(fen)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

// after is a position after moves in writing.
func after(t *testing.T, p Position, written string) Position {
	t.Helper()
	for _, w := range strings.Fields(written) {
		m, err := p.Find(w)
		if err != nil {
			t.Fatalf("%s: %v", p.FEN(), err)
		}
		p = p.After(m)
	}
	return p
}

// writings are the legal moves of a position as they are written, in the order of the alphabet.
func writings(p Position) (out []string) {
	for _, m := range p.Legal() {
		out = append(out, p.Written(m))
	}
	slices.Sort(out)
	return out
}

func sequences(p Position, depth int) (n int) {
	moves := p.Legal()
	if depth == 1 {
		return len(moves)
	}
	for _, m := range moves {
		n += sequences(p.After(m), depth-1)
	}
	return n
}

// FR-011: the published counts of sequences of moves; the last of each only with -long.
func TestTheCountsOfMoves(t *testing.T) {
	t.Parallel()
	for fen, counts := range map[string][]int{
		First.FEN(): {20, 400, 8902, 197281, 4865609},
		"r3k2r/p1ppqpb1/bn2pnp1/3PN3/1p2P3/2N2Q1p/PPPBBPPP/R3K2R w KQkq - 0 1":     {48, 2039, 97862, 4085603, 193690690},
		"8/2p5/3p4/KP5r/1R3p1k/8/4P1P1/8 w - - 0 1":                                {14, 191, 2812, 43238, 674624},
		"r3k2r/Pppp1ppp/1b3nbN/nP6/BBP1P3/q4N2/Pp1P2PP/R2Q1RK1 w kq - 0 1":         {6, 264, 9467, 422333, 15833292},
		"rnbq1k1r/pp1Pbppp/2p5/8/2B5/8/PPP1NnPP/RNBQK2R w KQ - 1 8":                {44, 1486, 62379, 2103487, 89941194},
		"r4rk1/1pp1qppp/p1np1n2/2b1p1B1/2B1P1b1/P1NP1N2/1PP1QPPP/R4RK1 w - - 0 10": {46, 2079, 89890, 3894594, 164075551},
	} {
		if !*long {
			counts = counts[:len(counts)-1]
		}
		p := position(t, fen)
		for i, want := range counts {
			if got := sequences(p, i+1); got != want {
				t.Errorf("%s: %d sequences of %d moves, want %d", fen, got, i+1, want)
			}
		}
	}
}

// FR-010.
func TestTheFirstPosition(t *testing.T) {
	t.Parallel()
	if got := First.FEN(); got != "rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR w KQkq - 0 1" {
		t.Errorf("the first position is %s", got)
	}
	a1, _ := ReadSquare("a1")
	h1, _ := ReadSquare("h1")
	if a1.Light() || !h1.Light() {
		t.Error("the corner at White's right hand is dark")
	}
	if First.At(h1) != Of(White, Rook) || First.King(Black).Name() != "e8" || First.Turn() != White || First.Number() != 1 || First.Quiet() != 0 {
		t.Error("the first position is read otherwise")
	}
	if White.Name()+Black.Name() != "WhiteBlack" || Knight.Name() != "knight" || Piece(0).Side() != Neither {
		t.Error("sides and pieces are named otherwise")
	}
	if got := Of(White, Pawn).Ahead(h1).Name(); got != "h2" || Of(Black, Pawn).Ahead(h1) != Nowhere {
		t.Error("pawns go another way")
	}
	if got := Of(White, Pawn).Steps(h1); len(got) != 1 || got[0].Name() != "g2" {
		t.Errorf("a pawn attacks %v", got)
	}
	if len(Of(White, Rook).Steps(a1)) != 0 || len(King.Lines(a1)) != 0 {
		t.Error("a rook steps or a king has lines")
	}
}

// FR-012: a pinned piece has no move; whatever is not legal leaves the position as it was.
func TestNothingElseIsAccepted(t *testing.T) {
	t.Parallel()
	p := position(t, "4r1k1/8/8/8/8/8/4N3/4K3 w - - 0 1")
	if got := writings(p); !slices.Equal(got, []string{"Kd1", "Kd2", "Kf1", "Kf2"}) {
		t.Errorf("the moves are %v", got)
	}
	e2, _ := ReadSquare("e2")
	g8, _ := ReadSquare("g8")
	if p.From(e2) != nil && len(p.From(e2)) > 0 || p.From(g8) != nil || p.From(Nowhere) != nil {
		t.Error("the pinned knight or the other side has a move")
	}
	for _, m := range []Move{{From: e2, To: g8}, {From: g8, To: e2}, {From: Nowhere, To: e2}, {From: e2, To: Squares}, {}} {
		if next, err := p.Play(m); !errors.Is(err, ErrIllegal) || next != p {
			t.Errorf("%+v is played: %v", m, err)
		}
	}
	m, err := p.Find("Kd1")
	if next, bad := p.Play(m); err != nil || bad != nil || next.Turn() != Black || p.Turn() != White {
		t.Errorf("Kd1 is refused: %v, %v", err, bad)
	}
	if _, err := p.Find("Nc3"); !errors.Is(err, ErrIllegal) {
		t.Errorf("Nc3 is found: %v", err)
	}
}

// FR-013.
func TestCastling(t *testing.T) {
	t.Parallel()
	for fen, want := range map[string][]string{
		"r3k2r/8/8/8/8/8/8/R3K2R w KQkq - 0 1":   {near, far},
		"r3k2r/8/8/8/8/8/8/R3K2R b KQkq - 0 1":   {near, far},
		"r3k2r/8/8/8/8/8/8/R3K2R w Kkq - 0 1":    {near},
		"4k3/8/8/8/8/5r2/8/R3K2R w KQ - 0 1":     {far},
		"1r2k3/8/8/8/8/8/8/R3K3 w Q - 0 1":       {far},
		"4r1k1/8/8/8/8/8/8/R3K2R w KQ - 0 1":     {},
		"4k3/8/8/8/8/8/8/RN1QK1NR w KQ - 0 1":    {},
		"r3k2r/8/8/8/8/6B1/8/4K3 b kq - 0 1":     {near, far}, // b8 is attacked, which the king does not cross
		"r3k2r/8/8/8/8/5B2/8/4K3 b kq - 0 1":     {near, far},
		"r3k2r/8/8/8/6B1/8/8/4K3 b kq - 0 1":     {near},
		"r3k2r/8/8/8/8/6B1/8/4K3 b - - 0 1":      {},
		"r3k2r/8/8/8/8/8/6p1/R3K2R w KQkq - 0 1": {far},
	} {
		castled := []string{}
		for _, w := range writings(position(t, fen)) {
			if strings.HasPrefix(w, near) {
				castled = append(castled, w)
			}
		}
		if !slices.Equal(castled, want) {
			t.Errorf("%s: %v, want %v", fen, castled, want)
		}
	}
	p := position(t, "r3k2r/8/8/8/8/8/8/R3K2R w KQkq - 0 1")
	if n := len(p.Legal()); n != 26 {
		t.Errorf("%d moves", n)
	}
	for moves, want := range map[string]string{
		"O-O":             "r3k2r/8/8/8/8/8/8/R4RK1 b kq - 1 1",
		"O-O-O":           "r3k2r/8/8/8/8/8/8/2KR3R b kq - 1 1",
		"O-O O-O-O":       "2kr3r/8/8/8/8/8/8/R4RK1 w - - 2 2",
		"Rxa8+":           "R3k2r/8/8/8/8/8/8/4K2R b Kk - 0 1",
		"Rg1 Rb8 Rh1 Ra8": "r3k2r/8/8/8/8/8/8/R3K2R w Qk - 4 3",
		"Ke2 Kd8 Ke1 Ke8": "r3k2r/8/8/8/8/8/8/R3K2R w - - 4 3",
	} {
		if got := after(t, p, moves).FEN(); got != want {
			t.Errorf("after %s: %s, want %s", moves, got, want)
		}
	}
}

// FR-014.
func TestTakingInPassing(t *testing.T) {
	t.Parallel()
	for fen, want := range map[string]string{
		"4k3/8/8/3pP3/8/8/8/4K3 w - d6 0 1":  "exd6",
		"4k3/8/8/3pP3/8/8/8/4K3 w - - 0 1":   "",
		"8/8/8/K2pP2r/8/8/8/7k w - d6 0 1":   "",
		"8/8/8/2k5/3Pp3/8/8/4K3 b - d3 0 1":  "exd3",
		"4k3/8/8/2PpP3/8/8/8/4K3 w - d6 0 1": "cxd6 exd6",
		"4k3/3p4/8/4P3/8/8/8/4K3 b - - 0 1":  "",
	} {
		p := position(t, fen)
		var took []string
		for _, m := range p.Legal() {
			if at := p.Takes(m); at != Nowhere && at != m.To {
				if next := p.After(m); next.At(at) != 0 || next.Quiet() != 0 {
					t.Errorf("%s: the pawn on %s is still there", fen, at.Name())
				}
				took = append(took, p.Written(m))
			}
		}
		slices.Sort(took)
		if got := strings.Join(took, " "); got != want {
			t.Errorf("%s: %q, want %q", fen, got, want)
		}
	}
	p := after(t, position(t, "4k3/3p4/8/4P3/8/8/8/4K3 b - - 0 1"), "d5")
	if got := p.Passing().Name(); got != "d6" {
		t.Errorf("the square behind the double step is %s", got)
	}
	if p = after(t, p, "Kd2 Ke7"); p.Passing() != Nowhere {
		t.Error("it can still be taken a move later")
	}
}

// FR-015.
func TestPromotion(t *testing.T) {
	t.Parallel()
	p := position(t, "1n5k/P7/8/8/8/8/8/K7 w - - 0 1")
	became := map[Kind]int{}
	for _, m := range p.Legal() {
		became[m.Becomes]++
	}
	if len(p.Legal()) != 11 || became[None] != 3 || became[Queen] != 2 || became[Rook] != 2 || became[Bishop] != 2 || became[Knight] != 2 {
		t.Errorf("%d moves, %v", len(p.Legal()), became)
	}
	p = position(t, "8/5P1k/5K2/8/8/8/8/8 w - - 0 1")
	if !after(t, p, "f8=Q").Stalemate() || after(t, p, "f8=R").Stalemate() {
		t.Error("f8=Q is stalemate and f8=R is not")
	}
	if got := after(t, p, "f8=N+").FEN(); got != "5N2/7k/5K2/8/8/8/8/8 b - - 0 1" {
		t.Errorf("a knight: %s", got)
	}
}

// FR-016 and FR-017.
func TestMateAndStalemate(t *testing.T) {
	t.Parallel()
	mated := after(t, First, "f3 e5 g4 Qh4#")
	if !mated.Mate() || mated.Stalemate() || !mated.Check() {
		t.Error("1. f3 e5 2. g4 Qh4 is mate")
	}
	if !position(t, "R5k1/5ppp/8/8/8/8/8/6K1 b - - 0 1").Mate() {
		t.Error("the rook on the last rank mates")
	}
	if p := position(t, "7k/5Q2/6K1/8/8/8/8/8 b - - 0 1"); !p.Stalemate() || p.Mate() || p.Check() {
		t.Error("the queen on f7 leaves no move")
	}
	if First.Mate() || First.Stalemate() || First.Check() {
		t.Error("the game is over before it began")
	}
}
