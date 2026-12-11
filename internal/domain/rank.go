package domain

import "fmt"

// F, D, C, B, A, S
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
		"F",
		"D",
		"C",
		"B",
		"A",
		"S",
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

	// F
	result[0] = fmt.Sprintf("%d+ mistakes", rankMaxMistakes[0]+1)
	// D
	result[1] = fmt.Sprintf("%d~%d mistakes", rankMaxMistakes[1]+1, rankMaxMistakes[0])
	// C
	result[2] = fmt.Sprintf("%d~%d mistakes", rankMaxMistakes[2]+1, rankMaxMistakes[1])
	// B
	result[3] = fmt.Sprintf("%d~%d mistakes", rankMaxMistakes[3]+1, rankMaxMistakes[2])
	// A
	result[4] = fmt.Sprintf("%d~%d mistakes", 1, rankMaxMistakes[3])
	// S
	result[5] = "0 mistakes"

	return result, nil
}
