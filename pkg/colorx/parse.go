package colorx

import (
	"fmt"
	"image/color"
)

// ParseColor parses hex RGB: #RRGGBB, RRGGBB, #RGB, or RGB.
func ParseColor(s string) (color.RGBA, error) {
	hex := []byte{}
	for i := 0; i < len(s); i++ {
		if s[i] == '#' {
			continue
		}
		if (s[i] < '0' || s[i] > '9') && (s[i] < 'a' || s[i] > 'f') && (s[i] < 'A' || s[i] > 'F') {
			return color.RGBA{}, fmt.Errorf("bad color %q: want #RRGGBB or #RGB", s)
		}
		hex = append(hex, s[i])
	}
	expand := func(c byte) byte {
		if c >= '0' && c <= '9' {
			return c - '0'
		}
		if c >= 'a' && c <= 'f' {
			return c - 'a' + 10
		}
		return c - 'A' + 10
	}
	switch len(hex) {
	case 3:
		return color.RGBA{expand(hex[0]) * 0x11, expand(hex[1]) * 0x11, expand(hex[2]) * 0x11, 0xff}, nil
	case 6:
		return color.RGBA{expand(hex[0])<<4 | expand(hex[1]), expand(hex[2])<<4 | expand(hex[3]), expand(hex[4])<<4 | expand(hex[5]), 0xff}, nil
	default:
		return color.RGBA{}, fmt.Errorf("bad color %q: want #RRGGBB or #RGB", s)
	}
}
