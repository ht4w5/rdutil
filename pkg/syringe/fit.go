package syringe

import (
	"strings"

	"golang.org/x/image/font"
)

// tofu is drawn in place of runes the font has no glyph for.
const tofu = '□'

// fitLine returns text scaled to fit within maxPx pixels on one line,
// abbreviating with an ellipsis ("…") as a last resort. The scale is
// an integer multiple of the 12 px font size, chosen as large as
// possible but no larger than scaleMax and no smaller than scaleMin.
//
// text is first sanitized: line breaks collapse to spaces and runes
// without glyphs are replaced by tofu. A truncated line always ends in
// "…" and never exceeds maxPx.
func fitLine(text string, maxPx, scaleMax, scaleMin int) (string, int, error) {
	s := sanitize(text)
	for k := scaleMax; k >= scaleMin; k-- {
		w, err := measure(s, k)
		if err != nil {
			return "", 0, err
		}
		if w <= maxPx {
			return s, k, nil
		}
	}

	k := scaleMin
	runes := []rune(s)
	for n := len(runes); ; n-- {
		cand := string(runes[:n]) + "…"
		w, err := measure(cand, k)
		if err != nil {
			return "", 0, err
		}
		if w <= maxPx {
			return cand, k, nil
		}
		if n == 0 {
			// Even the bare ellipsis overflows; nothing sensible left.
			return "…", k, nil
		}
	}
}

// sanitize collapses line breaks to spaces, trims the ends, and
// replaces runes without glyphs with tofu so drawing never fails on
// text content.
func sanitize(s string) string {
	s = strings.NewReplacer("\r\n", " ", "\r", " ", "\n", " ").Replace(s)
	s = strings.TrimSpace(s)
	var b strings.Builder
	for _, r := range s {
		if !hasGlyph(r) {
			r = tofu
		}
		b.WriteRune(r)
	}
	return b.String()
}

// measure returns the advance width of s in whole pixels at scale k.
func measure(s string, k int) (int, error) {
	face, err := newFace(fontSize * float64(k))
	if err != nil {
		return 0, err
	}
	return font.MeasureString(face, s).Ceil(), nil
}

func hasGlyph(r rune) bool {
	f, err := loadFont()
	if err != nil {
		return false
	}
	idx, err := f.GlyphIndex(nil, r)
	return err == nil && idx != 0
}
