package kept

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"remarkablepro-common/application/gamedesk"
	tap "remarkablepro-common/application/gamedesk/sample"
	"remarkablepro-common/infrastructure/gamefiles"
	"remarkablepro-common/testkit"

	"inkgambit/internal/application"
	"inkgambit/internal/domain/gambit"
)

func seven() uint64 { return 7 }

// run is the app on files, which a test may end at any moment by opening another on them.
type run struct {
	t      *testing.T
	folder string
	clock  *testkit.Clock
	log    testkit.Log
	*application.Desk
}

func opened(t *testing.T, folder string) *run {
	r := &run{t: t, folder: folder, clock: testkit.NewClock()}
	r.killed()
	return r
}

func (r *run) killed() {
	deps, state := In(r.folder, r.clock.Now, seven, &r.log)
	r.Desk = application.Open(deps, state, "")
}

func (r *run) text() string { return strings.Join(r.Sit.Game().Texts(), " ") }

func (r *run) taps(of ...tap.Tap) {
	for _, a := range of {
		r.Do(a.Do, a.At)
		r.killed()
	}
}

// moves plays from one square to another, the app ended in between.
func (r *run) moves(names string) {
	r.t.Helper()
	for _, name := range []string{names[:2], names[2:]} {
		at, ok := gambit.ReadSquare(name)
		if !ok {
			r.t.Fatal(name)
		}
		r.clock.Pass(application.Settles)
		r.Do(application.Square, int(at))
	}
	r.killed()
	r.Do(gamedesk.Resume, 0)
}

const ten = 4 // the place of 10 + 5 among the clocks

// FR-125: whatever was done last is there after the app was ended at once, once and no more.
func TestSavedAfterEveryAction(t *testing.T) {
	t.Parallel()
	r := opened(t, t.TempDir())
	r.taps(tap.On(gamedesk.GoNew, 0), tap.On(application.SetClock, ten), tap.On(gamedesk.Start, 0))
	r.Do(gamedesk.Resume, 0)
	want := []string{}
	for _, m := range []string{"e2e4", "e7e5", "g1f3", "b8c6", "f1b5"} {
		want = append(want, m)
		if r.moves(m); r.Page() != gamedesk.Play || r.text() != strings.Join(want, " ") {
			t.Fatalf("page %v with %q, want %q", r.Page(), r.text(), want)
		}
	}
	r.Do(gamedesk.Resign, 0)
	r.Do(gamedesk.Yes, 0)
	said := r.Table().Said
	if r.killed(); r.text() != strings.Join(want, " ") || r.Table().Said != said || !strings.Contains(said, "resigned") {
		t.Errorf("%q says %q, before it said %q", r.text(), r.Table().Said, said)
	}
}

// copied is a folder that holds what a release kept.
func copied(t *testing.T, release string) string {
	t.Helper()
	to := t.TempDir()
	if err := os.CopyFS(to, os.DirFS(filepath.Join("testdata", release))); err != nil {
		t.Fatal(err)
	}
	return to
}

// What each release kept opens in this one: a mate, a draw that was offered and a game that goes on.
func TestFilesOfEveryRelease(t *testing.T) {
	t.Parallel()
	releases, err := os.ReadDir("testdata")
	if err != nil || len(releases) == 0 {
		t.Fatal(len(releases), err)
	}
	for _, release := range releases {
		r := opened(t, copied(t, release.Name()))
		if r.Page() != gamedesk.Play || r.text() != "e2e4 e7e5 g1f3" || r.Note() != "" {
			t.Errorf("%s opens at page %v with %q, saying %q", release.Name(), r.Page(), r.text(), r.Note())
		}
		if r.Do(gamedesk.GoHome, 0); r.Front().Games != "3 kept" {
			t.Errorf("%s has %s", release.Name(), r.Front().Games)
		}
	}
}

// FR-130 and FR-131: a file that is damaged, comes from a later version or tells of a game there cannot be is set aside, not lost.
func TestADamagedFile(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		file string
		harm func(string) string
	}{
		{gamefiles.StateFile, func(s string) string { return s[:min(100, len(s)-1)] }},
		{"games/3.json", func(s string) string { return s[:100] }},
		{"games/3.json", func(s string) string { return strings.Replace(s, `"Format":1`, `"Format":2`, 1) }},
		{"games/1.json", func(s string) string { return strings.Replace(s, `"f2f3"`, `"f2f5"`, 1) }},
		{"games/2.json", func(s string) string { return strings.Replace(s, `"Winner":-1`, `"Winner":0`, 1) }},
	} {
		folder := copied(t, "1.0.0")
		at := filepath.Join(folder, filepath.FromSlash(c.file))
		body, err := os.ReadFile(at)
		if err != nil {
			t.Fatal(err)
		}
		harmed := c.harm(string(body))
		if harmed == string(body) {
			t.Fatalf("%s was not harmed", c.file)
		}
		if err := os.WriteFile(at, []byte(harmed), 0o600); err != nil {
			t.Fatal(err)
		}
		if r := opened(t, folder); r.Page() != gamedesk.Front || r.Note() == "" {
			t.Errorf("%s: page %v, saying %q", c.file, r.Page(), r.Note())
		}
		beside, err := filepath.Glob(at + "*")
		kept := false
		for _, b := range beside {
			body, readErr := os.ReadFile(b)
			kept = kept || readErr == nil && string(body) == harmed
		}
		if err != nil || !kept {
			t.Errorf("%s was not kept: %q, %v", c.file, beside, err)
		}
	}
}

// NFR-LOG-001: no player's name reaches the log.
func TestTheLogNamesNobody(t *testing.T) {
	t.Parallel()
	folder := t.TempDir()
	r := opened(t, folder)
	if err := os.WriteFile(filepath.Join(folder, gamefiles.StateFile), []byte("{"), 0o600); err != nil {
		t.Fatal(err)
	}
	r.killed()
	if !r.log.Says("remembered") || r.log.Says("Player") {
		t.Error("the log does not say what happened, else it names a player")
	}
}
