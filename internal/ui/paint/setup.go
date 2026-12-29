package paint

import (
	"image"

	"remarkablepro-common/application/gamedesk"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/gamepage"
	"remarkablepro-common/ui/gameroom"

	"inkgambit/internal/application"
	"inkgambit/internal/domain/gambit"
)

// Sizes on the page of a new game.
const (
	setupTop          = 160
	underTall         = 124 // of buttons with a second line
	under             = 30  // from a row's buttons to the next row
	notePx, noteStep  = 32, 42
	choicePx, clockPx = 38, 36
)

// setup is the page of a new game.
func (p *Painter) setup(g *page, v application.SetupView) {
	g.Titled("New game", application.Name, p.Mark)
	w := g.W - 2*margin
	col := gameroom.Pick(g.Wide, (w-margin)/2, w)
	a, b := margin, gameroom.Pick(g.Wide, margin+col+margin, margin)

	y := p.who(g, image.Pt(a, setupTop), col, v, 0)
	if g.Wide {
		y = max(y, p.who(g, image.Pt(b, setupTop), col, v, 1))
	} else {
		y = p.who(g, image.Pt(b, y), col, v, 1)
	}
	next := y
	y = chosen(g, rect(a, y, col, gameroom.RowTall), "Who has White", v.Sides, choicePx, application.SetSides)
	y = p.clocks(g, v, a, y, col)
	if !g.Wide {
		next = y
	}
	p.kinds(g, v, b, next, col)
	if v.Stands != "" {
		gameroom.Stands(g, v.Stands)
	} else {
		gameroom.Start(g, "Start", gamedesk.Start)
	}
	g.Along(p.Along(gamedesk.GoHome)...)
}

// chosen is a named row of choices; it answers where the next may begin.
func chosen(g *page, r image.Rectangle, name string, of []gamedesk.Choice, px int, act gamedesk.Act) int {
	gameroom.Choose(g, r, name, of, px, act, 0)
	return r.Max.Y + gameroom.RowDown + under
}

// who chooses who has a seat, the computer's levels in two rows.
func (p *Painter) who(g *page, at image.Point, col int, v application.SetupView, seat int) int {
	const (
		up, each, step, tall, px = 14, 4, 112, 100, 38
		note, noteStep, after    = 246, 38, 6
	)
	s := v.Seats[seat]
	levels := s.Levels
	s.Levels = nil
	y := at.Y + gameroom.Who(g, at, col, s, seat, "", p.king(g, gambit.Side(seat)))
	if levels == nil {
		return y
	}
	for r := 0; r*each < len(levels); r++ {
		gameroom.Pushes(g, rect(at.X, y-up+r*step, col, tall), levels[r*each:(r+1)*each], px, gamedesk.SeatLevel, seat*len(levels)+r*each)
	}
	return g.Tell("Strength is approximate, no rating. All levels keep to the same rules.", at.X, y+note, col, gamepage.Label, noteStep, 2, canvas.Sans, canvas.Start) + after
}

// clocks is the choice of the clock with the time of one's own under it.
func (p *Painter) clocks(g *page, v application.SetupView, x, y, col int) int {
	const label = "Clock: minutes each + seconds a move"
	if g.Wide {
		const each, step, tall, after = 4, 106, 94, 292
		gameroom.Label(g, x, y, col, label)
		for r := range len(v.Clocks) / each {
			gameroom.Pushes(g, rect(x, y+gameroom.RowDown+r*step, col, tall), v.Clocks[r*each:(r+1)*each], clockPx, application.SetClock, r*each)
		}
		y += after
	} else {
		y = chosen(g, rect(x, y, col, gameroom.RowTall), label, v.Clocks, clockPx, application.SetClock)
	}
	if v.Base.Value != "" {
		const up, apart, tall, down = 8, 20, 92, 100
		gameroom.Dial(g, x, y-up, "", v.Base, application.SetBase)
		second := x + gameroom.DialW + apart
		gameroom.Dial(g, second, y-up, "", v.Extra, application.SetExtra)
		if v.Late != nil {
			from := second + gameroom.DialW + apart
			of, two := v.Late, 6 // a second line takes that much more over and under it
			if g.Wide {          // which has no room for a second line
				for i := range of {
					of[i].Under = ""
				}
				two = 0
			}
			gameroom.Pushes(g, image.Rect(from, y-up-two, x+col, y-up+tall+two), of, clockPx, application.SetLate, 0)
		}
		y += down
	}
	if v.ClockNote != "" {
		const down, after = 30, 20
		y = g.Tell(v.ClockNote, x, y+down, col, notePx, noteStep, 3, canvas.Sans, canvas.Start) + after - noteStep + notePx
	}
	return y
}

// kinds is what a game counts for, how the board lies and what else is asked.
func (p *Painter) kinds(g *page, v application.SetupView, x, y, col int) {
	const px, down, after, up = 40, 6, 6, 6
	kind := rect(x, y, col, underTall)
	var lies image.Rectangle
	if !g.Wide && v.Computer && v.Base.Value != "" { // both on one row, for the sake of the clock's
		kind, lies = gamepage.Across(kind, 2, 0, margin), gamepage.Across(kind, 2, 1, margin)
		chosen(g, kind, "Kind of game", v.Kinds, px, application.SetKind)
	} else {
		y = chosen(g, kind, "Kind of game", v.Kinds, px, application.SetKind)
		if v.KindNote != "" {
			y = g.Tell(v.KindNote, x, y+down, col, notePx, noteStep, 2, canvas.Sans, canvas.Start) + after
		}
		lies = rect(x, y, col, underTall)
	}
	act := application.SetLies
	if v.Computer {
		act = application.SetIts
	}
	y = chosen(g, lies, "How the board lies", v.Lies, choicePx, act)
	ticks := rect(x, y-up, col, gameroom.RowTall)
	other := 1
	if v.Asks {
		other = 0
	}
	gameroom.Tick(g, ticks, "Ask before each move is played", v.Asks, application.SetAsks, other)
	if v.Without != "" {
		const again, tall, apart, first, step = 220, 100, 24, 36, 40
		y = ticks.Max.Y + up
		g.Button(rect(x, y, again, tall), "Try again", false, choicePx, application.TryEngine, 0)
		g.Tell(v.Without, x+again+apart, y+first, col-again-apart, notePx, step, 3, canvas.Sans, canvas.Start)
	}
}
