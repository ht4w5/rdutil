package domain

import (
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/ht4w5/rdutil/pkg/jsonx"
	"github.com/valyala/fastjson"
)

type Level struct {
	raw   *fastjson.Value
	arena fastjson.Arena
}

func NewLevel(levelBytes []byte) (*Level, error) {
	if levelBytes == nil {
		return nil, errors.New("nil levelJSON")
	}

	v, err := fastjson.ParseBytes(jsonx.SanitizeJSON(levelBytes))
	if err != nil {
		return nil, fmt.Errorf("parse level: %w", err)
	}

	return &Level{
		raw: v,
	}, nil
}

func (l *Level) MarshalTo(dst []byte) []byte {
	return l.raw.MarshalTo(dst)
}

func (l *Level) GetVersion() int {
	return l.raw.Get("settings").GetInt("version")
}

func (l *Level) GetSong() string {
	return string(l.raw.Get("settings").GetStringBytes("song"))
}

func (l *Level) GetArtist() string {
	return string(l.raw.Get("settings").GetStringBytes("artist"))
}

func (l *Level) GetRankMaxMistakes() ([4]int, error) {
	// D, C, B, A
	var result [4]int
	arr := l.raw.Get("settings").GetArray("rankMaxMistakes")
	if len(arr) != 4 {
		return result, fmt.Errorf("settings.rankMaxMistakes: bad array length: %d (expect 4)", len(arr))
	}

	for i, e := range arr {
		n, err := e.Int()
		if err != nil {
			return result, fmt.Errorf("settings.rankMaxMistakes[%d]: not an int", i)
		}
		result[i] = n
	}

	return result, nil
}

func (l *Level) SetArtist(artist string) {
	l.raw.Get("settings").Set("artist", l.arena.NewString(artist))
}

func (l *Level) SetArtistURL(artistURL string) {
	l.raw.Get("settings").Set("artistLinks", l.arena.NewString(artistURL))
}

func (l *Level) SetSong(song string) {
	l.raw.Get("settings").Set("song", l.arena.NewString(song))
}

func (l *Level) SetAuthor(author string) {
	l.raw.Get("settings").Set("author", l.arena.NewString(author))
}

func (l *Level) SetPreviewImage(image string) {
	l.raw.Get("settings").Set("previewImage", l.arena.NewString(image))
}

func (l *Level) SetSyringeIcon(icon string) {
	l.raw.Get("settings").Set("syringeIcon", l.arena.NewString(icon))
}

func (l *Level) SetDescription(desc string) {
	l.raw.Get("settings").Set("description", l.arena.NewString(desc))
}

func (l *Level) SetSongNameHue(hue float64) {
	l.raw.Get("settings").Set("songNameHue", l.arena.NewNumberFloat64(hue))
}

func (l *Level) SetSongLabelGrayscale(yes bool) {
	var v *fastjson.Value
	if yes {
		v = l.arena.NewTrue()
	} else {
		v = l.arena.NewFalse()
	}
	l.raw.Get("settings").Set("songLabelGrayscale", v)
}

func (l *Level) SetTags(tags []string) {
	l.raw.Get("settings").Set("author", l.arena.NewString(strings.Join(tags, ", ")))
}

// A, B, C, D
func (l *Level) SetRankMaxMistakes(m [4]int) error {
	if !slices.IsSorted(m[:]) {
		return fmt.Errorf("max mistakes not ascending")
	}

	if m[0] <= 0 {
		return fmt.Errorf("rank mistakes not greater than 0")
	}

	// D, C, B, A
	v := fastjson.MustParse(fmt.Sprintf("[%d,%d,%d,%d]", m[3], m[2], m[1], m[0]))
	l.raw.Get("settings").Set("rankMaxMistakes", v)
	return nil
}

// S, A, B, C, D, F
func (l *Level) SetRankDescriptions(d [6]string) error {
	// F, D, C, B, A, S
	v, err := fastjson.Parse(fmt.Sprintf(
		`[%q,%q,%q,%q,%q,%q]`,
		d[5], d[4], d[3], d[2], d[1], d[0],
	))
	if err != nil {
		return fmt.Errorf("parse rank descriptions: %w", err)
	}

	l.raw.Get("settings").Set("rankDescription", v)
	return nil
}
