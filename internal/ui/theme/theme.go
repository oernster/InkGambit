// Package theme has the colours of InkGambit's own that are no pure hues: those of the plain set and its board. All
// others are the shared theme's.
package theme

import "image/color"

var (
	Meadow = color.RGBA{0x70, 0x98, 0x68, 0xff} // the plain board's dark squares
	Cream  = color.RGBA{0xfa, 0xf4, 0xde, 0xff} // its pale ones
	Ivory  = color.RGBA{0xff, 0xfa, 0xec, 0xff} // the plain set's White and the lines on its Black
	Ebony  = color.RGBA{0x34, 0x28, 0x24, 0xff} // its Black
	Umber  = color.RGBA{0x28, 0x1e, 0x1a, 0xff} // the lines on its White
)
