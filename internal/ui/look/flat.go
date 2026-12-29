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

// The layers of a flat piece: its shape and the lines on it.
const (
	whole = "shape"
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

// How wide the line round a flat piece is: a share of its square, never less than so many pixels, so that White still
// stands out where a whole board is small. Below fine pixels a square is too small for the lines within a piece.
const (
	lineShare, lineLeast = 0.034, 2.4
	haloShare, haloLeast = 0.05, 3
	fine                 = 70
	within               = 0.95 // how much of its square a piece takes, so that the line round it fits as well
)

// flat is a piece as a flat shape: White pale in a strong dark line, Black dark with a pale edge.
func (a *Art) flat(set application.Look, p gambit.Piece, px int) *image.RGBA {
	c := canvas.New(a.fonts, px, px)
	pale, dark, edge, line := shared.Yellow, shared.Blue, shared.White, shared.Black
	if set == application.Plain {
		pale, dark, edge, line = theme.Ivory, theme.Ebony, theme.Ivory, theme.Umber
	}
	u := float64(px)
	put := func(layer string, col color.Color) {
		c.Shape(col, c.Img.Rect, func(pen canvas.Pen) {
			for _, at := range sized(p.Kind(), layer, u) {
				canvas.PolygonPath(pen, at)
			}
		})
	}
	round := func(wide float64, col color.Color) {
		for _, at := range sized(p.Kind(), whole, u) {
			c.Polyline(append(at, at[0]), wide, func(int) color.Color { return col })
		}
	}
	inner := line
	if p.Side() == gambit.White {
		put(whole, pale)
		round(max(lineLeast, lineShare*u), line)
	} else {
		round(max(haloLeast, haloShare*u), edge)
		put(whole, dark)
		inner = edge
	}
	if px >= fine {
		put(lines, inner)
	}
	return c.Img
}

// sized is a layer of a piece on a square so many pixels wide.
func sized(k gambit.Kind, layer string, px float64) [][][2]float64 {
	var out [][][2]float64
	for _, of := range layers()[layerKey{letter(k), layer}] {
		at := make([][2]float64, len(of), len(of)+1)
		for i, q := range of {
			at[i] = [2]float64{(q[0]*within + (1-within)/2) * px, (q[1]*within + (1-within)/2) * px}
		}
		out = append(out, at)
	}
	return out
}
