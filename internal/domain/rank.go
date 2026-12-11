package domain

import "fmt"

// Presets return descriptions ordered S, A, B, C, D, F.
// SetRankDescriptions flips them when writing to the level (JSON stores F..S).
type RankPreset func(l *Level) ([6]string, error)

var rankPresets map[string]RankPreset

func GetRankPreset(preset string) (ok bool, rp RankPreset) {
	rp, ok = rankPresets[preset]
	return
}

func init() {
	rankPresets = make(map[string]RankPreset)
	rankPresets["simple"] = RankPresetSimple
	rankPresets["mistakes"] = RankPresetMistakes
}

func RankPresetSimple(*Level) ([6]string, error) {
	return [6]string{
		"S",
		"A",
		"B",
		"C",
		"D",
		"F",
	}, nil
}

func RankPresetMistakes(l *Level) ([6]string, error) {
	var result [6]string
	rankMaxMistakes, err := l.GetRankMaxMistakes()
	if err != nil {
		return result, fmt.Errorf("get level rank max mistakes: %w", err)
	}

	if rankMaxMistakes[3] <= 0 {
		return result, fmt.Errorf("invalid A rank max mistakes: %d", rankMaxMistakes[3])
	}

	if rankMaxMistakes[0] <= rankMaxMistakes[1] ||
		rankMaxMistakes[1] <= rankMaxMistakes[2] ||
		rankMaxMistakes[2] <= rankMaxMistakes[3] {
		return result, fmt.Errorf("invalid rank max mistakes order: %v", rankMaxMistakes)
	}

	// S
	result[0] = "0 mistakes"
	// A
	result[1] = fmt.Sprintf("%d~%d mistakes", 1, rankMaxMistakes[3])
	// B
	result[2] = fmt.Sprintf("%d~%d mistakes", rankMaxMistakes[3]+1, rankMaxMistakes[2])
	// C
	result[3] = fmt.Sprintf("%d~%d mistakes", rankMaxMistakes[2]+1, rankMaxMistakes[1])
	// D
	result[4] = fmt.Sprintf("%d~%d mistakes", rankMaxMistakes[1]+1, rankMaxMistakes[0])
	// F
	result[5] = fmt.Sprintf("%d+ mistakes", rankMaxMistakes[0]+1)

	return result, nil
}
