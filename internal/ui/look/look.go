// Package look is what the pieces and the squares look like. The Staunton set and the wooden board are pictures made
// by tools/looks.py; the other sets are drawn here from the outlines it wrote, the other boards from nothing.
package look

import (
	"bytes"
	"embed"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	_ "image/jpeg" // the board
	_ "image/png"  // the pieces
	"io/fs"

	shared "remarkablepro-common/ui/theme"

	"remarkablepro-common/ui/canvas"

	"inkgambit/internal/application"
	"inkgambit/internal/domain/gambit"
	"inkgambit/internal/ui/theme"
)

//go:embed art
var art embed.FS

// Full is a square on a game's page: the size the pictures are made at (FR-040).
const Full = 190

type pieceKey struct {
	set   application.Look
	piece gambit.Piece
	px    int
	over  bool // upside down
}

type boardKey struct {
	board application.Board
	cell  int
}

// Art draws pieces and boards, keeping each it has made: one goroutine uses it.
type Art struct {
	fonts    *canvas.Fonts
	pictures map[string]image.Image
	pieces   map[pieceKey]*image.RGBA
	boards   map[boardKey]*image.RGBA
	bare     bool // a picture is missing
}

// New reads the pictures. Where one cannot be read the error names it and what needs none stands in for all of
// them: the high contrast set and the hatched board (FR-119).
func New(f *canvas.Fonts) (*Art, error) { return from(f, art) }

func from(f *canvas.Fonts, files fs.FS) (*Art, error) {
	a := &Art{fonts: f, pictures: map[string]image.Image{}, pieces: map[pieceKey]*image.RGBA{}, boards: map[boardKey]*image.RGBA{}}
	var bad error
	for _, name := range names() {
		data, err := fs.ReadFile(files, "art/"+name)
		if err == nil {
			a.pictures[name], _, err = image.Decode(bytes.NewReader(data))
		}
		if err != nil {
			bad = errors.Join(bad, fmt.Errorf("the picture %s: %w", name, err))
		}
	}
	a.bare = bad != nil
	return a, bad
}

const wooden = "board.jpg"

// names are the pictures there have to be.
func names() []string {
	out := []string{wooden}
	for k := gambit.Pawn; k < gambit.Kinds; k++ {
		out = append(out, pictured(gambit.Of(gambit.White, k)), pictured(gambit.Of(gambit.Black, k)))
	}
	return out
}

// pictured is the picture of a piece.
func pictured(p gambit.Piece) string { return "wb"[p.Side():][:1] + letter(p.Kind()) + ".png" }

func letter(k gambit.Kind) string {
	if k == gambit.Pawn {
		return "P"
	}
	return k.Letter()
}

// Piece draws a piece in the middle of r as large as a square of its size, upside down where over says so.
func (a *Art) Piece(c canvas.Canvas, r image.Rectangle, set application.Look, p gambit.Piece, over bool) {
	if set == application.Staunton && a.bare {
		set = application.HighContrast
	}
	px := min(r.Dx(), r.Dy())
	k := pieceKey{set, p, px, over}
	img := a.pieces[k]
	if img == nil {
		if set == application.Staunton {
			img = image.NewRGBA(image.Rect(0, 0, px, px))
			canvas.Over(a.fonts, img).Picture(a.pictures[pictured(p)], img.Rect)
		} else {
			img = a.flat(set, p, px)
		}
		if over {
			img = Turned(img)
		}
		a.pieces[k] = img
	}
	at := r.Min.Add(r.Size().Sub(img.Rect.Size()).Div(2))
	c.Picture(img, image.Rectangle{Min: at, Max: at.Add(img.Rect.Size())})
}

// Turned is a picture upside down.
func Turned(img *image.RGBA) *image.RGBA {
	size := img.Rect.Size()
	out := image.NewRGBA(img.Rect)
	for y := range size.Y {
		for x := range size.X {
			out.SetRGBA(size.X-1-x, size.Y-1-y, img.RGBAAt(x, y))
		}
	}
	return out
}

// Squares are the 64 squares of a board or its upper left ones as far as r goes.
func (a *Art) Squares(c canvas.Canvas, r image.Rectangle, board application.Board, cell int) {
	img := a.squares(board, cell)
	part := img.SubImage(image.Rectangle{Max: r.Size()}).(*image.RGBA)
	c.Picture(part, r)
}

func (a *Art) squares(board application.Board, cell int) *image.RGBA {
	if board == application.Wood && a.bare {
		board = application.Hatched
	}
	k := boardKey{board, cell}
	if img := a.boards[k]; img != nil {
		return img
	}
	size := image.Pt(gambit.Files*cell, gambit.Files*cell)
	var img *image.RGBA
	switch board {
	case application.Wood:
		img = canvas.Fit(a.pictures[wooden], size)
	case application.Green:
		img = a.checked(size, cell, theme.Cream, canvas.NewWhite(a.fonts, size.X, size.Y).Img, theme.Meadow)
	default:
		img = a.checked(size, cell, shared.White, a.hatches(size.X, cell), nil)
	}
	a.boards[k] = img
	return img
}

// checked are pale squares and dark ones, which are of a colour, else cut out of a picture.
func (a *Art) checked(size image.Point, cell int, pale color.Color, dark *image.RGBA, solid color.Color) *image.RGBA {
	c := canvas.New(a.fonts, size.X, size.Y)
	c.Fill(c.Img.Rect, pale)
	for s := range gambit.Square(gambit.Squares) {
		if s.Light() {
			continue
		}
		r := square(s, false, cell)
		if solid != nil {
			c.Fill(r, solid)
		} else {
			draw.Draw(c.Img, r, dark, r.Min, draw.Src)
		}
	}
	return c.Img
}

// hatches are slanting lines, as close to one another as a square of that size bears.
func (a *Art) hatches(size, cell int) *image.RGBA {
	const least, share, thin = 6, 9, 5
	gap := max(least, cell/share)
	c := canvas.NewWhite(a.fonts, size, size)
	for v := -size; v < size; v += gap {
		c.Line(float64(v), 0, float64(v+size), float64(size), float64(max(1, gap/thin)), shared.Black)
	}
	return c.Img
}

// square is where a square lies on a board of its own.
func square(s gambit.Square, flip bool, cell int) image.Rectangle {
	x, y := s.File(), gambit.Files-1-s.Rank()
	if flip {
		x, y = gambit.Files-1-x, gambit.Files-1-y
	}
	return image.Rect(x*cell, y*cell, (x+1)*cell, (y+1)*cell)
}
