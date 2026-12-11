// Command syringe generates Rhythm Doctor level artwork in the current
// directory: either a syringe icon (19×15 PNG) or a preview image
// (1280×720 PNG).
//
// Usage:
//
//	syringe icon <bg-color> <character>
//	syringe preview <bg-color> <song> <artist>
//
// The background color is hex RGB, with or without a leading '#'
// (#RRGGBB or #RGB). The character must be a single rune with a glyph
// in the embedded Fusion Pixel Font; song and artist are single lines of
// text. The icon is written to syringe.png and the preview to
// preview.png, overwriting any existing file.
package main

import (
	"fmt"
	"io"
	"os"

	"github.com/ht4w5/rdutil/pkg/colorx"
	"github.com/ht4w5/rdutil/pkg/syringe"
)

const (
	iconOutput    = "syringe.png"
	previewOutput = "preview.png"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		fmt.Fprintln(os.Stderr, "usage: syringe icon <bg-color> <character>")
		fmt.Fprintln(os.Stderr, "       syringe preview <bg-color> <song> <artist>")
		os.Exit(1)
	}
}

func run(args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("want a mode: icon or preview")
	}
	switch args[0] {
	case "icon":
		return runIcon(args[1:])
	case "preview":
		return runPreview(args[1:])
	default:
		return fmt.Errorf("unknown mode %q: want icon or preview", args[0])
	}
}

func runIcon(args []string) error {
	if len(args) != 2 {
		return fmt.Errorf("icon: want 2 arguments, got %d", len(args))
	}
	bg, err := colorx.ParseColor(args[0])
	if err != nil {
		return err
	}
	r := []rune(args[1])
	if len(r) != 1 {
		return fmt.Errorf("character must be a single rune, got %q", args[1])
	}
	return writePNG(iconOutput, func(w io.Writer) error {
		return syringe.WriteIconPNG(w, bg, r[0])
	})
}

func runPreview(args []string) error {
	if len(args) != 3 {
		return fmt.Errorf("preview: want 3 arguments, got %d", len(args))
	}
	bg, err := colorx.ParseColor(args[0])
	if err != nil {
		return err
	}
	return writePNG(previewOutput, func(w io.Writer) error {
		return syringe.WritePreviewPNG(w, bg, args[1], args[2])
	})
}

// writePNG creates name in the current directory and writes the PNG
// through f, closing the file on every path.
func writePNG(name string, f func(io.Writer) error) error {
	file, err := os.Create(name)
	if err != nil {
		return err
	}
	if err := f(file); err != nil {
		file.Close()
		return err
	}
	return file.Close()
}
