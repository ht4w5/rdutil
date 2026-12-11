package jsonx

import "bytes"

var jsonBOM = []byte("\xef\xbb\xbf")

// SanitizeJSON makes lenient JSON (such as level files emitted by the Rhythm
// Doctor editor) parseable by strict JSON parsers: it strips a leading UTF-8
// BOM and removes trailing commas in objects and arrays. Commas inside
// strings are left untouched.
func SanitizeJSON(b []byte) []byte {
	b = bytes.TrimPrefix(b, jsonBOM)

	var drop []int // indices of trailing commas to remove
	inString, escaped := false, false
	for i := 0; i < len(b); i++ {
		c := b[i]
		if inString {
			switch {
			case escaped:
				escaped = false
			case c == '\\':
				escaped = true
			case c == '"':
				inString = false
			}
			continue
		}
		switch c {
		case '"':
			inString = true
		case ',':
			j := i + 1
			for j < len(b) && isJSONSpace(b[j]) {
				j++
			}
			if j < len(b) && (b[j] == '}' || b[j] == ']') {
				drop = append(drop, i)
			}
		}
	}
	if len(drop) == 0 {
		return b
	}
	out := make([]byte, 0, len(b)-len(drop))
	prev := 0
	for _, i := range drop {
		out = append(out, b[prev:i]...)
		prev = i + 1
	}
	return append(out, b[prev:]...)
}

func isJSONSpace(c byte) bool {
	return c == ' ' || c == '\t' || c == '\n' || c == '\r'
}
