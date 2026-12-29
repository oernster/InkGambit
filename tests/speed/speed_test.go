// Package speed times the pages, the rules and the look at whether anybody can still win; it holds no checks.
package speed

import (
	"fmt"
	"image"
	"testing"

	"remarkablepro-common/domain/surface"
	"remarkablepro-common/infrastructure/qtfb"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"

	"inkgambit/internal/domain/gambit"
	"inkgambit/internal/domain/sheet"
	"inkgambit/internal/domain/winnable"
	"inkgambit/internal/ui/look"
	"inkgambit/internal/ui/paint"
	"inkgambit/internal/ui/shot"
)

var (
	size  = image.Pt(screens.ShortSide, screens.LongSide)
	panel = make([]byte, qtfb.Bytes(size))
	turns = map[surface.Layout]qtfb.Turn{surface.Portrait: qtfb.TurnNone, surface.Landscape: qtfb.TurnLeft}
)

func painters(b *testing.B) paint.Painters {
	b.Helper()
	fonts, err := canvas.NewFonts()
	if err != nil {
		b.Fatal(err)
	}
	art, err := look.New(fonts)
	if err != nil {
		b.Fatal(err)
	}
	return paint.New(fonts, art, screens.About{})
}

// NFR-SPEED-001: from a tap to the frame handed to AppLoad. "first" has nothing kept from a page before.
func BenchmarkPages(b *testing.B) {
	kept := painters(b)
	for _, s := range shot.All() {
		for l, turn := range turns {
			for name, fresh := range map[string]bool{"first": true, "again": false} {
				b.Run(fmt.Sprintf("%s/%s/%s", name, s.Name, l), func(b *testing.B) {
					for b.Loop() {
						by := kept
						if fresh {
							b.StopTimer()
							by = painters(b)
							b.StartTimer()
						}
						if err := qtfb.Pack(panel, s.Draw(by.For(l)).Frame, size, turn); err != nil {
							b.Fatal(err)
						}
					}
				})
			}
		}
	}
}

// middle are positions with much to move in.
var middle = map[string]string{
	"the first":    "",
	"many choices": "r3k2r/p1ppqpb1/bn2pnp1/3PN3/1p2P3/2N2Q1p/PPPBBPPP/R3K2R w KQkq - 0 1",
	"few pieces":   "8/2p5/3p4/KP5r/1R3p1k/8/4P1P1/8 w - - 0 1",
}

func position(b *testing.B, fen string) gambit.Position {
	b.Helper()
	if fen == "" {
		return gambit.First
	}
	p, err := gambit.ReadFEN(fen)
	if err != nil {
		b.Fatal(err)
	}
	return p
}

// NFR-SPEED-002: the legal moves of a position, then a game of 300 moves played from its first one.
func BenchmarkRules(b *testing.B) {
	for name, fen := range middle {
		p := position(b, fen)
		b.Run(name, func(b *testing.B) {
			for b.Loop() {
				p.Legal()
			}
		})
	}
	b.Run("a game of 300", func(b *testing.B) {
		const moves = 300
		for b.Loop() {
			g := sheet.New(gambit.First)
			for i := 0; i < 2*moves && !g.Over(); i++ {
				of := g.Position().Legal()
				next, err := g.Play(sheet.Action{Move: of[i%len(of)]})
				if err != nil {
					b.Fatal(err)
				}
				g = next
			}
		}
	})
}

// NFR-SPEED-003: whether anybody can still win, with either limit.
func BenchmarkWinnable(b *testing.B) {
	for name, limit := range map[string]int{"after a move": winnable.Short, "the longer look": winnable.Long} {
		for at, fen := range middle {
			p := position(b, fen)
			b.Run(name+"/"+at, func(b *testing.B) {
				for b.Loop() {
					winnable.Dead(p, limit, nil)
				}
			})
		}
	}
}
