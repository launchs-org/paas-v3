package model

import (
	"slices"
	"strings"
	"testing"
)

func TestNormalizeLabels(test *testing.T) {
	got, normalizeError := NormalizeLabels([]string{" 本番 ", "本番", "", "api"})
	if normalizeError != nil || !slices.Equal(got, []string{"本番", "api"}) {
		test.Fatalf("空白と重なりを除くはずです: %v %v", got, normalizeError)
	}
	bad := map[string][]string{
		"長すぎる":    {strings.Repeat("あ", 31)},
		"システムの名前": {"GitHub"},
		"制御文字":    {"a\nb"},
		"11 個":    {"1", "2", "3", "4", "5", "6", "7", "8", "9", "10", "11"},
	}
	for name, input := range bad {
		if _, got := NormalizeLabels(input); got == nil {
			test.Errorf("%s は断るはずです", name)
		}
	}
}
