package colorx

import (
	"image/color"
	"math"
	"testing"
)

func approxLum(t *testing.T, got, want float64) {
	t.Helper()
	if math.Abs(got-want) > 1e-9 {
		t.Errorf("Luminance() = %v, want %v", got, want)
	}
}

func TestLuminance(t *testing.T) {
	cases := []struct {
		name string
		c    color.Color
		want float64
	}{
		{"black", color.RGBA{A: 0xff}, 0},
		{"white", color.RGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff}, 1},
		{"red", color.RGBA{R: 0xff, A: 0xff}, 0.2126},
		{"green", color.RGBA{G: 0xff, A: 0xff}, 0.7152},
		{"blue", color.RGBA{B: 0xff, A: 0xff}, 0.0722},
		{"mid gray", color.RGBA{R: 0x80, G: 0x80, B: 0x80, A: 0xff}, 128.0 / 255.0},
		{"transparent", color.RGBA{}, 0},
		{"50% transparent white (premultiplied)", color.RGBA{R: 0x80, G: 0x80, B: 0x80, A: 0x80}, 1},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			approxLum(t, Luminance(tc.c), tc.want)
		})
	}
}

func TestLuminanceIsInRange(t *testing.T) {
	for r := 0; r <= 0xff; r += 0x33 {
		for g := 0; g <= 0xff; g += 0x33 {
			for b := 0; b <= 0xff; b += 0x33 {
				l := Luminance(color.RGBA{uint8(r), uint8(g), uint8(b), 0xff})
				if l < 0 || l > 1 {
					t.Fatalf("Luminance(%v) = %v, want in [0, 1]", color.RGBA{uint8(r), uint8(g), uint8(b), 0xff}, l)
				}
			}
		}
	}
}
