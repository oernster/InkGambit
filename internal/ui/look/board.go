package look

import (
	"image"
	"image/color"
	"math"

	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/theme"

	"inkgambit/internal/application"
	"inkgambit/internal/domain/gambit"
)

// Placed is where a board is drawn and how: its first square's upper left corner, how wide a square is, what it looks
// like and Over where Black's pieces stand upside down.
type Placed struct {
	At    image.Point
	Cell  int
	Set   application.Look
	Board application.Board
	Over  bool
}

// Square is where a square lies on the page.
func (b Placed) Square(s gambit.Square, flip bool) image.Rectangle {
	return square(s, flip, b.Cell).Add(b.At)
}

// Sizes of the marks on a square of Full, those of the edge round the board apart (FR-043).
const (
	edge, edgeOff          = 4, 3
	corner, cornerIn       = 52, 40
	cornerOff              = 5
	frameWide, frameIn     = 14, 9
	frameOff, frameInOff   = 3, 5
	secondWide, secondIn   = 10, 6
	secondOff, secondInOff = 22, 24
	takeLong, takeOff      = 46, 10
	takeWide, takeIn       = 16, 8
	disc, discEdge         = 22, 5
	arrowWide, lowDown     = 12, 0.36
)

// Draw draws a board with its pieces and its marks; arrows run from square to square, at the foot of them where low
// says so.
func (a *Art) Draw(c canvas.Canvas, b Placed, s application.Shown, arrows [][2]gambit.Square, low bool) {
	all := image.Rect(0, 0, gambit.Files*b.Cell, gambit.Files*b.Cell).Add(b.At)
	a.Squares(c, all, b.Board, b.Cell)
	for at := range gambit.Square(gambit.Squares) {
		if p := s.At.At(at); p.Kind() != gambit.None {
			a.Piece(c, b.Square(at, s.Flip), b.Set, p, b.Over && p.Side() == gambit.Black)
		}
	}
	Edge(c, all.Inset(-edgeOff), edge)
	u := float64(b.Cell) / Full
	for _, at := range s.Last {
		if at != gambit.Nowhere {
			triangle(c, b.Square(at, s.Flip).Min, u)
		}
	}
	if s.Check != gambit.Nowhere {
		framed(c, b.Square(s.Check, s.Flip), theme.Red, u)
		second(c, b.Square(s.Check, s.Flip), theme.Red, u)
	}
	if s.Chosen != gambit.Nowhere {
		framed(c, b.Square(s.Chosen, s.Flip), theme.Blue, u)
	}
	for _, at := range s.Takes {
		takes(c, b.Square(at, s.Flip), u)
	}
	for _, at := range s.Free {
		x, y := middle(b.Square(at, s.Flip))
		Disc(c, x, y, disc*u, discEdge*u)
	}
	for _, w := range arrows {
		x, y := middle(b.Square(w[0], s.Flip))
		m, n := middle(b.Square(w[1], s.Flip))
		down := 0.0
		if low {
			down = lowDown * float64(b.Cell)
		}
		Arrow(c, [2]float64{x, y + down}, [2]float64{m, n + down}, arrowWide*u)
	}
}

func middle(r image.Rectangle) (x, y float64) {
	return float64(r.Min.X+r.Max.X) / 2, float64(r.Min.Y+r.Max.Y) / 2
}

// Edge is a thin black line within r.
func Edge(c canvas.Canvas, r image.Rectangle, wide int) { frame(c, r, float64(wide), theme.Black) }

// frame is a line of a width within r.
func frame(c canvas.Canvas, r image.Rectangle, wide float64, col color.Color) {
	w := max(1, int(math.Round(wide)))
	c.Fill(image.Rect(r.Min.X, r.Min.Y, r.Max.X, r.Min.Y+w), col)
	c.Fill(image.Rect(r.Min.X, r.Max.Y-w, r.Max.X, r.Max.Y), col)
	c.Fill(image.Rect(r.Min.X, r.Min.Y+w, r.Min.X+w, r.Max.Y-w), col)
	c.Fill(image.Rect(r.Max.X-w, r.Min.Y+w, r.Max.X, r.Max.Y-w), col)
}

func framed(c canvas.Canvas, r image.Rectangle, col color.Color, u float64) {
	frame(c, r.Inset(scaled(frameOff, u)), frameWide*u, theme.Black)
	frame(c, r.Inset(scaled(frameInOff, u)), frameIn*u, col)
}

func second(c canvas.Canvas, r image.Rectangle, col color.Color, u float64) {
	frame(c, r.Inset(scaled(secondOff, u)), secondWide*u, theme.Black)
	frame(c, r.Inset(scaled(secondInOff, u)), secondIn*u, col)
}

func scaled(v int, u float64) int { return int(math.Round(float64(v) * u)) }

// triangle is the corner that marks a square of the last move.
func triangle(c canvas.Canvas, at image.Point, u float64) {
	x, y := float64(at.X), float64(at.Y)
	c.Polygon([][2]float64{{x, y}, {x + corner*u, y}, {x, y + corner*u}}, theme.Black)
	x, y = x+cornerOff*u, y+cornerOff*u
	const in = cornerIn - cornerOff
	c.Polygon([][2]float64{{x, y}, {x + in*u, y}, {x, y + in*u}}, theme.Yellow)
}

// takes are the four corners of a square where something is taken.
func takes(c canvas.Canvas, r image.Rectangle, u float64) {
	for _, way := range []image.Point{{X: 1, Y: 1}, {X: -1, Y: 1}, {X: 1, Y: -1}, {X: -1, Y: -1}} {
		at := r.Min
		if way.X < 0 {
			at.X = r.Max.X
		}
		if way.Y < 0 {
			at.Y = r.Max.Y
		}
		for _, l := range []struct {
			wide int
			col  color.Color
		}{{takeWide, theme.Black}, {takeIn, theme.Orange}} {
			near, wide, far := scaled(takeOff-l.wide/2, u), scaled(takeOff+l.wide/2, u), scaled(takeOff+takeLong, u)
			for _, arm := range []image.Point{{X: far, Y: wide}, {X: wide, Y: far}} {
				one := at.Add(image.Pt(way.X*near, way.Y*near))
				c.Fill(image.Rectangle{Min: one, Max: at.Add(image.Pt(way.X*arm.X, way.Y*arm.Y))}.Canon(), l.col)
			}
		}
	}
}

// Disc is the mark of a free square.
func Disc(c canvas.Canvas, x, y, r, edge float64) {
	c.Disc(x, y, r+edge/2, theme.Black)
	c.Disc(x, y, r-edge/2, theme.Green)
}

// Arrow runs from one point to another.
func Arrow(c canvas.Canvas, from, to [2]float64, wide float64) {
	const (
		over               = 5 // the black edge round it
		short, back        = 2.6, 3.4
		head, more, behind = 1.9, 1.6, 0.6
	)
	x, y := to[0]-from[0], to[1]-from[1]
	n := math.Hypot(x, y)
	x, y = x/n, y/n
	for _, l := range []struct {
		grow float64
		col  color.Color
	}{{over, theme.Black}, {0, theme.Cyan}} {
		c.Line(from[0], from[1], to[0]-x*wide*short, to[1]-y*wide*short, wide+2*l.grow, l.col)
		h, b := wide*head+l.grow*more, wide*back+l.grow*behind
		c.Polygon([][2]float64{
			{to[0] + x*l.grow, to[1] + y*l.grow}, {to[0] - x*b - y*h, to[1] - y*b + x*h}, {to[0] - x*b + y*h, to[1] - y*b - x*h},
		}, l.col)
	}
}
