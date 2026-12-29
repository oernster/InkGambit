package gambit

import (
	_ "embed" // the games below
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"
)

// FR-054.
func TestTellingLikePiecesApart(t *testing.T) {
	t.Parallel()
	for fen, want := range map[string]string{
		"4k3/8/8/8/8/2N5/8/4K1N1 w - - 0 1":                    "Nce2 Nge2",
		"4k3/8/8/R7/8/8/8/R3K3 w - - 0 1":                      "R1a3 R5a3",
		"6k1/8/8/8/4Q2Q/8/8/K6Q w - - 0 1":                     "Qh4e1 Qee1 Q1e1",
		"4k3/8/8/8/8/2N5/8/4K1N1 w - - 1 1":                    "Nf3 Kd1",
		"4k3/8/8/8/1b6/2N5/8/4K1N1 w - - 0 1":                  "Ne2", // the other knight is pinned
		"3qk3/2P5/8/8/8/8/8/4K3 w - - 0 1":                     "cxd8=Q+ c8=N",
		"6k1/5ppp/8/8/8/8/8/R3K3 w Q - 0 1":                    "Ra8# O-O-O",
		"5k2/8/8/8/8/8/8/4K2R w K - 0 1":                       "O-O+",
		"4k3/8/8/3pP3/8/8/8/4K3 w - d6 0 1":                    "exd6 e6",
		"r1bqkbnr/pppp1ppp/2n5/1B2p3/4P3/5N2/8/4K3 w kq - 0 1": "Bxc6 Nxe5",
	} {
		p := position(t, fen)
		for _, w := range strings.Fields(want) {
			m, err := p.Find(w)
			if err != nil {
				t.Errorf("%s: %v among %v", fen, err, writings(p))
			}
			if again, err := ReadMove(m.Text()); err != nil || again != m {
				t.Errorf("%s is read back as %+v, %v", m.Text(), again, err)
			}
		}
	}
}

// The notation of engines.
func TestMovesOfAnEngine(t *testing.T) {
	t.Parallel()
	for _, text := range []string{"e2e4", "e7e8q", "a2a1n", "e1g1", "h7h8r", "b7a8b"} {
		if m, err := ReadMove(text); err != nil || m.Text() != text {
			t.Errorf("%s is read as %s, %v", text, m.Text(), err)
		}
	}
	for _, text := range []string{"", "e2", "e2e9", "i2e4", "e7e8k", "e7e8Q", "e7e8p", "e2e4qq", "(none)", "0000", "é2e4"} {
		if m, err := ReadMove(text); !errors.Is(err, ErrIllegal) || m != (Move{}) {
			t.Errorf("%q is read as %+v, %v", text, m, err)
		}
	}
}

// games are twelve games played at random by python-chess 1.11.2: before each move the position, how many
// legal moves it has, a check of their writings and the move, in both notations. The last line of a game has no move.
//
//go:embed testdata/games.txt
var games string

// FR-011 and FR-054, move by move against rules written by others.
func TestTheSameAsOtherRules(t *testing.T) {
	t.Parallel()
	next, seen := "", 0
	for line := range strings.Lines(games) {
		f := strings.Split(strings.TrimSpace(line), "|")
		if next != "" && f[0] != next {
			t.Fatalf("the position is %s, want %s", next, f[0])
		}
		p := position(t, f[0])
		all := writings(p)
		if got := fmt.Sprint(len(all), " ", sum(all)); got != f[1] {
			t.Fatalf("%s: moves are %s, want %s: %v", f[0], got, f[1], all)
		}
		seen++
		if next = ""; len(f) == 2 {
			continue
		}
		m, err := ReadMove(f[2])
		if err != nil || p.Written(m) != f[3] {
			t.Fatalf("%s: %s is written %s, want %s", f[0], f[2], p.Written(m), f[3])
		}
		next = p.After(m).FEN()
	}
	if seen < 1000 {
		t.Errorf("only %d positions", seen)
	}
}

// sum is a check of the writings of moves: the bytes of all of them one after another as a figure to a base.
func sum(all []string) (n uint32) {
	const base = 31
	for _, b := range []byte(strings.Join(all, " ")) {
		n = n*base + uint32(b)
	}
	return n
}

// FR-010, FR-018: a position packed is the bare one again.
func TestPacking(t *testing.T) {
	t.Parallel()
	for _, fen := range []string{
		First.FEN(), "4k3/8/8/3pP3/8/8/8/4K3 w - d6 0 1", "8/8/8/K2pP2r/8/8/8/7k w - d6 0 1", "r3k2r/8/8/8/8/8/8/R3K2R b Kq - 7 9",
	} {
		p := position(t, fen)
		if got := p.Pack().Unpack(); got != p.Bare() {
			t.Errorf("%s comes back as %s", fen, got.FEN())
		}
	}
	one, other := after(t, First, "Nf3 Nf6 d4 d5"), after(t, First, "d4 d5 Nf3 Nf6")
	if one == other || one.Bare() != other.Bare() || one.Pack() != other.Pack() {
		t.Error("one position by two ways is two")
	}
	if !slices.Contains(writings(position(t, "8/8/8/2k5/3Pp3/8/8/4K3 b - d3 0 1")), "exd3") {
		t.Error("the check is not taken away in passing")
	}
}
