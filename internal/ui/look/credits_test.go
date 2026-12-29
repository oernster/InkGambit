package look

import (
	"strings"
	"testing"
)

// FR-003 and FR-105: the licence page names the engine and where its source is, only where there is one.
func TestWhoseTheEngineIs(t *testing.T) {
	t.Parallel()
	const own = "THE LICENCE\n\nIts text.\n"
	with := Licence(own, true)
	for _, want := range []string{player, "Stockfish developers", "unchanged", "sf_19.tar.gz", "releases", "nn-1a298aa575a0.nnue", own} {
		if !strings.Contains(with, want) {
			t.Errorf("the page lacks %q", want)
		}
	}
	if without := Licence(own, false); without != own {
		t.Errorf("without an engine it says %q", without)
	}
	if a, b := Credits(true)[0], Credits(false)[0]; a.Project != b.Project || a.Terms == b.Terms {
		t.Errorf("About says %v and %v", a, b)
	}
}
