package paint

import (
	"image"

	"remarkablepro-common/ui/gameroom"

	"inkgambit/internal/application"
	"inkgambit/internal/domain/gambit"
	"inkgambit/internal/ui/look"
)

// The pictures over the names on the front page, each in a place of its own.

// newMark is all of the pieces in a row, White's then Black's.
func (p *Painter) newMark(g *page, r image.Rectangle) {
	const apart, widths = 58, 74 // hundredths of a piece from one to the next, tenths of one the row is wide
	kinds := []gambit.Kind{gambit.King, gambit.Queen, gambit.Rook, gambit.Bishop, gambit.Knight, gambit.Pawn}
	n := len(kinds)
	k := min(r.Dy(), r.Dx()*10/widths)
	step := k * apart / 100
	left := r.Min.X + (r.Dx()-k-step*(2*n-1))/2
	for i, kind := range kinds {
		y := r.Min.Y + (r.Dy()-k)/2
		p.piece(g, rect(left+i*step, y, k, k), gambit.White, kind)
		p.piece(g, rect(left+(2*n-1-i)*step, y, k, k), gambit.Black, kind)
	}
}

// ended are three positions to stand for the games kept: two that were won and an opening.
var ended = []string{
	"rnb1kbnr/pppp1ppp/8/4p3/6Pq/5P2/PPPPP2P/RNBQKBNR w KQkq - 1 3",
	"r1bqkb1r/pppp1Qpp/2n2n2/4p3/2B1P3/8/PPPP1PPP/RNB1K1NR b KQkq - 0 4",
	"rnbqkb1r/ppp2ppp/4pn2/3p4/2PP4/2N5/PP2PPPP/R1BQKBNR w KQkq - 2 4",
}

func (p *Painter) gamesMark(g *page, r image.Rectangle) {
	gameroom.InRow(r, len(ended), func(i int, at image.Rectangle) {
		of, _ := gambit.ReadFEN(ended[i]) // a test draws them all
		p.small(g, application.Shown{At: of, Chosen: gambit.Nowhere}, at.Min, at.Dx()/gambit.Files, false)
	})
}

func (p *Painter) playersMark(g *page, r image.Rectangle) {
	gameroom.PlayersMark(g, r, func(i int, at image.Rectangle) { p.king(g, gambit.Side(i))(at) })
}

// setsMark is four squares of each board with pieces of its set.
func (p *Painter) setsMark(g *page, r image.Rectangle) {
	on := []gambit.Piece{gambit.Of(gambit.White, gambit.Knight), gambit.Of(gambit.Black, gambit.Queen), gambit.Of(gambit.Black, gambit.King), gambit.Of(gambit.White, gambit.Rook)}
	gameroom.InRow(r, int(application.Looks), func(i int, at image.Rectangle) {
		k := at.Dx() / 2
		p.squares(g, image.Rectangle{Min: at.Min, Max: at.Min.Add(image.Pt(2*k, 2*k))}, application.Board(i), k)
		for j, piece := range on {
			p.art.Piece(g.Canvas, rect(at.Min.X+j%2*k, at.Min.Y+j/2*k, k, k), application.Look(i), piece, false)
		}
	})
}

// squares are some of a board with a thin line round them.
func (p *Painter) squares(g *page, r image.Rectangle, board application.Board, cell int) {
	const edge = 3
	p.art.Squares(g.Canvas, r, board, cell)
	look.Edge(g.Canvas, r, edge)
}

// howMark is a knight with the way it goes.
func (p *Painter) howMark(g *page, r image.Rectangle) {
	const across, wide, disc, edge = 3, 9, 14, 4
	const from, short, at = 1.9, .5, .42 // in squares
	q := min(r.Dy(), r.Dx()*72/100) / across
	box := rect(r.Min.X+(r.Dx()-across*q)/2, r.Min.Y+(r.Dy()-across*q)/2, across*q, across*q)
	p.squares(g, box, p.board, q)
	p.piece(g, rect(box.Min.X, box.Max.Y-q, q, q), gambit.White, gambit.Knight)
	x, y, u := float64(box.Min.X), float64(box.Min.Y), float64(q)
	look.Arrow(g.Canvas, [2]float64{x + u/2, y + from*u}, [2]float64{x + u + u/2, y + short*u}, wide)
	look.Disc(g.Canvas, x+u+u/2, y+at*u, disc, edge)
	look.Edge(g.Canvas, box, edge-1)
}
