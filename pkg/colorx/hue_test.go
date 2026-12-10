package colorx

import (
	"image/color"
	"math"
	"testing"
)

func approx(t *testing.T, got, want float64) {
	t.Helper()
	if math.Abs(got-want) > 1e-9 {
		t.Errorf("Hue() = %v, want %v", got, want)
	}
}

func TestHue(t *testing.T) {
	cases := []struct {
		name string
		c    color.Color
		want float64
	}{
		{"red", color.RGBA{R: 0xff, A: 0xff}, 0},
		{"green", color.RGBA{G: 0xff, A: 0xff}, 1.0 / 3},
		{"blue", color.RGBA{B: 0xff, A: 0xff}, 2.0 / 3},
		{"yellow", color.RGBA{R: 0xff, G: 0xff, A: 0xff}, 1.0 / 6},
		{"cyan", color.RGBA{G: 0xff, B: 0xff, A: 0xff}, 0.5},
		{"magenta", color.RGBA{R: 0xff, B: 0xff, A: 0xff}, 5.0 / 6},
		{"gray", color.RGBA{R: 0x80, G: 0x80, B: 0x80, A: 0xff}, 0},
		{"black", color.RGBA{A: 0xff}, 0},
		{"transparent", color.RGBA{}, 0},
		{"50% transparent yellow (premultiplied)", color.RGBA{R: 0x80, G: 0x80, A: 0x80}, 1.0 / 6},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			approx(t, Hue(tc.c), tc.want)
		})
	}
}

func TestHueIsInRange(t *testing.T) {
	for _, c := range []color.Color{
		color.RGBA{R: 0x12, G: 0x34, B: 0x56, A: 0xff},
		color.RGBA{R: 0x7f, G: 0x01, B: 0xee, A: 0x40},
		color.NRGBA64{R: 0x1234, G: 0x5678, B: 0x9abc, A: 0xffff},
		color.Gray{Y: 0x40},
	} {
		if h := Hue(c); h < 0 || h >= 1 {
			t.Errorf("Hue(%v) = %v, want in [0,1)", c, h)
		}
	}
}
