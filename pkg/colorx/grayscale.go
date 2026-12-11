package colorx

import (
	"image/color"
	"math"
)

// IsGrayscale reports whether c is a shade of gray, i.e. its red, green and
// blue components are equal. Comparison is done in 8-bit sRGB space with a
// small tolerance for colors converted from float spaces.
//
// If c is grayscale, brightness is the gray level in [0,1] (0 = black,
// 1 = white). If c is not grayscale, brightness is 0.
func IsGrayscale(c color.Color) (grayscale bool, brightness float64) {
	// NRGBA gives unpremultiplied 8-bit components, so translucent colors
	// compare correctly.
	n := color.NRGBAModel.Convert(c).(color.NRGBA)
	r, g, b := float64(n.R), float64(n.G), float64(n.B)
	const tolerance = 1
	if math.Abs(r-g) > tolerance || math.Abs(g-b) > tolerance {
		return false, 0
	}
	return true, (r + g + b) / 3 / 255
}
