// Package syringe generates Rhythm Doctor syringe icons: 19×15 PNGs
// with a solid background color and a single centered character drawn
// in the embedded Fusion Pixel Font, in black or white for contrast.
package syringe

import (
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"io"

	"github.com/ht4w5/rdutil/pkg/colorx"
)

const (
	// IconWidth and IconHeight are the icon dimensions recommended by the game
	// (SyringeIconRecommendedDimensions). Content should be exactly
	// this size; anything else is scaled to fit and letterboxed.
	IconWidth  = 19
	IconHeight = 15

	// cellX and cellY position the 12×12 glyph cell inside the icon:
	// the 7×3 slack floors to a left/top margin of 3/1.
	cellX = (IconWidth - cellSize) / 2
	cellY = (IconHeight - cellSize) / 2
)

// ErrUnsupportedRune is reported (wrapped) when the embedded font has
// no glyph for the requested rune.
var ErrUnsupportedRune = errors.New("rune not in font")

// RenderIcon returns an IconWidth×IconHeight icon: the background filled with bg and
// ch's glyph centered in a 12×12 cell, drawn black or white, whichever
// contrasts more with bg. The result is fully opaque; bg's alpha is
// ignored. Every pixel is exactly one of the two colors.
//
// It reports an error wrapping ErrUnsupportedRune if the font has no
// glyph for ch.
func RenderIcon(bg color.Color, ch rune) (*image.RGBA, error) {
	cell, err := glyphCell(ch)
	if err != nil {
		return nil, err
	}

	bgColor := opaque(bg)
	fgColor := color.RGBA{0, 0, 0, 255}
	if colorx.Luminance(bg) <= 0.5 {
		fgColor = color.RGBA{255, 255, 255, 255}
	}

	img := image.NewRGBA(image.Rect(0, 0, IconWidth, IconHeight))
	for y := 0; y < IconHeight; y++ {
		for x := 0; x < IconWidth; x++ {
			img.SetRGBA(x, y, bgColor)
		}
	}
	// Threshold the coverage mask so no partially transparent pixel can
	// survive: the icon is two-tone under the game's point filtering.
	for y := 0; y < cellSize; y++ {
		for x := 0; x < cellSize; x++ {
			if cell.AlphaAt(x, y).A >= 128 {
				img.SetRGBA(cellX+x, cellY+y, fgColor)
			}
		}
	}
	return img, nil
}

// Encode writes img to w as a PNG.
func Encode(w io.Writer, img image.Image) error {
	if err := png.Encode(w, img); err != nil {
		return fmt.Errorf("syringe: encode png: %w", err)
	}
	return nil
}

// WriteIconPNG renders the icon for bg and ch and writes it to w as a PNG.
func WriteIconPNG(w io.Writer, bg color.Color, ch rune) error {
	img, err := RenderIcon(bg, ch)
	if err != nil {
		return err
	}
	return Encode(w, img)
}

// opaque flattens c to an opaque color.RGBA, un-premultiplying if
// needed.
func opaque(c color.Color) color.RGBA {
	r, g, b, a := c.RGBA()
	if a != 0 && a != 0xffff {
		r = r * 0xffff / a
		g = g * 0xffff / a
		b = b * 0xffff / a
	}
	return color.RGBA{uint8(r >> 8), uint8(g >> 8), uint8(b >> 8), 255}
}
