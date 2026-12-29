package paint

import (
	"fmt"
	"image"

	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/gamepage"
	"remarkablepro-common/ui/gameroom"
	"remarkablepro-common/ui/theme"

	"inkgambit/internal/application"
	"inkgambit/internal/domain/gambit"
	"inkgambit/internal/ui/look"
)

// facing is the page of two people face to face (FR-050): what is Black's stands upside down.
func (p *Painter) facing(g *page, v application.Table, along []gameroom.Tool) {
	if g.Wide {
		p.facingWide(g, v, along)
		return
	}
	const (
		board, tall, near, far = 190, 150, 1770, 16
		line, linePx           = 1970, 34
		asks                   = 174 // the room a question takes, in place of the plate
	)
	p.game(g, v, image.Pt(uprightBoard.X, board))
	for i := range v.Plates {
		side := gambit.Side(i)
		if side == v.To && !v.Usual { // the plate has the room to say it
			v.Plates[i].Under = v.Said
		}
		r := rect(margin, gameroom.Pick(side == gambit.White, near, far), gameroom.Upright, tall)
		if side == v.To && asked(v) {
			r.Max.Y = r.Min.Y + asks
			if side == gambit.Black {
				r = r.Sub(image.Pt(0, r.Min.Y-far/2))
			}
			p.toward(g, r, side, func(g *page, r image.Rectangle) { p.asksUpright(g, r, v) })
			continue
		}
		p.toward(g, r, side, func(g *page, r image.Rectangle) {
			p.seat(g, r, v, side)
			if v.Usual || side != v.To {
				p.takenIn(g, r, v, i)
			}
		})
	}
	if !asked(v) || v.To == gambit.Black {
		g.Say(numbered(v)+" "+lastMarks, g.W/2, line, gameroom.Upright, linePx, canvas.Sans, canvas.Middle)
	}
	g.Along(along...)
}

// lastMarks tells the only mark there always is.
const lastMarks = "Yellow corners: the last move."

func numbered(v application.Table) string { return fmt.Sprintf("Move %d.", v.At.Number()) }

// asked reports whether the page waits for an answer to a question.
func asked(v application.Table) bool { return len(v.Buttons) > 0 || v.Pawn }

// facingWide has a plate for each at the right with room under it for what is said to its player.
func (p *Painter) facingWide(g *page, v application.Table, along []gameroom.Tool) {
	const (
		tall, far, near     = 160, 60, 780
		lower               = 1190 // where the near plate goes while something is asked
		apart               = 14
		foot, bars, barLeft = 1590, 1550, 50
	)
	p.game(g, v, wideBoard)
	at := gameroom.Pick(asked(v), lower, near)
	top := g.Grid(p.Left, foot, p.Room, along...)
	g.Bars(p.Left+p.Room-barLeft, bars)
	between := image.Rect(p.Left, far+tall+apart, p.Left+p.Room, at-apart)
	for i, y := range []int{at, far} {
		side := gambit.Side(i)
		p.toward(g, rect(p.Left, y, p.Room, tall), side, func(g *page, r image.Rectangle) { p.seat(g, r, v, side) })
		if asked(v) {
			continue
		}
		room := between
		if side == gambit.White {
			room = image.Rect(p.Left, y+tall+apart, p.Left+p.Room, top-apart)
		}
		p.toward(g, room, side, func(g *page, r image.Rectangle) { p.told(g, r, v, i) })
	}
	if asked(v) {
		p.toward(g, between, v.To, func(g *page, r image.Rectangle) { p.asksWide(g, r, v) })
	}
}

// told is what stands under a plate: what its player may do now and what each has taken.
func (p *Painter) told(g *page, r image.Rectangle, v application.Table, seat int) {
	const said, saidPx, key, step, most, small, up = 46, 38, 96, 38, 3, 58, 4
	if gambit.Side(seat) == v.To {
		says := v.Said
		if v.Usual {
			says = numbered(v) + " Tap a piece."
		}
		y := g.Tell(says, r.Min.X, r.Min.Y+said, r.Dx(), saidPx, saidPx+up+up, most, canvas.SansBold, canvas.Start)
		g.Tell(lastMarks, r.Min.X, y-saidPx-up-up+key-said, r.Dx(), gamepage.Label, step, most, canvas.Sans, canvas.Start)
	}
	p.row(g, image.Pt(r.Min.X, r.Max.Y-small), r.Dx(), small, gambit.Side(seat).Other(), v.Taken[seat])
}

// asksWide is a question with its answers under each other.
func (p *Painter) asksWide(g *page, r image.Rectangle, v application.Table) {
	const down, px, step, most, tall, next, buttonPx, choice = 46, 40, 50, 5, 100, 114, 40, 512
	y := g.Tell(v.Said, r.Min.X, r.Min.Y+down, r.Dx(), px, step, most, canvas.SansBold, canvas.Start) - down/2
	if v.Pawn {
		p.chooser(g, rect(r.Min.X, y, r.Dx(), choice), v.To)
		return
	}
	for i, b := range v.Buttons {
		g.Button(rect(r.Min.X, y+i*next, r.Dx(), tall), b.Label, b.Strong, buttonPx, b.Act, b.At)
	}
}

// asksUpright is a question over its answers side by side.
func (p *Painter) asksUpright(g *page, r image.Rectangle, v application.Table) {
	const down, px, buttons, apart, buttonPx = 44, 40, 66, 20, 40
	g.Fit(v.Said, (r.Min.X+r.Max.X)/2, r.Min.Y+down, r.Dx(), px, gamepage.Label, canvas.SansBold, theme.Black, canvas.Middle)
	row := rect(r.Min.X, r.Min.Y+buttons, r.Dx(), slimTall)
	if v.Pawn {
		p.chooser(g, row, v.To)
		return
	}
	for i, b := range v.Buttons {
		g.Button(gamepage.Across(row, len(v.Buttons), i, apart), b.Label, b.Strong, buttonPx, b.Act, b.At)
	}
}

// toward draws in r as the player of a side sees it who sits opposite the other.
func (p *Painter) toward(g *page, r image.Rectangle, side gambit.Side, draw func(g *page, r image.Rectangle)) {
	if side == gambit.White {
		draw(g, r)
		return
	}
	own := &page{W: r.Dx(), H: r.Dy(), Wide: g.Wide}
	own.Canvas = canvas.NewWhite(p.Fonts, r.Dx(), r.Dy())
	draw(own, own.Img.Rect)
	g.Picture(look.Turned(own.Img), r)
	for _, s := range own.Spots {
		g.Spot(image.Rectangle{Min: r.Max.Sub(s.Box.Max), Max: r.Max.Sub(s.Box.Min)}, s.Act, s.At)
	}
	g.Cut = append(g.Cut, own.Cut...)
}
