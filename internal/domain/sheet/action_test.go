package sheet

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"inkgambit/internal/domain/gambit"
)

// Every action comes back from its text as it was.
func TestActionsInWriting(t *testing.T) {
	t.Parallel()
	for _, text := range []string{"e2e4", "e7e8q", "e2e4=", "e7e8n=-", "claim", "claim g1f3", "claim e7e8q", "agreed", "dead"} {
		if a, err := Read(text); err != nil || a.Text() != text {
			t.Errorf("%s is read as %s, %v", text, a.Text(), err)
		}
	}
	for _, text := range []string{"", "=", "=-", "e2e4-", "e2e4==", "e2e9", "claim ", "claim a1a1", "claim e2e4=", "claim  e2e4", "Agreed", "dead ", "e2e4=-=-", strings.Repeat("claim ", 1000)} {
		if a, err := Read(text); !errors.Is(err, ErrText) || a != (Action{}) || len(err.Error()) > 200 {
			t.Errorf("%.40q is read as %+v, %v", text, a, err)
		}
	}
}

// A game is made again from its texts alone.
func TestReplay(t *testing.T) {
	t.Parallel()
	for texts, how := range map[string]How{
		"":                       GoesOn,
		"e2e4 e7e5= g1f3=- b8c6": GoesOn,
		"f2f3 e7e5 g2g4 d8h4":    Mate,
		"e2e4 e7e5= agreed":      Agreed,
		"g1f3 dead":              DeadEnd,
		"g1f3 g8f6 f3g1 f6g8 g1f3 g8f6 f3g1 f6g8 claim": ThirdTime,
		"g1f3 g8f6 f3g1 f6g8 g1f3 g8f6 f3g1 claim_f6g8": ThirdTime,
	} {
		entries := strings.Fields(texts)
		for i := range entries {
			entries[i] = strings.ReplaceAll(entries[i], "_", " ")
		}
		g, err := Replay(gambit.First, entries)
		if got, _ := g.Ended(); err != nil || got != how || !slices.Equal(g.Texts(), entries) {
			t.Errorf("%s: %v, it ends by %d as %v", texts, err, got, g.Texts())
		}
		if g.First() != gambit.First {
			t.Error("it begins elsewhere")
		}
	}
	for texts, want := range map[string]struct {
		halves int
		err    error
		place  string
	}{
		"e2e4 e2e4":                {1, gambit.ErrIllegal, "entry 2"},
		"e2e4 nonsense e7e5":       {1, ErrText, "entry 2"},
		"claim":                    {0, ErrClaim, "entry 1"},
		"agreed":                   {0, ErrEarly, "entry 1"},
		"e2e4 dead e7e5":           {1, ErrOver, "entry 3"},
		"f2f3 e7e5 g2g4 d8h4 a2a3": {4, ErrOver, "entry 5"},
	} {
		g, err := Replay(gambit.First, strings.Fields(texts))
		if !errors.Is(err, want.err) || g.Len() != want.halves || !strings.HasPrefix(err.Error(), want.place) {
			t.Errorf("%s: %v after %d half-moves", texts, err, g.Len())
		}
	}
}

// FR-055.
func TestTheListOfMoves(t *testing.T) {
	t.Parallel()
	g := play(t, New(gambit.First), "e4 e5 Nf3")
	if got, want := g.Rows(), []Row{{1, "e4", "e5", 0}, {2, "Nf3", "", 2}}; !slices.Equal(got, want) {
		t.Errorf("the rows are %+v", got)
	}
	g = play(t, New(position(t, "4k3/3p4/8/4P3/8/8/8/4K3 b - - 0 7")), "d5 exd6 Kd7")
	if got, want := g.Rows(), []Row{{7, Waits, "d5", -1}, {8, "exd6", "Kd7", 1}}; !slices.Equal(got, want) {
		t.Errorf("where Black begins the rows are %+v", got)
	}
	if New(gambit.First).Rows() != nil {
		t.Error("a game without moves has rows")
	}
}

// FR-053.
func TestPiecesTaken(t *testing.T) {
	t.Parallel()
	g := play(t, New(gambit.First), "e4 d5 exd5 Qxd5")
	pawn := []gambit.Kind{gambit.Pawn}
	if !slices.Equal(g.Taken(gambit.White), pawn) || !slices.Equal(g.Taken(gambit.Black), pawn) {
		t.Errorf("White has %v, Black %v", g.Taken(gambit.White), g.Taken(gambit.Black))
	}
	if g.Back(2).Taken(gambit.White) != nil {
		t.Error("what was taken back is still taken")
	}
	g = play(t, New(position(t, "rn2k3/2P5/8/3pP3/8/8/8/4K3 w - d6 0 1")), "exd6 Kd7 cxb8=Q Kc6 Qxa8+")
	if got := g.Taken(gambit.White); !slices.Equal(got, []gambit.Kind{gambit.Rook, gambit.Knight, gambit.Pawn}) {
		t.Errorf("White has %v", got)
	}
}

// Text from a file is foreign: a game made of it never panics and never holds what the rules refuse.
func FuzzReplay(f *testing.F) {
	f.Add("e2e4 e7e5= agreed")
	f.Add("g1f3 g8f6 f3g1 f6g8 g1f3 g8f6 f3g1 f6g8 claim")
	f.Fuzz(func(t *testing.T, text string) {
		texts := strings.Split(text, " ")
		g, err := Replay(gambit.First, texts)
		if err == nil && !slices.Equal(g.Texts(), texts) {
			t.Errorf("%q comes back as %q", texts, g.Texts())
		}
	})
}

// NFR-SPEED-002 rests on this: a long game is replayed at once.
func BenchmarkReplay(b *testing.B) {
	var texts []string
	pieces := []string{"g1f3", "g8f6", "f3g1", "f6g8"}
	pawns := []string{"a2a3", "a7a6", "b2b3", "b7b6", "c2c3", "c7c6", "d2d3", "d7d6", "g2g3", "g7g6", "h2h3", "h7h6"}
	for i := 0; i < len(pawns); i += 2 {
		texts = append(append(texts, pieces...), pawns[i:i+2]...)
	}
	for b.Loop() {
		if _, err := Replay(gambit.First, texts); err != nil {
			b.Fatal(err)
		}
	}
	b.ReportMetric(float64(len(texts)), "halves/op")
}
