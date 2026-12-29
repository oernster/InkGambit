package gambit

import (
	"errors"
	"strings"
	"testing"
)

// FR-161: a position in writing comes back as it went in.
func TestPositionsInWriting(t *testing.T) {
	t.Parallel()
	for _, fen := range []string{
		"r3k2r/p1ppqpb1/bn2pnp1/3PN3/1p2P3/2N2Q1p/PPPBBPPP/R3K2R w KQkq - 0 1",
		"8/2p5/3p4/KP5r/1R3p1k/8/4P1P1/8 w - - 0 1",
		"r3k2r/Pppp1ppp/1b3nbN/nP6/BBP1P3/q4N2/Pp1P2PP/R2Q1RK1 w kq - 0 1",
		"rnbq1k1r/pp1Pbppp/2p5/8/2B5/8/PPP1NnPP/RNBQK2R w KQ - 1 8",
		"r4rk1/1pp1qppp/p1np1n2/2b1p1B1/2B1P1b1/P1NP1N2/1PP1QPPP/R4RK1 w - - 0 10",
		"7k/8/6K1/8/8/8/R7/8 w - - 149 120",
		"rnbqkbnr/pppppppp/8/8/4P3/8/PPPP1PPP/RNBQKBNR b KQkq e3 0 1",
	} {
		if p := position(t, fen); p.FEN() != fen {
			t.Errorf("%s comes back as %s", fen, p.FEN())
		}
	}
	if got := after(t, First, "e4 e5 Nf3 Nc6 Bb5 a6").FEN(); got != "r1bqkbnr/1ppp1ppp/p1n5/1B2p3/4P3/5N2/PPPP1PPP/RNBQK2R w KQkq - 0 4" {
		t.Errorf("after 3... a6: %s", got) // FR-117
	}
}

// FR-156: each fault by its own name; a text that is no FEN is refused, whatever it holds.
func TestPositionsRefused(t *testing.T) {
	t.Parallel()
	for fen, want := range map[string]error{
		"8/8/8/8/8/8/8/K7 w - - 0 1":                                   ErrKings,
		"kk6/8/8/8/8/8/8/K7 w - - 0 1":                                 ErrKings,
		"P3k3/8/8/8/8/8/8/4K3 w - - 0 1":                               ErrPawns,
		"4k3/8/8/8/8/8/8/p3K3 w - - 0 1":                               ErrPawns,
		"4k3/8/8/8/8/P7/PPPPPPPP/4K3 w - - 0 1":                        ErrMany,
		"4k3/8/8/8/NNNNNNNN/8/NNNNNNNN/4K3 w - - 0 1":                  ErrMany,
		"8/8/8/3b4/8/6k1/5B2/6K1 w - - 0 1":                            ErrLeft,
		"4k3/8/8/8/8/8/8/4K3 w K - 0 1":                                ErrCastle,
		"r3k3/8/8/8/8/8/8/4K3 w k - 0 1":                               ErrCastle,
		"r2k4/8/8/8/8/8/8/4K3 w q - 0 1":                               ErrCastle,
		"4k3/8/8/8/8/8/8/4K3 w - e6 0 1":                               ErrPassing,
		"4k3/8/8/4p3/8/8/8/4K3 b - e6 0 1":                             ErrPassing,
		"4k3/8/8/4p3/8/8/8/4K3 w - e6 1 1":                             ErrPassing,
		"4k3/4n3/8/4p3/8/8/8/4K3 w - e6 0 1":                           ErrPassing,
		"4k3/8/4n3/4p3/8/8/8/4K3 w - e6 0 1":                           ErrPassing,
		"4k3/8/8/4p3/8/8/8/4K3 w - e5 0 1":                             ErrPassing,
		"4k3/8/8/4p3/8/2b5/8/4K3 w - e6 0 1":                           ErrPassing, // in check before the step
		"":                                                             ErrWriting,
		"rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR w KQkq -":         ErrWriting,
		"rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR w KQkq - 0 1 ":    ErrWriting,
		"rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR x KQkq - 0 1":     ErrWriting,
		"rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR w QKkq - 0 1":     ErrWriting,
		"rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR w  - 0 1":         ErrWriting,
		"rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR w KQkq z9 0 1":    ErrWriting,
		"rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR w KQkq - 00 1":    ErrWriting,
		"rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR w KQkq - +0 1":    ErrWriting,
		"rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR w KQkq - x 1":     ErrWriting,
		"rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR w KQkq - -1 1":    ErrWriting,
		"rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR w KQkq - 0 0":     ErrWriting,
		"rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR w KQkq - 10000 1": ErrWriting,
		"rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR w KQkq - 0 10000": ErrWriting,
		"rnbqkbnr/pppppppp/44/8/8/8/PPPPPPPP/RNBQKBNR w KQkq - 0 1":    ErrWriting,
		"rnbqkbnr/pppppppp/9/8/8/8/PPPPPPPP/RNBQKBNR w KQkq - 0 1":     ErrWriting,
		"rnbqkbnr/pppppppp/7/8/8/8/PPPPPPPP/RNBQKBNR w KQkq - 0 1":     ErrWriting,
		"rnbqkbnr/ppppxppp/8/8/8/8/PPPPPPPP/RNBQKBNR w KQkq - 0 1":     ErrWriting,
		"rnbqkbnrr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR w KQkq - 0 1":    ErrWriting,
		"8/rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR w KQkq - 0 1":   ErrWriting,
		"rnbqkbnr/pppppppp/8/8/8/PPPPPPPP/RNBQKBNR w KQkq - 0 1":       ErrWriting,
		strings.Repeat("8", 1000):                                      ErrWriting,
		"/////// w - - 0 1":                                            ErrWriting,
		"rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR\x00 w KQkq - 0 1": ErrWriting,
	} {
		if p, err := ReadFEN(fen); !errors.Is(err, want) || p != (Position{}) {
			t.Errorf("%.80q: %v, want %v", fen, err, want)
		}
	}
}

// A position made of its pieces keeps to the same rules.
func TestPlacingPieces(t *testing.T) {
	t.Parallel()
	men := map[Square]Piece{At(4, 0): Of(White, King), At(4, 7): Of(Black, King), At(0, 3): Of(Black, Queen)}
	p, err := Place(Black, men)
	if got := p.FEN(); err != nil || got != "4k3/8/8/8/q7/8/8/4K3 b - - 0 1" {
		t.Errorf("placed: %s, %v", got, err)
	}
	if _, err := Place(Black, map[Square]Piece{0: Of(White, King)}); !errors.Is(err, ErrKings) {
		t.Errorf("without a black king: %v", err)
	}
}

// Text from a file is foreign: whatever it is, it is refused or comes back as it was.
func FuzzReadFEN(f *testing.F) {
	f.Add(First.FEN())
	f.Add("4k3/8/8/3pP3/8/8/8/4K3 w - d6 0 1")
	f.Fuzz(func(t *testing.T, text string) {
		p, err := ReadFEN(text)
		if err != nil {
			return
		}
		if p.FEN() != text {
			t.Errorf("%q comes back as %q", text, p.FEN())
		}
		for _, m := range p.Legal() {
			if next := p.After(m); next.Attacked(next.King(p.Turn()), next.Turn()) {
				t.Errorf("%q: %s leaves the king in check", text, m.Text())
			}
		}
	})
}
