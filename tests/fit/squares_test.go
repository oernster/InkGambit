package fit

import (
	"testing"

	"remarkablepro-common/application/gamedesk"
	"remarkablepro-common/domain/surface"
	"remarkablepro-common/ui/spots"

	"inkgambit/internal/application"
	"inkgambit/internal/application/sample"
	"inkgambit/internal/domain/gambit"
	"inkgambit/internal/ui/look"
)

func never(gamedesk.Act) bool { return false }

// FR-040 and FR-041: on both layouts, the board turned either way, each of the 64 squares is 190 px wide and answers
// in its middle and at its corners; h1 is at the right hand of White.
func TestEverySquareAnswers(t *testing.T) {
	t.Parallel()
	const inside = 5
	by := painters(t)
	k := sample.New()
	k.Chooses()
	for _, turned := range []bool{false, true} {
		for _, l := range []surface.Layout{surface.Landscape, surface.Portrait} {
			d := by.For(l).Page(k.Desk)
			at := map[gambit.Square]spots.Spot[gamedesk.Act]{}
			for _, s := range d.Spots {
				if s.Act == application.Square {
					at[gambit.Square(s.At)] = s
				}
			}
			if len(at) != gambit.Squares {
				t.Fatalf("%s: %d squares answer", l, len(at))
			}
			for s, spot := range at {
				if spot.Box.Dx() != look.Full || spot.Box.Dy() != look.Full {
					t.Errorf("%s: %s is %v", l, s.Name(), spot.Box)
				}
				in := spot.Box.Inset(inside)
				for _, p := range []struct{ x, y int }{{in.Min.X, in.Min.Y}, {in.Max.X, in.Max.Y}, {(in.Min.X + in.Max.X) / 2, (in.Min.Y + in.Max.Y) / 2}} {
					in.Min.X, in.Min.Y = p.x, p.y
					if hit, ok := spots.Hit(d.Spots, in.Min, never); !ok || hit.Act != application.Square || hit.At != int(s) {
						t.Errorf("%s: a tap at %v on %s is %+v", l, in.Min, s.Name(), hit)
					}
				}
			}
			a1, h1 := at[0].Box, at[gambit.Files-1].Box
			if right := a1.Min.X < h1.Min.X; right == turned || a1.Min.Y != h1.Min.Y || !gambit.Square(gambit.Files-1).Light() {
				t.Errorf("%s, turned %v: a1 at %v, h1 at %v", l, turned, a1, h1)
			}
		}
		k.Do(application.TurnBoard, 0)
	}
}
