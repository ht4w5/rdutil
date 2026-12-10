// Command syringe generates a Rhythm Doctor syringe icon (19×15 PNG)
// in the current directory.
//
// Usage:
//
//	syringe <bg-color> <character>
//
// The background color is hex RGB, with or without a leading '#'
// (#RRGGBB or #RGB). The character must be a single rune with a glyph
// in the embedded Fusion Pixel Font. The icon is written to
// syringe.png, overwriting any existing file.
package main

import (
	"fmt"
	"image/color"
	"os"

	"github.com/ht4w5/rdutil/pkg/syringe"
)

const outputName = "syringe.png"

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		fmt.Fprintln(os.Stderr, "usage: syringe <bg-color> <character>")
		os.Exit(1)
	}
}

func run(args []string) error {
	if len(args) != 2 {
		return fmt.Errorf("want 2 arguments, got %d", len(args))
	}
	bg, err := parseColor(args[0])
	if err != nil {
		return err
	}
	r := []rune(args[1])
	if len(r) != 1 {
		return fmt.Errorf("character must be a single rune, got %q", args[1])
	}

	f, err := os.Create(outputName)
	if err != nil {
		return err
	}
	if err := syringe.WritePNG(f, bg, r[0]); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}

// parseColor parses hex RGB: #RRGGBB, RRGGBB, #RGB, or RGB.
func parseColor(s string) (color.RGBA, error) {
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
