package colorx

import "image/color"

// Hue returns c's hue as a float64 in [0, 1), where 0 = 0° (red),
// 1/3 = 120° (green), 2/3 = 240° (blue), wrapping back to red at 1.
//
// Achromatic colors (black, white, gray, or fully transparent) have no
// defined hue and return 0.
func Hue(c color.Color) float64 {
	// RGBA() returns 16-bit alpha-premultiplied channels.
	r, g, b, a := c.RGBA()
	if a == 0 {
		return 0
	}
	if a != 0xffff {
		// Un-premultiply, guarding against rounding overshoot.
		r = clamp16(r * 0xffff / a)
		g = clamp16(g * 0xffff / a)
		b = clamp16(b * 0xffff / a)
	}

	rf, gf, bf := float64(r)/65535, float64(g)/65535, float64(b)/65535
	max := max3(rf, gf, bf)
	min := min3(rf, gf, bf)
	d := max - min
	if d == 0 {
		return 0
	}

	var h float64
	switch max {
	case rf:
		h = (gf - bf) / d
		if h < 0 {
			h += 6
		}
	case gf:
		h = (bf-rf)/d + 2
	default: // bf
		h = (rf-gf)/d + 4
	}
	return h / 6
}

func clamp16(v uint32) uint32 {
	if v > 0xffff {
		return 0xffff
	}
	return v
}

func max3(a, b, c float64) float64 {
	if b > a {
		a = b
	}
	if c > a {
		a = c
	}
	return a
}

func min3(a, b, c float64) float64 {
	if b < a {
		a = b
	}
	if c < a {
		a = c
	}
	return a
}
