package jsonx

import "testing"

func TestSanitizeJSON(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string
	}{
		{
			name: "valid json untouched",
			in:   `{"a": [1, 2], "b": {"c": 3}}`,
			want: `{"a": [1, 2], "b": {"c": 3}}`,
		},
		{
			name: "BOM stripped",
			in:   "\ufeff{\"a\": 1}",
			want: `{"a": 1}`,
		},
		{
			name: "trailing comma in object",
			in:   "{ \"a\": 1, }",
			want: `{ "a": 1 }`,
		},
		{
			name: "trailing comma in array",
			in:   "[1, 2, ]",
			want: `[1, 2 ]`,
		},
		{
			name: "trailing commas nested",
			in:   "{ \"a\": [ { \"b\": 1, }, ], }",
			want: `{ "a": [ { "b": 1 } ] }`,
		},
		{
			name: "comma inside string kept",
			in:   `{ "s": "text, } more, ] end", "t": 1, }`,
			want: `{ "s": "text, } more, ] end", "t": 1 }`,
		},
		{
			name: "escaped quote in string kept",
			in:   `{ "s": "say \", }\" ok", "t": 2, }`,
			want: `{ "s": "say \", }\" ok", "t": 2 }`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := string(SanitizeJSON([]byte(tt.in)))
			if got != tt.want {
				t.Errorf("SanitizeJSON(%q)\n got: %q\nwant: %q", tt.in, got, tt.want)
			}
		})
	}
}
