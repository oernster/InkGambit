// Package paint draws InkGambit's pages in each layout. Every place, size and word is that of the approved drawings;
// what is the same in every board game's app is drawn by the shared gameroom.
package paint

import (
	"image"
	"strings"

	"remarkablepro-common/application/gamedesk"
	"remarkablepro-common/domain/surface"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/gameloop"
	"remarkablepro-common/ui/gamepage"
	"remarkablepro-common/ui/gameroom"
	"remarkablepro-common/ui/screens"
	"remarkablepro-common/ui/writing"

	"inkgambit/internal/application"
	"inkgambit/internal/domain/gambit"
	"inkgambit/internal/ui/look"
)

type page = gameroom.Page

// Painter draws in one layout. One goroutine uses it, as it does the art and the fonts.
type Painter struct {
	*gameroom.Painter
	art *look.Art
	// The set, the board and whether letters stand round it, of the page being drawn.
	set     application.Look
	board   application.Board
	letters bool
}

// Painters are those of both layouts.
type Painters struct{ gameroom.Both[*Painter] }

// All that is beside a board on its side.
const panelX, panelW = 1640, 490

// tools are those of this app's own acts.
var tools = map[gamedesk.Act]gameroom.Tool{
	application.TurnBoard: {Sign: gamepage.Turned, Label: "Turn board"},
	application.ToMoves:   {Sign: gamepage.Moves, Label: "Moves"},
	application.ToDraw:    {Sign: gamepage.Halves, Label: "Draw"},
	application.ToGame:    {Sign: gamepage.Cross, Label: "Back to the game"},
}

// New is the painters of an app that calls itself so.
func New(f *canvas.Fonts, art *look.Art, about screens.About) Painters {
	kit := gameroom.Kit{Name: application.Name, Motto: application.Motto, Mark: about.Mark, Left: panelX, Room: panelW, Tall: true, Grid: true, Tools: tools}
	return Painters{gameroom.Pair(func(l surface.Layout) *Painter { return &Painter{Painter: gameroom.New(f, l, kit), art: art} })}
}

// App is what the run loop runs: the desk as it is drawn, with what does its jobs.
func (p Painters) App(d *application.Desk, think func(application.Job, func() bool) (application.Answer, error)) gameloop.App[application.Job, application.Answer] {
	return gameloop.App[application.Job, application.Answer]{
		Desk: d, Job: d.Job, Think: think, Took: d.Took,
		Page: func(l surface.Layout) gameroom.Drawn { return p.For(l).Page(d) },
		Room: func(l surface.Layout) *gameroom.Painter { return p.For(l).Painter },
	}
}

// Page draws the page that is showing.
func (p *Painter) Page(d *application.Desk) gameroom.Drawn {
	const ratings = "Ratings are worked out on this tablet from its own rated games. They are no official rating and mean nothing beyond it. Games against the computer and with a guest do not count."
	const figure = 150 // from one column of a player's tables to the next
	g := p.Begin()
	p.set = d.Look()
	p.board, p.letters = d.Board()
	note := d.Note()
	var box *writing.Box
	switch d.Page() {
	case gamedesk.Front:
		p.front(g, d.Front())
	case gamedesk.New:
		p.setup(g, d.Setup())
	case gamedesk.Play, gamedesk.Trying, gamedesk.Replay:
		note = "" // the page has a place of its own for it
		p.table(g, d)
	case application.Written:
		p.moves(g, d.Pairs(gameroom.Pick(g.Wide, wideMoves, uprightMoves)))
	case gamedesk.Games:
		gameroom.Games(p.Painter, g, d.Games(gameroom.GamesEach), p.thumb)
	case gamedesk.Players:
		p.Players(g, d.Everyone(gameroom.PlayersEach(g.Wide)), ratings)
	case gamedesk.Player:
		p.Player(g, d.Player(), figure)
	case gamedesk.Naming:
		box = p.Naming(g, d.Naming(), gambit.White.Name(), p.king(g, gambit.White))
	case gamedesk.Looks:
		p.equipment(g, d.Equipment(), d.Look())
	case gamedesk.How:
		p.lesson(g, d)
	}
	return p.Ends(g, note, box)
}

// king is the sign of a side.
func (p *Painter) king(g *page, side gambit.Side) func(image.Rectangle) {
	return func(r image.Rectangle) { p.piece(g, r, side, gambit.King) }
}

func (p *Painter) piece(g *page, r image.Rectangle, side gambit.Side, k gambit.Kind) {
	p.art.Piece(g.Canvas, r, p.set, gambit.Of(side, k), false)
}

// small draws a board as a picture of itself, with the last move marked or without.
func (p *Painter) small(g *page, s application.Shown, at image.Point, cell int, marked bool) {
	if !marked {
		s.Last, s.Check = [2]gambit.Square{gambit.Nowhere, gambit.Nowhere}, gambit.Nowhere
	}
	p.art.Draw(g.Canvas, look.Placed{At: at, Cell: cell, Set: p.set, Board: p.board}, s, nil, false)
}

// thumb is a game in the list at the left of its row.
func (p *Painter) thumb(g *page, r image.Rectangle, of gamedesk.Row[application.Set]) int {
	cell := r.Dy() / gambit.Files
	p.small(g, application.Small(of.Game), r.Min.Add(image.Pt(0, (r.Dy()-cell*gambit.Files)/2)), cell, false)
	return r.Min.X + cell*gambit.Files
}

// named is a kind of piece as a button has it.
func named(k gambit.Kind) string { return strings.ToUpper(k.Name()[:1]) + k.Name()[1:] }

func rect(x, y, w, h int) image.Rectangle { return screens.Rect(x, y, w, h) }

const margin = gamepage.Margin
