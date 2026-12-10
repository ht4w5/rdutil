package syringe

import (
	_ "embed"
	"fmt"
	"image"
	"sync"

	"golang.org/x/image/font"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/font/sfnt"
	"golang.org/x/image/math/fixed"
)

// fontTTF is the Fusion Pixel Font 12px monospaced, zh-Hant glyphs,
// pinned to release 2026.10.25. See THIRD-PARTY-NOTICES.md.
//
//go:embed fonts/fusion-pixel-12px-monospaced-zh_hant.ttf
var fontTTF []byte

// fontOFL is the font's copyright notice and SIL OFL 1.1 license text,
// which must accompany redistributed copies of the font software.
//
//go:embed fonts/OFL.txt
var fontOFL string

// FontLicense returns the embedded Fusion Pixel Font copyright notice
// and SIL Open Font License 1.1 text. OFL 1.1 condition 2 requires this
// text to be easily viewable by the user of any binary that bundles the
// font.
func FontLicense() string {
	return fontOFL
}

const (
	// fontSize is the only size at which the pixel font rasterizes
	// without anti-aliasing (verified; see package tests).
	fontSize = 12

	// cellSize is the em box of a full-width glyph at fontSize.
	cellSize = 12
)

var (
	fontOnce sync.Once
	fontVal  *sfnt.Font
	fontErr  error
)

func loadFont() (*sfnt.Font, error) {
	fontOnce.Do(func() {
		fontVal, fontErr = opentype.Parse(fontTTF)
	})
	return fontVal, fontErr
}

// newFace returns a face for the embedded font at the given pixel size.
// Only integer multiples of 12 rasterize without anti-aliasing.
func newFace(size float64) (font.Face, error) {
	f, err := loadFont()
	if err != nil {
		return nil, fmt.Errorf("syringe: parse font: %w", err)
	}
	face, err := opentype.NewFace(f, &opentype.FaceOptions{
		Size:    size,
		DPI:     72,
		Hinting: font.HintingFull,
	})
	if err != nil {
		return nil, fmt.Errorf("syringe: new face: %w", err)
	}
	return face, nil
}

// glyphCell rasterizes ch's glyph into a cellSize×cellSize coverage
// mask: 255 = ink, 0 = background. The glyph is centered horizontally
// in the cell (full-width runes advance 12 px, half-width 6 px) with its
// em box aligned to the cell vertically.
//
// It reports an error wrapping ErrUnsupportedRune if the font has no
// glyph for ch.
func glyphCell(ch rune) (*image.Alpha, error) {
	f, err := loadFont()
	if err != nil {
		return nil, err
	}
	if idx, err := f.GlyphIndex(nil, ch); err != nil || idx == 0 {
		return nil, fmt.Errorf("syringe: %q: %w", ch, ErrUnsupportedRune)
	}

	face, err := newFace(fontSize)
	if err != nil {
		return nil, err
	}
	ascent := face.Metrics().Ascent
	advance := font.MeasureString(face, string(ch))
	cell := image.NewAlpha(image.Rect(0, 0, cellSize, cellSize))
	(&font.Drawer{
		Dst:  cell,
		Src:  image.White,
		Face: face,
		Dot: fixed.Point26_6{
			X: (cellSize*64 - advance) / 2,
			Y: ascent,
		},
	}).DrawString(string(ch))
	return cell, nil
}
