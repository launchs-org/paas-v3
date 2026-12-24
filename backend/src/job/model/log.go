package model

import (
	"time"
	"unicode/utf8"
)

// LogLine は、ジョブの実行のログ 1 行(runtime の保存期間より長く見られるように、PaaS に写すもの)。
type LogLine struct {
	// Time は、時刻。
	Time time.Time `json:"time"`
	// Stream は、stdout か stderr。
	Stream string `json:"stream"`
	// Message は、本文。
	Message string `json:"message"`
}

// KeepTail は、ログの新しい方を、行数と大きさ(バイト)の上限の中で残す。削ったら true。
// 失敗の原因は終わりの方に出ることが多いので、新しい方を残す。1 行が上限より長いときは、その行の後ろを残す。
func KeepTail(lines []LogLine, maxLines int, maxBytes int) ([]LogLine, bool) {
	truncated := false
	if len(lines) > maxLines {
		lines, truncated = lines[len(lines)-maxLines:], true
	}
	total := 0
	start := len(lines)
	for index := len(lines) - 1; index >= 0; index-- {
		size := len(lines[index].Message)
		if total+size > maxBytes {
			break
		}
		total += size
		start = index
	}
	if start > 0 {
		truncated = true
	}
	kept := append([]LogLine(nil), lines[start:]...)
	if len(kept) == 0 && len(lines) > 0 {
		last := lines[len(lines)-1]
		last.Message = tailOf(last.Message, maxBytes)
		kept = []LogLine{last}
	}
	return kept, truncated
}

// tailOf は、文字列の後ろ maxBytes バイト以内を、文字の途中で切らずに返す。
func tailOf(text string, maxBytes int) string {
	if len(text) <= maxBytes {
		return text
	}
	cut := len(text) - maxBytes
	for cut < len(text) && !utf8.RuneStart(text[cut]) {
		cut++
	}
	return text[cut:]
}
