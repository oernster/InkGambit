package look

import (
	_ "embed" // the outlines
	"image"
	"image/color"
	"strconv"
	"strings"
	"sync"

	"remarkablepro-common/ui/canvas"
	shared "remarkablepro-common/ui/theme"

	"inkgambit/internal/application"
	"inkgambit/internal/domain/gambit"
	"inkgambit/internal/ui/theme"
)

//go:embed art/outlines.txt
var outlines string

// outlined is how many units of the outlines a square is wide.
const outlined = 6400

// The layers of a flat piece: a wider shape for the pale edge round it, the shape, what an outline within leaves of
// it and the lines on it.
const (
	halo  = "halo"
	whole = "shape"
	thin  = "thin"
	thick = "thick"
	lines = "lines"
)

type layerKey struct{ kind, layer string }

// layers are the outlines by piece and layer. A hole goes round the other way than what is round it.
var layers = sync.OnceValue(func() map[layerKey][][][2]float64 {
	out := map[layerKey][][][2]float64{}
	for line := range strings.Lines(outlines) {
		words := strings.Fields(line)
		k := layerKey{words[0], words[1]}
		var of [][2]float64
		for _, w := range words[2:] {
			x, y, _ := strings.Cut(w, ",")
			of = append(of, [2]float64{unit(x), unit(y)})
		}
		out[k] = append(out[k], of)
	}
	return out
})

func unit(s string) float64 {
	v, _ := strconv.Atoi(s) // a test reads them all
	return float64(v) / outlined
}

// flat is a piece as a flat shape with a pale edge round it: White dark in outline, Black pale in its lines.
func (a *Art) flat(set application.Look, p gambit.Piece, px int) *image.RGBA {
	c := canvas.New(a.fonts, px, px)
	fill, line, inner := shared.White, shared.Black, thick
	if set == application.Plain {
		fill, line, inner = theme.Ivory, theme.Umber, thin
	}
	put := func(layer string, col color.Color) {
		c.Shape(col, c.Img.Rect, func(pen canvas.Pen) {
			for _, of := range layers()[layerKey{letter(p.Kind()), layer}] {
				at := make([][2]float64, len(of))
				for i, q := range of {
					at[i] = [2]float64{q[0] * float64(px), q[1] * float64(px)}
				}
				canvas.PolygonPath(pen, at)
			}
		})
	}
	put(halo, shared.White)
	if p.Side() == gambit.White {
		put(whole, line)
		put(inner, fill)
		put(lines, line)
		return c.Img
	}
	dark := shared.Black
	if set == application.Plain {
		dark = theme.Ebony
	}
	put(whole, dark)
	put(lines, fill)
	return c.Img
}
