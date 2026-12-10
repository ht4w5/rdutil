package syringe

import (
	"bytes"
	"errors"
	"image"
	"image/color"
	"image/png"
	"strings"
	"testing"
)

func TestFitLine(t *testing.T) {
	budget := previewTextBudget
	cases := []struct {
		name     string
		text     string
		maxPx    int
		scaleMax int
		wantText string
		wantSk   int
	}{
		{"title fits at 10", "テストタイトル", budget, titleScaleMax, "テストタイトル", 10},
		{"artist fits at 5", "テスト", budget, artistScaleMax, "テスト", 5},
		{"halfwidth fits at 10", "Hello, World!", budget, titleScaleMax, "Hello, World!", 10},
		{
			"shrinks to fit",
			strings.Repeat("永", 20), // 20×12×k ≤ budget ⇒ k = 4
			budget, titleScaleMax, strings.Repeat("永", 20), 4,
		},
		{
			"abbreviates when even 2× overflows",
			strings.Repeat("永", 100), // 100×24 = 2400 > budget; n×24+24 ≤ 1050 ⇒ n ≤ 42
			budget, titleScaleMax, strings.Repeat("永", 42) + "…", 2,
		},
		{"line breaks collapse", "テスト\nタイトル", budget, titleScaleMax, "テスト タイトル", 10},
		{"unsupported runes become tofu", "😀", budget, titleScaleMax, "□", 10},
		{"no truncation when scaleMax == scaleMin", "テスト", budget, textScaleMin, "テスト", 2},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, sk, err := fitLine(tc.text, tc.maxPx, tc.scaleMax, textScaleMin)
			if err != nil {
				t.Fatal(err)
			}
			if got != tc.wantText {
				t.Errorf("text = %q, want %q", got, tc.wantText)
			}
			if sk != tc.wantSk {
				t.Errorf("scale = %d, want %d", sk, tc.wantSk)
			}
			w, err := measure(got, sk)
			if err != nil {
				t.Fatal(err)
			}
			if w > tc.maxPx {
				t.Errorf("fitted width %d exceeds budget %d", w, tc.maxPx)
			}
		})
	}
}

func TestRenderPreviewDimensions(t *testing.T) {
	img, err := RenderPreview(color.RGBA{R: 0xb2, G: 0xb2, B: 0xb2, A: 0xff}, "テストタイトル", "テスト")
	if err != nil {
		t.Fatal(err)
	}
	if got := img.Bounds(); got != image.Rect(0, 0, PreviewWidth, PreviewHeight) {
		t.Errorf("bounds = %v, want (0,0)-(1280,720)", got)
	}
}

func TestRenderPreviewEmptyText(t *testing.T) {
	bg := color.RGBA{A: 0xff}
	if _, err := RenderPreview(bg, "", "テスト"); !errors.Is(err, ErrEmptyText) {
		t.Errorf("empty song: err = %v, want ErrEmptyText", err)
	}
	if _, err := RenderPreview(bg, "テストタイトル", "  "); !errors.Is(err, ErrEmptyText) {
		t.Errorf("blank artist: err = %v, want ErrEmptyText", err)
	}
}

func TestRenderPreviewContrast(t *testing.T) {
	cases := []struct {
		name string
		bg   color.Color
		want color.RGBA
	}{
		{"white bg gives black text", color.RGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff}, color.RGBA{A: 0xff}},
		{"black bg gives white text", color.RGBA{A: 0xff}, color.RGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			img, err := RenderPreview(tc.bg, "テストタイトル", "テスト")
			if err != nil {
				t.Fatal(err)
			}
			found := false
			for y := 0; y < PreviewHeight && !found; y++ {
				for x := 0; x < PreviewWidth && !found; x++ {
					found = img.RGBAAt(x, y) == tc.want
				}
			}
			if !found {
				t.Errorf("no %v text pixels found", tc.want)
			}
		})
	}
}

func TestRenderPreviewTwoTone(t *testing.T) {
	bg := color.RGBA{R: 0xb2, G: 0xb2, B: 0xb2, A: 0xff}
	img, err := RenderPreview(bg, "テストタイトル", "テスト")
	if err != nil {
		t.Fatal(err)
	}
	for y := 0; y < PreviewHeight; y++ {
		for x := 0; x < PreviewWidth; x++ {
			got := img.RGBAAt(x, y)
			if got != bg && got != (color.RGBA{A: 0xff}) && got != (color.RGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff}) {
				t.Fatalf("pixel(%d,%d) = %v, want bg, black, or white", x, y, got)
			}
		}
	}
}

func TestRenderPreviewLayout(t *testing.T) {
	bg := color.RGBA{R: 0xb2, G: 0xb2, B: 0xb2, A: 0xff}
	img, err := RenderPreview(bg, "テストタイトル", "テスト")
	if err != nil {
		t.Fatal(err)
	}
	minX, minY, maxX, maxY := PreviewWidth, PreviewHeight, -1, -1
	titleRows := 0
	for y := 0; y < PreviewHeight; y++ {
		rowInk := false
		for x := 0; x < PreviewWidth; x++ {
			if img.RGBAAt(x, y) == bg {
				continue
			}
			rowInk = true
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
		if rowInk && y < artistCellTop {
			titleRows++
		}
	}
	if minX < previewMarginX || maxX >= PreviewWidth-previewMarginX {
		t.Errorf("ink x range %d..%d escapes margins %d..%d", minX, maxX, previewMarginX, PreviewWidth-previewMarginX-1)
	}
	// Title at scale 10 has 11 ink rows of 10 px each (measured from
	// the reference).
	if titleRows != 110 {
		t.Errorf("title ink rows = %d, want 110 (11 rows at scale 10)", titleRows)
	}
	if minY < titleCellTop || maxY >= artistCellTop+12*artistScaleMax {
		t.Errorf("ink y range %d..%d outside expected band", minY, maxY)
	}
}

func TestWritePreviewPNGSmoke(t *testing.T) {
	var buf bytes.Buffer
	if err := WritePreviewPNG(&buf, color.RGBA{R: 0xb2, G: 0xb2, B: 0xb2, A: 0xff}, "テストタイトル", "テスト"); err != nil {
		t.Fatal(err)
	}
	got, err := png.Decode(bytes.NewReader(buf.Bytes()))
	if err != nil {
		t.Fatal(err)
	}
	if b := got.Bounds(); b != image.Rect(0, 0, PreviewWidth, PreviewHeight) {
		t.Errorf("decoded bounds = %v, want (0,0)-(1280,720)", b)
	}
}
