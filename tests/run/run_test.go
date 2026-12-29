// Package run has the whole app run on a screen a test taps.
package run

import (
	"testing"
	"time"

	"remarkablepro-common/application/gamedesk"
	"remarkablepro-common/testkit/deskkit"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"

	"inkgambit"
	"inkgambit/internal/application"
	"inkgambit/internal/application/sample"
	"inkgambit/internal/domain/gambit"
	"inkgambit/internal/ui/look"
	"inkgambit/internal/ui/paint"
)

// answers is an engine with one answer to everything.
type answers string

func (a answers) Move(application.Question, func() bool) ([]application.Candidate, error) {
	return []application.Candidate{{Move: string(a)}}, nil
}
func (answers) Close() {}

func starts(t *testing.T, k *sample.Kit, engine application.Engine) *deskkit.Rig {
	t.Helper()
	files := screens.Files{Manifest: inkgambit.Manifest, Logo: inkgambit.Logo, Subtitle: "s", Version: "1", Licence: "one line\n", Address: "a"}
	info, err := screens.NewInfo(files)
	if err != nil {
		t.Fatal(err)
	}
	f, err := canvas.NewFonts()
	if err != nil {
		t.Fatal(err)
	}
	art, err := look.New(f)
	if err != nil {
		t.Fatal(err)
	}
	return deskkit.Runs(t, paint.New(f, art, info.About).App(k.Desk, application.NewThinker(engine, time.Now).Think), files, func() (string, int) {
		v := k.Table()
		return v.Said, len(k.Sit.Game().Moves)
	})
}

func square(t *testing.T, name string) int {
	t.Helper()
	at, ok := gambit.ReadSquare(name)
	if !ok {
		t.Fatal(name)
	}
	return int(at)
}

// FR-111: a move with its two taps, which shows only what changed, then the computer's own.
func TestAMoveIsAnswered(t *testing.T) {
	t.Parallel()
	k := sample.New()
	k.Chooses(sample.Against(1)...)
	k.Passes(application.Settles)
	r := starts(t, k, answers("e7e5"))
	r.Taps(application.Square, square(t, "e2"))
	r.Sees("the chosen piece", func(s deskkit.Seen) bool { return len(s.Parts) > 0 })
	r.Taps(application.Square, square(t, "e4"))
	s := r.Sees("both moves", func(s deskkit.Seen) bool { return s.Moves == 2 })
	if s.Whole != 1 {
		t.Errorf("%d whole frames for two moves", s.Whole)
	}
}

// FR-104: an engine that names no legal move leaves the game as it is and says so.
func TestAnEngineThatFails(t *testing.T) {
	t.Parallel()
	k := sample.New()
	k.Chooses(sample.Against(1)...)
	k.Passes(application.Settles)
	r := starts(t, k, answers("e2e5"))
	r.Taps(application.Square, square(t, "e2"))
	r.Sees("the chosen piece", func(s deskkit.Seen) bool { return len(s.Parts) > 0 })
	r.Taps(application.Square, square(t, "e4"))
	r.Box(gamedesk.TryAgain, 0)
	if s := r.Panel.Now(); s.Moves != 1 {
		t.Errorf("%d moves", s.Moves)
	}
}
