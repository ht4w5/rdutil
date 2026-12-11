package colorx

import (
	"image/color"
	"testing"
)

func TestParseColor(t *testing.T) {
	tests := []struct {
		name string
		s    string
		want color.RGBA
	}{
		{"hash RRGGBB", "#336699", color.RGBA{0x33, 0x66, 0x99, 0xff}},
		{"no hash RRGGBB", "336699", color.RGBA{0x33, 0x66, 0x99, 0xff}},
		{"hash RGB", "#369", color.RGBA{0x33, 0x66, 0x99, 0xff}},
		{"no hash RGB", "369", color.RGBA{0x33, 0x66, 0x99, 0xff}},
		{"uppercase", "#AABBCC", color.RGBA{0xaa, 0xbb, 0xcc, 0xff}},
		{"mixed case", "#aBcDeF", color.RGBA{0xab, 0xcd, 0xef, 0xff}},
		{"lowercase", "#abcdef", color.RGBA{0xab, 0xcd, 0xef, 0xff}},
		{"black", "#000000", color.RGBA{0, 0, 0, 0xff}},
		{"white", "#ffffff", color.RGBA{0xff, 0xff, 0xff, 0xff}},
		{"short black", "#000", color.RGBA{0, 0, 0, 0xff}},
		{"short white", "#fff", color.RGBA{0xff, 0xff, 0xff, 0xff}},
		{"red", "#ff0000", color.RGBA{0xff, 0, 0, 0xff}},
		{"green", "#00ff00", color.RGBA{0, 0xff, 0, 0xff}},
		{"blue", "#0000ff", color.RGBA{0, 0, 0xff, 0xff}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseColor(tt.s)
			if err != nil {
				t.Fatalf("parseColor(%q) returned error: %v", tt.s, err)
			}
			if got != tt.want {
				t.Errorf("parseColor(%q) = %v, want %v", tt.s, got, tt.want)
			}
		})
	}
}

func TestParseColorInvalid(t *testing.T) {
	tests := []struct {
		name string
		s    string
	}{
		{"empty", ""},
		{"only hash", "#"},
		{"too short", "#12"},
		{"four digits", "#1234"},
		{"five digits", "#12345"},
		{"seven digits", "#1234567"},
		{"non-hex letters", "#gggggg"},
		{"non-hex digit", "#12345g"},
		{"word", "red"},
		{"whitespace", "#ff ff"},
		{"leading space", " #fff"},
		{"trailing newline", "#fff\n"},
		{"unicode", "#фы"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseColor(tt.s)
			if err == nil {
				t.Fatalf("parseColor(%q) = %v, want error", tt.s, got)
			}
			if got != (color.RGBA{}) {
				t.Errorf("parseColor(%q) on error = %v, want zero value", tt.s, got)
			}
		})
	}
}
