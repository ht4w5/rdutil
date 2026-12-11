package colorx

import (
	"image/color"
	"testing"
)

func TestIsGrayscale(t *testing.T) {
	tests := []struct {
		name       string
		c          color.Color
		want       bool
		brightness float64
	}{
		{"black", color.RGBA{0, 0, 0, 255}, true, 0},
		{"white", color.RGBA{255, 255, 255, 255}, true, 1},
		{"mid gray", color.RGBA{128, 128, 128, 255}, true, 128.0 / 255},
		{"transparent gray", color.RGBA{64, 64, 64, 0}, true, 0},
		{"red", color.RGBA{255, 0, 0, 255}, false, 0},
		{"near gray", color.RGBA{128, 128, 130, 255}, false, 0},
		{"almost gray (tolerance)", color.RGBA{128, 128, 129, 255}, true, 385.0 / 3 / 255},
		{"gray color model", color.Gray{Y: 42}, true, 42.0 / 255},
		{"named color", color.NRGBA{200, 200, 200, 255}, true, 200.0 / 255},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, brightness := IsGrayscale(tt.c)
			if got != tt.want {
				t.Errorf("IsGrayscale(%v) = %v, want %v", tt.c, got, tt.want)
			}
			if brightness != tt.brightness {
				t.Errorf("IsGrayscale(%v) brightness = %v, want %v", tt.c, brightness, tt.brightness)
			}
		})
	}
}
