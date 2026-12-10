package colorx

import "image/color"

// Luminance returns c's Rec. 709 relative luminance computed from the
// gamma-encoded sRGB channels, as a float64 in [0, 1], where 0 = black
// and 1 = white.
//
// The alpha channel is ignored; a partially transparent color is
// un-premultiplied and its RGB treated as-is.
func Luminance(c color.Color) float64 {
	// RGBA() returns 16-bit alpha-premultiplied channels.
	r, g, b, a := c.RGBA()
	if a != 0 && a != 0xffff {
		// Un-premultiply, guarding against rounding overshoot.
		r = clamp16(r * 0xffff / a)
		g = clamp16(g * 0xffff / a)
		b = clamp16(b * 0xffff / a)
	}
	return (0.2126*float64(r) + 0.7152*float64(g) + 0.0722*float64(b)) / 0xffff
}
