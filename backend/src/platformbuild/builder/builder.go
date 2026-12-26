// Package builder は、ビルドの step で動かす script を持つ。後で専用のイメージに分けられるように、ここにまとめる。
package builder

import _ "embed" // script を埋め込む

// Fetch は、リポジトリを取る script。
//
//go:embed fetch.sh
var Fetch string

// Build は、Dockerfile でビルドする script。
//
//go:embed build.sh
var Build string

// Push は、結果を push する script。
//
//go:embed push.sh
var Push string
