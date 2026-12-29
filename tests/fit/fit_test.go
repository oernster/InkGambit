// Package fit lays out every page in both layouts and holds what a finger and an eye need of each.
package fit

import (
	"testing"

	"remarkablepro-common/testkit/deskkit"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/gameroom"
	"remarkablepro-common/ui/screens"

	"inkgambit"
	"inkgambit/internal/ui/look"
	"inkgambit/internal/ui/paint"
	"inkgambit/internal/ui/shot"
)

func painters(t *testing.T) paint.Painters {
	t.Helper()
	about, err := screens.NewAbout(inkgambit.Manifest, inkgambit.Logo)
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
	return paint.New(f, art, about)
}

// NFR-TOUCH-001 with the words cut short: every page as it is drawn.
func TestEveryPageFits(t *testing.T) {
	t.Parallel()
	deskkit.EveryPage(t, func() gameroom.Both[*paint.Painter] { return painters(t).Both }, shot.All)
}
