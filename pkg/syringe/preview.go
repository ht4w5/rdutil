package syringe

import (
	"errors"
	"fmt"
	"image"
	"image/color"
	"io"

	"golang.org/x/image/font"
	"golang.org/x/image/math/fixed"

	"github.com/ht4w5/rdutil/pkg/colorx"
)

const (
	// PreviewWidth and PreviewHeight are the preview image dimensions
	// (Steam Workshop accepts under 1 MB; a flat PNG of this size is
	// a few KB).
	PreviewWidth  = 1280
	PreviewHeight = 720

	// Layout ported from the reference screenshot (1408×792, exactly
	// 1.1× this canvas) scaled by 10/11 and rounded: both lines are
	// left-aligned at 8.95% of the width, the title cell top at 36.5%
	// of the height, the artist cell top at 54.4%.
	previewMarginX = 115
	titleCellTop   = 263
	artistCellTop  = 392

	// Scaled text is always an integer multiple of the 12 px font.
	// The reference renders the title at 10× and the artist at 5×.
	titleScaleMax  = 10
	artistScaleMax = 5
	textScaleMin   = 2

	previewTextBudget = PreviewWidth - 2*previewMarginX
)

// ErrEmptyText is reported when the song or artist is empty.
var ErrEmptyText = errors.New("empty text")

// RenderPreview returns a PreviewWidth×PreviewHeight image: the
// background filled with bg, the song title on the first line and the
// artist below, both left-aligned in the embedded Fusion Pixel Font,
// drawn black or white for contrast with bg.
//
// Lines never wrap or overflow: the title shrinks (10× down to 2×) and
// then abbreviates with an ellipsis; the artist is kept whole where
// possible, shrinking only to stay smaller than the title or to fit its
// own line, and abbreviating only as a last resort. Runes without
// glyphs are drawn as tofu boxes (□).
//
// It reports ErrEmptyText (wrapped) for an empty song or artist.
func RenderPreview(bg color.Color, song, artist string) (*image.RGBA, error) {
	if isBlank(song) {
		return nil, fmt.Errorf("syringe: song: %w", ErrEmptyText)
	}
	if isBlank(artist) {
		return nil, fmt.Errorf("syringe: artist: %w", ErrEmptyText)
	}

	title, titleScale, err := fitLine(song, previewTextBudget, titleScaleMax, textScaleMin)
	if err != nil {
		return nil, err
	}
	// The artist is content-prioritized (never abbreviated before the
	// title) but size-subordinate: it stays smaller than the title.
	aMax := min(artistScaleMax, max(titleScale-1, textScaleMin))
	artistLine, artistScale, err := fitLine(artist, previewTextBudget, aMax, textScaleMin)
	if err != nil {
		return nil, err
	}

	bgColor := opaque(bg)
	fgColor := color.RGBA{0, 0, 0, 255}
	if colorx.Luminance(bg) <= 0.5 {
		fgColor = color.RGBA{255, 255, 255, 255}
	}

	// Rasterize both lines as coverage, then threshold to two tones.
	mask := image.NewAlpha(image.Rect(0, 0, PreviewWidth, PreviewHeight))
	if err := drawLine(mask, title, previewMarginX, titleCellTop, titleScale); err != nil {
		return nil, err
	}
	if err := drawLine(mask, artistLine, previewMarginX, artistCellTop, artistScale); err != nil {
		return nil, err
	}

	img := image.NewRGBA(image.Rect(0, 0, PreviewWidth, PreviewHeight))
	for y := 0; y < PreviewHeight; y++ {
		for x := 0; x < PreviewWidth; x++ {
			c := bgColor
			if mask.AlphaAt(x, y).A >= 128 {
				c = fgColor
			}
			img.SetRGBA(x, y, c)
		}
	}
	return img, nil
}

// WritePreviewPNG renders the preview for bg, song, and artist and
// writes it to w as a PNG.
func WritePreviewPNG(w io.Writer, bg color.Color, song, artist string) error {
	img, err := RenderPreview(bg, song, artist)
	if err != nil {
		return err
	}
	return Encode(w, img)
}

// drawLine draws one sanitized line with its top-left cell at (x, y),
// at an integer scale of the 12 px font.
func drawLine(dst *image.Alpha, line string, x, y, scale int) error {
	face, err := newFace(fontSize * float64(scale))
	if err != nil {
		return err
	}
	(&font.Drawer{
		Dst:  dst,
		Src:  image.White,
		Face: face,
		Dot:  fixed.Point26_6{X: fixed.I(x), Y: fixed.I(y + 10*scale)},
	}).DrawString(line)
	return nil
}

// isBlank reports whether s contains no drawable characters.
func isBlank(s string) bool {
	return sanitize(s) == ""
}
