// Package model は、spec(何を動かすかのひな形)の規則を持つ。
// ひな形は、runtime に送る Spec と同じ形で持ち、大きさとボリュームの名前は持たない(起動するワークロードが決める)。
package model

import (
	"errors"
	"strings"

	"github.com/launchs-org/paas-v3/src/runtime"
)

// ErrName は、spec の名前が正しくないとき。
var ErrName = errors.New("spec の名前は 1〜50 文字にしてください")

// maxNameLength は、名前の長さの上限。
const maxNameLength = 50

// ValidateName は、名前の前後の空白を除いて、長さを確かめる。
func ValidateName(name string) (string, error) {
	trimmed := strings.TrimSpace(name)
	if length := len([]rune(trimmed)); length < 1 || length > maxNameLength {
		return "", ErrName
	}
	return trimmed, nil
}

// Template は、起動に使う Spec から、ひな形に残すものだけを取り出す(大きさを除き、ボリュームはつなぐ場所だけ)。
func Template(spec runtime.SpecInput) runtime.SpecInput {
	spec.Resources = nil
	mounts := make([]runtime.Mount, 0, len(spec.Mounts))
	for _, mount := range spec.Mounts {
		mounts = append(mounts, runtime.Mount{Path: mount.Path, ReadOnly: mount.ReadOnly})
	}
	spec.Mounts = mounts
	return spec
}

// DataPaths は、ひな形がボリュームをつなぐ場所。
func DataPaths(template runtime.SpecInput) []string {
	paths := make([]string, 0, len(template.Mounts))
	for _, mount := range template.Mounts {
		paths = append(paths, mount.Path)
	}
	return paths
}

// Pushed は、ビルドが作ったイメージと、元の commit(分からなければ空)。
type Pushed struct {
	Image  string
	Commit string
}
