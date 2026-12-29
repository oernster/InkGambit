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

// Where the board of a game lies (REQUIREMENTS.md, section 2.6).
var (
	wideBoard    = image.Pt(70, 30)
	uprightBoard = image.Pt(60, 226)
)

// letterPx is the size of the figures and letters round a board.
const letterPx = 30

// table draws a game: the board as large as it goes with all else beside it, else over it and under it.
func (p *Painter) table(g *page, d *application.Desk) {
	v := d.Table()
	seat := func(g *page, r image.Rectangle, i int) {
		p.seat(g, r, v, gambit.Side(i))
	}
	if v.Covered {
		p.Paused(g, v.Table, seat)
		return
	}
	along := p.Along(v.Tools...)
	if v.Facing && !d.Sit.Game().Over() {
		p.facing(g, v, along)
		return
	}
	p.game(g, v, gameroom.Pick(g.Wide, wideBoard, uprightBoard))
	if g.Wide {
		from, to := p.Table(g, v.Table, seat, along)
		p.beside(g, v, from, to)
		return
	}
	for i := range v.Plates {
		if v.Club != "" && v.Plates[i].Under != gambit.Side(i).Name() {
			v.Plates[i].Under += ", " + v.Club
		}
	}
	if v.Upright.Said != "" {
		v.Said = v.Upright.Said
	}
	if v.Upright.Key != "" {
		v.Key = v.Upright.Key
	}
	v.Trying = false // its buttons go under the board like those of any other page
	stacked := p.crowded(g, along)
	if stacked {
		p.Table(g, v.Table, seat, nil)
		p.stack(g, along)
	} else {
		p.Table(g, v.Table, seat, along)
	}
	for i := range v.Plates {
		p.takenIn(g, uprightPlate(i), v, i)
	}
	if v.Pawn {
		p.chooser(g, rect(margin, underBoard, gameroom.Upright, slimTall), v.At.Turn())
	}
}

// game draws the board at its full size, each square of which answers while the board is live.
func (p *Painter) game(g *page, v application.Table, at image.Point) {
	b := look.Placed{At: at, Cell: look.Full, Set: p.set, Board: p.board, Over: v.Facing}
	p.art.Draw(g.Canvas, b, v.Shown, nil, false)
	if p.letters {
		p.around(g, b, v.Flip)
	}
	if v.Live {
		for s := range gambit.Square(gambit.Squares) {
			g.Spot(b.Square(s, v.Flip), application.Square, int(s))
		}
	}
}

// around puts the letters under a board and the figures at its left.
func (p *Painter) around(g *page, b look.Placed, flip bool) {
	const under, left, down = 36, 26, 11
	for i := range gambit.Files {
		file, rank := i, gambit.Files-i
		if flip {
			file, rank = gambit.Files-1-i, i+1
		}
		mid := b.Cell*i + b.Cell/2
		g.StyledText(gambit.At(file, 0).Name()[:1], b.At.X+mid, b.At.Y+b.Cell*gambit.Files+under, letterPx, canvas.SansBold, theme.Black, canvas.Middle)
		g.StyledText(strconv.Itoa(rank), b.At.X-left, b.At.Y+mid+down, letterPx, canvas.SansBold, theme.Black, canvas.Middle)
	}
}

// beside fills what is left of the column: what the pawn may become, else what each side has taken and the moves.
func (p *Painter) beside(g *page, v application.Table, from, to int) {
	const (
		down, up            = 4, 20
		step, words, across = 62, 38, 170
		small, over         = 58, 4
		rowStep, first, gap = 46, 52, 14
		black, white, px    = 270, 80, 34
	)
	if v.Pawn {
		const closer, tall = 12, 512
		p.chooser(g, rect(p.Left, from-closer, p.Room, tall), v.At.Turn())
		from += tall
	}
	y, low := from+down, to-up
	for i, of := range v.Taken {
		if len(of) > 0 && y+step <= low {
			g.Say(gambit.Side(i).Name()+" has", p.Left, y+words, across, gamepage.Label, canvas.Sans, canvas.Start)
			p.row(g, image.Pt(p.Left+across, y-over), p.Room-across, small, gambit.Side(i).Other(), of)
			y += step
		}
	}
	room := (low - y - gap) / rowStep
	if len(v.Rows) == 0 || room < 2 {
		return
	}
	g.Rule(p.Left, p.Left+p.Room, y+down+down, 3, theme.Line)
	for i, r := range v.Rows[max(0, len(v.Rows)-room):] {
		line := y + first + i*rowStep
		g.Say(strconv.Itoa(r.Number)+".", p.Left, line, white, px, canvas.Sans, canvas.Start)
		g.Say(r.White, p.Left+white, line, black-white, px, canvas.Sans, canvas.Start)
		g.Say(r.Black, p.Left+black, line, p.Room-black, px, canvas.Sans, canvas.Start)
	}
}

// row draws small pieces one over the other as far as the room asks for it.
func (p *Painter) row(g *page, at image.Point, room, k int, side gambit.Side, of []gambit.Kind) {
	const apart = 56 // hundredths of a piece from one to the next
	step := k * apart / 100
	if n := len(of) - 1; n > 0 {
		step = min(step, (room-k)/n)
	}
	for i, kind := range of {
		p.piece(g, rect(at.X+i*step, at.Y, k, k), side, kind)
	}
}

// The plates of a page upright, with what is written under a name.
const (
	plateTop, plateW, plateH, plateStep = 14, 762, 136, 778
	underPx                             = 34
)

func uprightPlate(i int) image.Rectangle {
	return rect(margin+i*plateStep, plateTop, plateW, plateH)
}

// takenIn puts what a side has taken beside the words under its name.
func (p *Painter) takenIn(g *page, plate image.Rectangle, v application.Table, seat int) {
	const words, beside, right, down, k = 130, 24, 180, 74, 56
	x := plate.Min.X + words + g.StyledWidth(v.Plates[seat].Under, underPx, canvas.Sans) + beside
	p.row(g, image.Pt(x, plate.Min.Y+down), plate.Max.X-right-x, k, gambit.Side(seat).Other(), v.Taken[seat])
}

// Sizes of what is under a board upright.
const underBoard, slimTall = 1888, 104

// chooser are the pieces a pawn may become with the way back.
func (p *Painter) chooser(g *page, r image.Rectangle, side gambit.Side) {
	const px = 36
	if r.Dy() == slimTall {
		const leave, apart, in, small, words, down = 300, 14, 6, 98, 108, 66
		for i, k := range gambit.Promotions {
			at := gamepage.Across(image.Rect(r.Min.X, r.Min.Y, r.Max.X-leave-apart, r.Max.Y), len(gambit.Promotions), i, apart)
			g.Box(at, 4)
			g.Spot(at, application.Becomes, i)
			p.piece(g, rect(at.Min.X+in, at.Min.Y+(slimTall-small)/2, small, small), side, k)
			g.Say(named(k), at.Min.X+words, at.Min.Y+down, at.Dx()-words, px, canvas.SansBold, canvas.Start)
		}
		g.Button(image.Rect(r.Max.X-leave, r.Min.Y, r.Max.X, r.Max.Y), "Leave it", false, px+2, application.LeavePawn, 0)
		return
	}
	const tall, step, large, words, back, backTall, columns, backPx = 192, 206, 140, 176, 414, 98, 2, 40
	for i, k := range gambit.Promotions {
		at := gamepage.Across(rect(r.Min.X, r.Min.Y+i/columns*step, r.Dx(), tall), columns, i%columns, step-tall+2)
		g.Box(at, 4)
		g.Spot(at, application.Becomes, i)
		m := (at.Min.X + at.Max.X) / 2
		p.piece(g, rect(m-large/2, at.Min.Y+2, large, large), side, k)
		g.Say(named(k), m, at.Min.Y+words, at.Dx(), px, canvas.SansBold, canvas.Middle)
	}
	g.Button(rect(r.Min.X, r.Min.Y+back, r.Dx(), backTall), "Leave the pawn", false, backPx, application.LeavePawn, 0)
}

// Sizes of the tools at the foot of a page.
const (
	toolPx, toolSign = 40, 84 // a name with the room its sign takes
	toolApart        = 10
	menuRoom         = 196 // at the right, for the corner that opens the menu
)

// crowded reports whether tools stand better each with its sign over its name.
func (p *Painter) crowded(g *page, along []gameroom.Tool) bool {
	const many = 6 // always stand so
	if len(along) >= many {
		return true
	}
	room := g.W - menuRoom
	for _, t := range along {
		room -= toolSign + toolApart + g.StyledWidth(t.Label, toolPx, canvas.Sans)
	}
	return room < 0
}

// stack draws tools along the foot of the page, each sign over its name.
func (p *Painter) stack(g *page, along []gameroom.Tool) {
	const right, in, air, sign, word, px = 140, 4, 10, 50, 126, 38
	foot := rect(margin, g.H-gamepage.Foot, g.W-margin-right, gamepage.Foot)
	for i, t := range along {
		at := gamepage.Across(foot, len(along), i, 0)
		m := (at.Min.X + at.Max.X) / 2
		g.Draw(t.Sign, m, at.Min.Y+sign, theme.Black)
		g.Say(t.Label, m, at.Min.Y+word, at.Dx(), px, canvas.Sans, canvas.Middle)
		g.Spot(image.Rect(at.Min.X+in, at.Min.Y+air, at.Max.X-in, at.Max.Y-air), t.Act, 0)
	}
}

// front is the first page: the game to go on with, else a new one, beside the ways to the others.
func (p *Painter) front(g *page, v gamedesk.FrontView[application.Set]) {
	act := gamedesk.GoNew
	if v.Open != nil {
		act = gamedesk.GoOn
	}
	r := p.Front(g, act, gameroom.Tiles(v,
		gameroom.Tile{Under: "two people or the computer", Mark: p.newMark}, gameroom.Tile{Mark: p.gamesMark}, gameroom.Tile{Mark: p.playersMark},
		gameroom.Tile{Name: setsTitle, Under: "3 sets, 3 boards", Mark: p.setsMark},
		gameroom.Tile{Under: strconv.Itoa(application.Lessons) + " short pages", Mark: p.howMark}))
	shows := func(s application.Shown) func(image.Rectangle) {
		return func(r image.Rectangle) {
			cell := min(r.Dx(), r.Dy()) / gambit.Files
			p.small(g, s, r.Min.Add(r.Size().Sub(image.Pt(cell, cell).Mul(gambit.Files)).Div(2)), cell, true)
		}
	}
	if v.Open == nil {
		gameroom.Panel(g, r, "New game", shows(application.Small(application.Game{})), said("Two people or the computer"))
		return
	}
	lines := [][]ink.Words{v.Open.Who, said(v.Turn[0] + ", " + v.Turn[1]), said(v.Turn[2])}
	if v.More != "" {
		lines = append(lines, said(v.More))
	}
	gameroom.Panel(g, r, "Continue", shows(application.Small(v.Open.Game)), lines...)
}

// seat draws a player's plate with their king.
func (p *Painter) seat(g *page, r image.Rectangle, v application.Table, side gambit.Side) {
	g.Seat(r, gameroom.Plate(v.Plates[side]), p.king(g, side))
}
