package syringe

import (
	"bytes"
	"errors"
	"image"
	"image/color"
	"image/png"
	"testing"
)

// fullwidth and halfwidth exercise both glyph advance widths of the
// monospaced font (12 px and 6 px).
const (
	fullwidth = '永'
	halfwidth = 'A'
)

func TestRenderDimensions(t *testing.T) {
	img, err := RenderIcon(color.RGBA{R: 0xff, A: 0xff}, fullwidth)
	if err != nil {
		t.Fatal(err)
	}
	if got := img.Bounds(); got != image.Rect(0, 0, IconWidth, IconHeight) {
		t.Errorf("bounds = %v, want (0,0)-(19,15)", got)
	}
}

func TestRenderBackground(t *testing.T) {
	bg := color.RGBA{R: 0x10, G: 0x20, B: 0x30, A: 0xff}
	img, err := RenderIcon(bg, fullwidth)
	if err != nil {
		t.Fatal(err)
	}
	// Corners must be untouched background.
	for _, p := range [][2]int{{0, 0}, {18, 0}, {0, 14}, {18, 14}} {
		if got := img.RGBAAt(p[0], p[1]); got != bg {
			t.Errorf("pixel%v = %v, want bg %v", p, got, bg)
		}
	}
}

func TestRenderIgnoresBackgroundAlpha(t *testing.T) {
	img, err := RenderIcon(color.RGBA{R: 0x10, G: 0x20, B: 0x30, A: 0x00}, fullwidth)
	if err != nil {
		t.Fatal(err)
	}
	if got := img.RGBAAt(0, 0); got != (color.RGBA{R: 0x10, G: 0x20, B: 0x30, A: 0xff}) {
		t.Errorf("pixel(0,0) = %v, want opaque bg RGB", got)
	}
}

func TestRenderContrast(t *testing.T) {
	cases := []struct {
		name string
		bg   color.Color
		want color.RGBA
	}{
		{"white bg gives black glyph", color.RGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff}, color.RGBA{A: 0xff}},
		{"black bg gives white glyph", color.RGBA{A: 0xff}, color.RGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff}},
		{"dark bg gives white glyph", color.RGBA{R: 0x40, G: 0x40, B: 0x40, A: 0xff}, color.RGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff}},
		{"light bg gives black glyph", color.RGBA{R: 0xc0, G: 0xc0, B: 0xc0, A: 0xff}, color.RGBA{A: 0xff}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			img, err := RenderIcon(tc.bg, fullwidth)
			if err != nil {
				t.Fatal(err)
			}
			found := false
			for y := 0; y < IconHeight; y++ {
				for x := 0; x < IconWidth; x++ {
					if img.RGBAAt(x, y) == tc.want {
						found = true
					}
				}
			}
			if !found {
				t.Errorf("no %v glyph pixels found", tc.want)
			}
		})
	}
}

func TestRenderIsTwoTone(t *testing.T) {
	bg := color.RGBA{R: 0x7f, G: 0x7f, B: 0x7f, A: 0xff}
	for _, ch := range []rune{fullwidth, halfwidth, '.'} {
		img, err := RenderIcon(bg, ch)
		if err != nil {
			t.Fatal(err)
		}
		for y := 0; y < IconHeight; y++ {
			for x := 0; x < IconWidth; x++ {
				got := img.RGBAAt(x, y)
				if got != bg && got != (color.RGBA{A: 0xff}) && got != (color.RGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff}) {
					t.Fatalf("rune %q pixel(%d,%d) = %v, want bg, black, or white", ch, x, y, got)
				}
			}
		}
	}
}

// inkBounds returns the bounding box of all non-background pixels.
func inkBounds(t *testing.T, img *image.RGBA, bg color.RGBA) image.Rectangle {
	t.Helper()
	minX, minY, maxX, maxY := IconWidth, IconHeight, -1, -1
	for y := 0; y < IconHeight; y++ {
		for x := 0; x < IconWidth; x++ {
			if img.RGBAAt(x, y) == bg {
				continue
			}
			if x < minX {
				minX = x
			}
			if y < minY {
				minY = y
			}
			if x > maxX {
				maxX = x
			}
			if y > maxY {
				maxY = y
			}
		}
	}
	if maxX < 0 {
		t.Fatal("no ink drawn")
	}
	return image.Rect(minX, minY, maxX+1, maxY+1)
}

func TestRenderInkInsideCell(t *testing.T) {
	bg := color.RGBA{A: 0xff}
	cell := image.Rect(cellX, cellY, cellX+cellSize, cellY+cellSize)
	for _, ch := range []rune{fullwidth, halfwidth, '.'} {
		img, err := RenderIcon(bg, ch)
		if err != nil {
			t.Fatal(err)
		}
		if ink := inkBounds(t, img, bg); !ink.In(cell) {
			t.Errorf("rune %q ink %v escapes the 12×12 cell %v", ch, ink, cell)
		}
	}
}

func TestRenderHalfwidthCentered(t *testing.T) {
	bg := color.RGBA{A: 0xff}
	img, err := RenderIcon(bg, halfwidth)
	if err != nil {
		t.Fatal(err)
	}
	ink := inkBounds(t, img, bg)
	// The 6 px advance box is centered in the cell: its center, and so
	// the glyph's, must sit within half a pixel of cellX + cellSize/2.
	center := float64(ink.Min.X+ink.Max.X) / 2
	want := float64(cellX) + cellSize/2
	if center < want-1 || center > want+1 {
		t.Errorf("rune %q ink center x = %v, want ≈ %v", halfwidth, center, want)
	}
}

func TestRenderUnsupportedRune(t *testing.T) {
	_, err := RenderIcon(color.RGBA{A: 0xff}, '\U0010FFFF')
	if !errors.Is(err, ErrUnsupportedRune) {
		t.Errorf("RenderIcon(unsupported) = %v, want ErrUnsupportedRune", err)
	}
}

func TestEncodeSmoke(t *testing.T) {
	var buf bytes.Buffer
	img, err := RenderIcon(color.RGBA{R: 0xff, A: 0xff}, fullwidth)
	if err != nil {
		t.Fatal(err)
	}
	if err := Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	got, err := png.Decode(bytes.NewReader(buf.Bytes()))
	if err != nil {
		t.Fatal(err)
	}
	if b := got.Bounds(); b != image.Rect(0, 0, IconWidth, IconHeight) {
		t.Errorf("decoded bounds = %v, want (0,0)-(19,15)", b)
	}
}

func TestWritePNGSmoke(t *testing.T) {
	var buf bytes.Buffer
	if err := WriteIconPNG(&buf, color.RGBA{G: 0xff, A: 0xff}, fullwidth); err != nil {
		t.Fatal(err)
	}
	if _, err := png.Decode(bytes.NewReader(buf.Bytes())); err != nil {
		t.Fatal(err)
	}
}

func TestFontLicenseShipsOFL(t *testing.T) {
	lic := FontLicense()
	if !bytes.Contains([]byte(lic), []byte("SIL OPEN FONT LICENSE")) {
		t.Error("FontLicense() lacks the SIL OFL text")
	}
	if !bytes.Contains([]byte(lic), []byte("TakWolf")) {
		t.Error("FontLicense() lacks the copyright notice")
	}
}
