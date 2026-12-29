package look

import (
	"crypto/sha256"
	"fmt"
	"image"
	"image/color"
	"io/fs"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/theme"

	"inkgambit/internal/application"
	"inkgambit/internal/domain/gambit"
)

func fonts(t *testing.T) *canvas.Fonts {
	t.Helper()
	f, err := canvas.NewFonts()
	if err != nil {
		t.Fatal(err)
	}
	return f
}

func pictures(t *testing.T) *Art {
	t.Helper()
	a, err := New(fonts(t))
	if err != nil {
		t.Fatal(err)
	}
	return a
}

// drawn is the first position at full size.
func drawn(a *Art, set application.Look, board application.Board) *image.RGBA {
	const edges = 20
	size := gambit.Files*Full + 2*edges
	c := canvas.NewWhite(a.fonts, size, size)
	s := application.Shown{At: gambit.First, Chosen: gambit.Nowhere, Check: gambit.Nowhere, Last: [2]gambit.Square{gambit.Nowhere, gambit.Nowhere}}
	a.Draw(c, Placed{At: image.Pt(edges, edges), Cell: Full, Set: set, Board: board}, s, nil, false)
	return c.Img
}

// alone is a piece on a square of nothing.
func alone(a *Art, set application.Look, p gambit.Piece) *image.RGBA {
	c := canvas.New(a.fonts, Full, Full)
	a.Piece(c, c.Img.Rect, set, p, false)
	return c.Img
}

// solid reports a pixel that is more of the piece than of its square.
func solid(img *image.RGBA, x, y int) bool {
	const half = 128
	return image.Pt(x, y).In(img.Rect) && img.RGBAAt(x, y).A >= half
}

// all are the twelve pieces.
func all() (out []gambit.Piece) {
	for k := gambit.Pawn; k < gambit.Kinds; k++ {
		out = append(out, gambit.Of(gambit.White, k), gambit.Of(gambit.Black, k))
	}
	return out
}

// FR-115: every piece lies within its square, where the white edge of a flat one may meet its border; it has the foot of the others of its set and is no other in grey.
func TestEveryPieceFitsItsSquare(t *testing.T) {
	t.Parallel()
	const apart, unlike = 3, 400 // pixels
	a := pictures(t)
	for set := range application.Looks {
		var greys []*image.Gray
		var feet []int
		for _, p := range all() {
			img, grey, foot := alone(a, set, p), image.NewGray(image.Rect(0, 0, Full, Full)), 0
			for y := range Full {
				for x := range Full {
					if on := solid(img, x, y); on && min(x, y, Full-1-x, Full-1-y) == 0 && img.RGBAAt(x, y).R < img.RGBAAt(x, y).A {
						t.Fatalf("set %d: %v touches the edge of its square", set, p)
					} else if on {
						grey.Set(x, y, img.RGBAAt(x, y))
						foot = y
					}
				}
			}
			for i, other := range greys {
				n := 0
				for j := range grey.Pix {
					if d := int(grey.Pix[j]) - int(other.Pix[j]); max(d, -d) > 50 {
						n++
					}
				}
				if n < unlike {
					t.Errorf("set %d: %v and %v differ in %d pixels", set, p, all()[i], n)
				}
			}
			greys, feet = append(greys, grey), append(feet, foot)
		}
		if d := slices.Max(feet) - slices.Min(feet); d > apart {
			t.Errorf("set %d: the feet are at %v", set, feet)
		}
	}
}

// mean is the colour of a whole square.
func mean(img *image.RGBA, r image.Rectangle) color.RGBA {
	var sum [3]int
	for y := r.Min.Y; y < r.Max.Y; y++ {
		for x := r.Min.X; x < r.Max.X; x++ {
			c := img.RGBAAt(x, y)
			sum[0], sum[1], sum[2] = sum[0]+int(c.R), sum[1]+int(c.G), sum[2]+int(c.B)
		}
	}
	n := r.Dx() * r.Dy()
	square := theme.White
	square.R, square.G, square.B = uint8(sum[0]/n), uint8(sum[1]/n), uint8(sum[2]/n)
	return square
}

// stands is by what contrast a piece stands out from a colour along nine tenths of its edge or more: at each place
// of the edge the strongest within the line that is drawn there. The widest one, round Black, lies half outside the
// shape; a pixel more is where the two run into each other.
func stands(img *image.RGBA, square color.RGBA) float64 {
	const tenth, half = 10, 2
	line := int(math.Ceil(haloShare*Full/half)) + 1
	var edge []float64
	for y := range Full {
		for x := range Full {
			if !solid(img, x, y) || solid(img, x-1, y) && solid(img, x+1, y) && solid(img, x, y-1) && solid(img, x, y+1) {
				continue
			}
			best := 1.0
			for dy := -line; dy <= line; dy++ {
				for dx := -line; dx <= line; dx++ {
					if solid(img, x+dx, y+dy) {
						c := img.RGBAAt(x+dx, y+dy)
						c.A = theme.White.A
						best = max(best, theme.Contrast(c, square))
					}
				}
			}
			edge = append(edge, best)
		}
	}
	slices.Sort(edge)
	return edge[len(edge)/tenth]
}

// FR-118: every pair of a set and a board is offered, so every one has to stand out.
func TestTheContrastOfEveryPair(t *testing.T) {
	t.Parallel()
	const enough, strong = 1.5, 4.5
	a := pictures(t)
	for board := range application.Boards {
		img := a.squares(board, Full)
		squares := []color.RGBA{mean(img, square(0, false, Full)), mean(img, square(1, false, Full))}
		for set := range application.Looks {
			worst := 21.0
			for _, p := range all() {
				for _, s := range squares {
					worst = min(worst, stands(alone(a, set, p), s))
				}
			}
			t.Logf("set %d on board %d: %.2f", set, board, worst)
			if worst < enough || set == application.Colour && board == application.Cyan && worst < strong {
				t.Errorf("set %d on board %d stands out by %.2f to 1", set, board, worst)
			}
		}
	}
}

// Every line of the outlines is a shape of a piece that can be read.
func TestTheOutlines(t *testing.T) {
	t.Parallel()
	for i, line := range strings.Split(strings.TrimSpace(outlines), "\n") {
		words := strings.Fields(line)
		if len(words) < 5 || !strings.Contains("PNBRQK", words[0]) || !slices.Contains([]string{whole, lines}, words[1]) {
			t.Fatalf("line %d is no outline", i+1)
		}
		for _, w := range words[2:] {
			var x, y int
			if n, err := fmt.Sscanf(w, "%d,%d", &x, &y); n != 2 || err != nil || min(x, y) < 0 || max(x, y) > outlined {
				t.Fatalf("line %d: %q", i+1, w)
			}
		}
	}
	for _, p := range all() {
		for _, l := range []string{whole, lines} {
			if len(layers()[layerKey{letter(p.Kind()), l}]) == 0 {
				t.Errorf("%s has no %s", letter(p.Kind()), l)
			}
		}
	}
}

// FR-119: a picture that is missing or damaged leaves a set and a board that need none.
func TestADamagedPicture(t *testing.T) {
	t.Parallel()
	want := drawn(pictures(t), application.Colour, application.Cyan)
	good := fstest.MapFS{}
	for _, name := range names() {
		data, err := art.ReadFile("art/" + name)
		if err != nil {
			t.Fatal(err)
		}
		good["art/"+name] = &fstest.MapFile{Data: data}
	}
	for name, harm := range map[string]func(fstest.MapFS){
		"wN.png": func(m fstest.MapFS) { delete(m, "art/wN.png") },
		wooden:   func(m fstest.MapFS) { m["art/"+wooden] = &fstest.MapFile{Data: good["art/"+wooden].Data[:900]} },
	} {
		harmed := fstest.MapFS{}
		for k, v := range good {
			harmed[k] = v
		}
		harm(harmed)
		a, err := from(fonts(t), harmed)
		if err == nil || !strings.Contains(err.Error(), name) {
			t.Errorf("%s: %v does not name it", name, err)
		}
		if got := drawn(a, application.Staunton, application.Wood); !slices.Equal(got.Pix, want.Pix) {
			t.Errorf("without %s the board is not the colour one", name)
		}
	}
}

// Section 4.1 of REQUIREMENTS.md: SOURCES.md has every picture with its checksum.
func TestEveryPictureHasItsMaker(t *testing.T) {
	t.Parallel()
	told, err := os.ReadFile(filepath.Join("..", "..", "..", "SOURCES.md"))
	if err != nil {
		t.Fatal(err)
	}
	files, err := fs.Glob(art, "art/*")
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range files {
		data, err := art.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		if row := fmt.Sprintf("| `%s` | `%x` |", filepath.Base(name), sha256.Sum256(data)); !strings.Contains(string(told), row) {
			t.Errorf("SOURCES.md lacks %s", row)
		}
	}
}
