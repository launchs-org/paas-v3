// Package ids は、ID(UUID)の形の確認と、新しい ID の作成を持つ。
package ids

import "github.com/google/uuid"

// Valid は、文字列が UUID の形かを返す。URL の ID が不正なときに、DB の型エラー(500)にせず 404 にするために使う。
func Valid(text string) bool {
	_, parseError := uuid.Parse(text)
	return parseError == nil
}

// New は、時刻順に並ぶ新しい ID(UUID v7)を返す。
func New() string { return uuid.Must(uuid.NewV7()).String() }
