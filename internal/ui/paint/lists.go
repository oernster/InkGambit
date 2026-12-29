package paint

import (
	"image"
	"strconv"

	"remarkablepro-common/application/gamedesk"
	"remarkablepro-common/domain/ink"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/gamepage"
	"remarkablepro-common/ui/gameroom"
	"remarkablepro-common/ui/theme"

	"inkgambit/internal/application"
	"inkgambit/internal/domain/gambit"
	"inkgambit/internal/ui/look"
)

// said is a line of typed words.
func said(s string) []ink.Words { return []ink.Words{gamedesk.Said(s)} }

// How many moves a page of them has, in columns of so many.
const (
	wideDown, wideColumns       = 11, 3
	uprightDown, uprightColumns = 15, 2
	wideMoves                   = wideDown * wideColumns
	uprightMoves                = uprightDown * uprightColumns
)

// moves is the page of the moves of a game (FR-055).
func (p *Painter) moves(g *page, v application.PairsView) {
	const (
		top, up, apart, less   = 240, 62, 30, 8
		number, white, px      = 16, 130, 42
		arrowW, arrowH, arrows = 140, 96, 140
		note, notePx           = 40, 34
	)
	g.Titled("Moves", v.Info, p.Mark)
	down, columns, step := uprightDown, uprightColumns, 104
	if g.Wide {
		down, columns, step = wideDown, wideColumns, 100
	}
	for i, r := range v.Rows {
		column := gamepage.Across(rect(margin, 0, g.W-2*margin, g.H), columns, i/down, apart)
		y := top + i%down*step
		box := rect(column.Min.X, y-up, column.Dx(), step-less)
		switch {
		case v.Last && i == len(v.Rows)-1:
			g.Panel(box, less, 7, theme.White, theme.Black)
		case i%2 == 1:
			g.Panel(box, less, 3, theme.White, theme.Line)
		}
		half := (column.Dx() - white) / 2
		g.Say(strconv.Itoa(r.Number)+".", box.Min.X+number, y, white-number, px, canvas.Sans, canvas.Start)
		g.Say(r.White, box.Min.X+white, y, half, px, canvas.SansBold, canvas.Start)
		g.Say(r.Black, box.Min.X+white+half, y, half, px, canvas.SansBold, canvas.Start)
	}
	foot := g.H - gamepage.Foot
	says := "White's move stands left, Black's right."
	if v.Last {
		says += " Framed: the last pair played."
	}
	if len(v.Rows) == 0 {
		says = "No move has been made yet."
	}
	g.Say(says, g.W/2, foot-note, g.W-2*(arrowW+2*margin), notePx, canvas.Sans, canvas.Middle)
	if v.Pages > 1 {
		g.Step(rect(margin, foot-arrows, arrowW, arrowH), -1, false, v.Page > 0, gamedesk.Turn, v.Page-1)
		g.Step(rect(g.W-margin-arrowW, foot-arrows, arrowW, arrowH), 1, false, v.Page < v.Pages-1, gamedesk.Turn, v.Page+1)
	}
	g.Along(p.Along(v.Tools...)...)
}

// setsTitle is what the page of sets and boards is called.
const setsTitle = "Sets and boards"

// middle is a position to show a set with.
const middle = "r1bqkbnr/1ppp1ppp/p1n5/1B2p3/4P3/5N2/PPPP1PPP/RNBQK2R w KQkq - 0 4"

// equipment is the page of sets and boards.
func (p *Painter) equipment(g *page, v application.EquipmentView, used application.Look) {
	const (
		wideCard, beside, wideCell, slimCell = 700, 496, 76, 52
		in, wideDown                         = 26, 28
		boards, slim, tall, wide             = 1000, 1606, 116, 36
		down                                 = 40
	)
	g.Titled(setsTitle, application.Name, p.Mark)
	var looks []gameroom.Look
	for _, l := range v.Sets {
		looks = append(looks, gameroom.Look{Name: l.Name, What: l.What})
	}
	of, _ := gambit.ReadFEN(middle) // a test draws it
	s := application.Shown{At: of, Last: [2]gambit.Square{gambit.Nowhere, gambit.Nowhere}, Check: gambit.Nowhere, Chosen: gambit.Nowhere}
	gameroom.Looks(g, looks, int(used), gameroom.Cards{Picture: wideCard, Beside: beside}, func(i int, r image.Rectangle) {
		cell := gameroom.Pick(g.Wide, wideCell, slimCell)
		size := cell * gambit.Files
		at := r.Min.Add(image.Pt(in, (r.Dy()-size)/2))
		if g.Wide {
			at = image.Pt((r.Min.X+r.Max.X-size)/2, r.Min.Y+wideDown)
		}
		p.art.Draw(g.Canvas, look.Placed{At: at, Cell: cell, Set: application.Look(i), Board: application.Board(i)}, s, nil, false)
	})
	w := g.W - 2*margin
	col := gameroom.Pick(g.Wide, (w-margin)/2, w)
	y := gameroom.Pick(g.Wide, boards, slim)
	low := chosen(g, rect(margin, y, col, tall), "Board", v.Boards, choicePx, application.SetBoard)
	x := gameroom.Pick(g.Wide, margin+col+margin, margin)
	chosen(g, rect(x, gameroom.Pick(g.Wide, y, low), col, gameroom.RowTall), "Figures and letters round the board", v.Letters, choicePx, application.SetBare)
	if g.Wide {
		g.Say("A set and a board can be chosen apart.", margin, low+down, w, wide, canvas.Sans, canvas.Start)
	}
	g.Along(p.Along(gamedesk.GoHome)...)
}

// lesson is a page of how to play.
func (p *Painter) lesson(g *page, d *application.Desk) {
	const round, left, down = 50, 48, 2 // the room the letters take of a drawing
	l, at, pages := d.Lesson()
	if l.Laws != nil {
		p.laws(g, l, at, pages)
		return
	}
	p.Lesson(g, gameroom.Lesson{Title: l.Title, Says: l.Says, Under: l.Under, Draw: func(g *page, r image.Rectangle) {
		b := look.Placed{At: r.Min.Add(image.Pt(left, down)), Cell: (r.Dx() - round) / gambit.Files, Set: p.set, Board: p.board}
		p.art.Draw(g.Canvas, b, l.Shown, l.Arrows, l.Low)
		p.around(g, b, false)
	}}, at, pages)
}

// laws is the page of where the app differs from the Laws (FR-008).
func (p *Painter) laws(g *page, l application.Lesson, at, pages int) {
	const (
		title, titlePx, top       = 226, 56, 330
		apart, namePx, px, step   = 60, 44, 38, 48
		down, after               = 56, 40
		wideArrows, uprightArrows = 1340, 1890
	)
	p.LessonHead(g, at, pages)
	w := g.W - 2*margin
	g.Say(l.Title, margin, title, w, titlePx, canvas.SerifBold, canvas.Start)
	col := gameroom.Pick(g.Wide, (w-apart)/2, w)
	x, y := margin, top
	for i, law := range l.Laws {
		if g.Wide && i == (len(l.Laws)+1)/2 {
			x, y = margin+col+apart, top
		}
		g.Say(law.Title, x, y, col, namePx, canvas.SansBold, canvas.Start)
		y = g.Tell(law.Says, x, y+down, col, px, step, 3, canvas.Sans, canvas.Start) + after
	}
	gameroom.Arrows(g, margin, gameroom.Pick(g.Wide, wideArrows, uprightArrows), w, at, pages)
}
