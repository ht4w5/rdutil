package domain

import (
	"image/color"

	"github.com/ht4w5/rdutil/pkg/colorx"
)

func DeriveLevelColors(c color.Color) (value float64, grayscale bool) {
	if grayscale, brightness := colorx.IsGrayscale(c); grayscale {
		return brightness, true
	}
	return colorx.Hue(c), false
}
