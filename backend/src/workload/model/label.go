package model

import (
	"errors"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

// ラベルの上限。
const (
	// maxLabels は、利用者がワークロード 1 つに付けられる数。
	maxLabels = 10
	// maxLabelLength は、ラベル 1 つの長さ(文字数)。
	maxLabelLength = 30
)

// Label は、ワークロードのラベル 1 つ。
type Label struct {
	// Name は、画面に出す文字。
	Name string `json:"name"`
	// System は、システムが付けたものか(利用者は外せない)。
	System bool `json:"system"`
}

// ErrInvalidLabel は、ラベルの形か数が正しくないとき。
var ErrInvalidLabel = errors.New("ラベルは 30 文字以内で、10 個まで付けられます。システムのラベルと同じ名前は使えません")

// reservedLabel は、システムが使う名前か(利用者は付けられない。紛らわしいため)。
func reservedLabel(name string) bool {
	switch name {
	case "GitHub", "テンプレート", "イメージ", "データベース", "公開中":
		return true
	}
	return false
}

// NormalizeLabels は、利用者が送ったラベルを、前後の空白を除き、重なりを除いて返す。
func NormalizeLabels(names []string) ([]string, error) {
	result := []string{}
	for _, name := range names {
		name = strings.TrimSpace(name)
		if name == "" || slices.Contains(result, name) {
			continue
		}
		if utf8.RuneCountInString(name) > maxLabelLength || strings.ContainsFunc(name, unicode.IsControl) || reservedLabel(name) {
			return nil, ErrInvalidLabel
		}
		result = append(result, name)
	}
	if len(result) > maxLabels {
		return nil, ErrInvalidLabel
	}
	return result, nil
}

// LabelsFor は、システムのラベル(中身の種類、データベース、公開中)の後に、利用者のラベルを並べる。
func LabelsFor(origin Origin, database bool, published bool, user []string) []Label {
	kinds := map[string]string{OriginGitHub: "GitHub", OriginTemplate: "テンプレート", OriginImage: "イメージ"}
	labels := []Label{{Name: kinds[origin.Kind], System: true}}
	if database {
		labels = append(labels, Label{Name: "データベース", System: true})
	}
	if published {
		labels = append(labels, Label{Name: "公開中", System: true})
	}
	for _, name := range user {
		labels = append(labels, Label{Name: name})
	}
	return labels
}
