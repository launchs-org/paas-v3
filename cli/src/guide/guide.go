// Package guide は、CLI に埋め込む、AI 向けの使い方とスキルを持つ。
package guide

import _ "embed"

// Skill は、Claude Code のスキルの本文。
//
//go:embed skill.md
var Skill string

// Workflows は、よくある作業の手順。
//
//go:embed workflows.md
var Workflows string

// Troubleshooting は、困ったときの調べ方。
//
//go:embed troubleshooting.md
var Troubleshooting string
