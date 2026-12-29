package uci

import (
	"errors"
	"os/exec"
	"slices"
	"strings"
	"testing"
	"time"

	"inkgambit/internal/application"
)

func never() bool { return false }
func yes() bool   { return true }

const within = 40 * time.Millisecond

func has(t *testing.T, heard []string, want ...string) {
	t.Helper()
	if !slices.Equal(heard, want) {
		t.Errorf("it heard\n%s\nand not\n%s", strings.Join(heard, "\n"), strings.Join(want, "\n"))
	}
}

// FR-095 and FR-108: how strong to play, one thread with 16 MB, then the whole game each time.
func TestWhatItIsTold(t *testing.T) {
	t.Parallel()
	e, heard, _ := standIn(t, "info depth 3 score cp 21 pv g1f3 b8c6/bestmove g1f3 ponder b8c6", "bestmove a7a8q")
	got, err := e.Move(application.Question{Moves: []string{"e2e4", "e7e5"}, Elo: 1600, Asks: 1, Within: within}, never)
	if err != nil || !slices.Equal(got, []application.Candidate{{Move: "g1f3", Value: 21}}) {
		t.Errorf("%v, %v", got, err)
	}
	if _, err := e.Move(application.Question{Moves: []string{"e2e4", "e7e5", "g1f3", "b8c6"}, Asks: 1, Within: within}, never); err != nil {
		t.Fatal(err)
	}
	const fen = "7k/P7/8/8/8/8/8/K7 w - - 0 1"
	if got, err := e.Move(application.Question{From: fen, Asks: 8, Within: within}, never); err != nil || len(got) != 1 || got[0].Move != "a7a8q" {
		t.Errorf("%v, %v", got, err)
	}
	has(t, heard(), ready, "uci", "setoption name Threads value 1", "setoption name Hash value 16",
		"setoption name MultiPV value 1", "setoption name UCI_LimitStrength value true", "setoption name UCI_Elo value 1600", "ucinewgame",
		"isready", "position startpos moves e2e4 e7e5", "go movetime 40",
		"setoption name MultiPV value 1", "setoption name UCI_LimitStrength value false",
		"isready", "position startpos moves e2e4 e7e5 g1f3 b8c6", "go movetime 40",
		"setoption name MultiPV value 8", "setoption name UCI_LimitStrength value false", "ucinewgame",
		"isready", "position fen "+fen, "go movetime 40")
}

// FR-096: the latest of each numbered line, with a mate worth more than all else; words of no meaning are passed over.
func TestStrangeWords(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct {
		says string
		asks int
		want []application.Candidate
	}{
		"several, the last look counting": {"info depth 1 multipv 1 score cp 5 pv a2a3/info depth 2 multipv 1 score cp 40 nodes 9 pv e2e4 e7e5/info depth 2 multipv 2 score cp -3 pv d2d4/bestmove e2e4", 8,
			[]application.Candidate{{Move: "e2e4", Value: 40}, {Move: "d2d4", Value: -3}}},
		"no more than asked for": {"info multipv 2 score cp 1 pv d2d4/info multipv 1 score cp 2 pv e2e4/info multipv 3 score cp 0 pv c2c4/bestmove e2e4", 2,
			[]application.Candidate{{Move: "e2e4", Value: 2}, {Move: "d2d4", Value: 1}}},
		"one move twice":           {"info multipv 1 score cp 9 pv e2e4/info multipv 2 score cp 4 pv e2e4/bestmove e2e4", 8, []application.Candidate{{Move: "e2e4", Value: 9}}},
		"weaker than its best":     {"info score cp 90 pv e2e4/bestmove h2h4", 1, []application.Candidate{{Move: "h2h4", Value: 90}}},
		"a mate":                   {"info score mate 3 pv d1h5/bestmove d1h5", 1, []application.Candidate{{Move: "d1h5", Value: won - 3}}},
		"a mate against it":        {"info score mate -2 pv g2g4/bestmove g2g4", 1, []application.Candidate{{Move: "g2g4", Value: 2 - won}}},
		"a value beyond any":       {"info score cp 9999999 pv e2e4/bestmove e2e4", 1, []application.Candidate{{Move: "e2e4", Value: won}}},
		"a bound":                  {"info score cp 10 pv e2e4/info score cp 700 lowerbound pv e2e4/bestmove e2e4", 1, []application.Candidate{{Move: "e2e4", Value: 10}}},
		"lines that are not whole": {"/info/info score/info score cp/info score cp x pv e2e4/info score dm 2 pv e2e4/info multipv x score cp 6 pv/info multipv 0 score cp 6 pv e2e4/info multipv 101 score cp 6 pv e2e4/info string score cp 5 pv e2e4/hello/bestmove/bestmove e2e4", 8, []application.Candidate{{Move: "e2e4"}}},
		"none":                     {"bestmove (none)", 1, []application.Candidate{{Move: "(none)"}}},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			e, _, _ := standIn(t, c.says)
			if got, err := e.Move(application.Question{Asks: c.asks, Within: within}, never); err != nil || !slices.Equal(got, c.want) {
				t.Errorf("%v, %v, want %v", got, err, c.want)
			}
		})
	}
}

// FR-098 and NFR-CANCEL-001: one that is halted or goes on past its time is told to stop and answers then.
func TestASearchHasAnEnd(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct {
		within time.Duration
		halted func() bool
	}{"halted": {time.Hour, yes}, "past its time": {time.Millisecond, never}} {
		e, heard, _ := standIn(t, thinks)
		got, err := e.Move(application.Question{Asks: 1, Within: c.within}, c.halted)
		if err != nil || len(got) != 1 || got[0].Move != "d2d4" {
			t.Errorf("%s: %v, %v", name, got, err)
		}
		if n := count(heard(), "stop"); n != 1 {
			t.Errorf("%s: told to stop %d times", name, n)
		}
	}
}

// FR-103: one that dies, hangs or answers nonsense is ended and started again when it is asked again.
func TestItDies(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct {
		says string
		want error
	}{dies: {dies, ErrEnded}, silent: {silent, ErrLate}, endless: {endless, ErrLate}, long: {long, ErrAnswer}} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			e, heard, log := standIn(t, c.says)
			for range 2 {
				if got, err := e.Move(application.Question{Asks: 1, Within: within}, yes); !errors.Is(err, c.want) {
					t.Errorf("%v, %v", got, err)
				}
				if e.runs != nil {
					t.Error("it still runs")
				}
			}
			if n := count(heard(), ready); n != 2 {
				t.Errorf("it was started %d times", n)
			}
			if name == dies && !log.Says(dying) {
				t.Error("its last words are not in the log")
			}
		})
	}
}

// FR-105: a program that is not there or cannot be made ready has words for the page.
func TestNoEngine(t *testing.T) {
	t.Parallel()
	_, _, log := standIn(t, "")
	e := New(func() (*exec.Cmd, error) { return exec.Command("no-such-program-here"), nil }, log)
	if _, err := e.Move(application.Question{}, never); !errors.As(err, new(application.Unready)) {
		t.Errorf("one that is not there: %v", err)
	}
	e = New(func() (*exec.Cmd, error) { return nil, application.Unready{Why: "no room"} }, log)
	if _, err := e.Move(application.Question{}, never); err == nil || err.Error() != "no room" {
		t.Errorf("one that is not ready: %v", err)
	}
	e.Close() // with nothing to end
}

// FR-109: one that is asked nothing for a while ends by itself, one that is asked again meanwhile goes on; Close ends
// it too.
func TestNoneIsLeftBehind(t *testing.T) {
	t.Parallel()
	const short = 400 * time.Millisecond
	e, heard, _ := standIn(t, "bestmove e2e4")
	e.idle = short
	q := application.Question{Asks: 1, Within: within}
	move := func() {
		t.Helper()
		if _, err := e.Move(q, never); err != nil {
			t.Fatal(err)
		}
	}
	move()
	e.rest(e.asked - 1) // a rest that comes too late for the question before
	move()
	if n := count(heard(), ready); n != 1 {
		t.Errorf("started %d times for two questions", n)
	}
	eventually(t, "it ends when it has nothing to do", func() bool { return count(heard(), gone) == 1 })
	move()
	e.Close()
	if n := count(heard(), gone); n != 2 {
		t.Errorf("%d ended", n)
	}
}

// FR-103: one that never says it is ready is given up.
func TestOneThatNeverGetsReady(t *testing.T) {
	t.Parallel()
	e, _, _ := standIn(t, mute)
	cmd, err := e.command()
	if err != nil {
		t.Fatal(err)
	}
	p, err := start(cmd)
	if err != nil {
		t.Fatal(err)
	}
	defer p.stop()
	if err := p.asks("uci", "uciok", within); !errors.Is(err, ErrLate) {
		t.Errorf("%v", err)
	}
}
