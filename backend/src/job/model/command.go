package model

import (
	"errors"
	"strings"
	"unicode"
	"unicode/utf8"
)

// コマンドの上限(DB と runtime の Spec を膨らませないため)。
const (
	maxCommandBytes = 4000
	maxCommandArgs  = 64
)

// 入力の誤り。
var (
	// ErrCommand は、コマンドが空か、大きすぎるとき。
	ErrCommand = errors.New("コマンドは、1 〜 4000 バイト、64 個の引数までにしてください")
	// ErrQuote は、引用符が閉じていないとき。
	ErrQuote = errors.New("コマンドの引用符が閉じていません")
)

// SplitCommand は、コマンドの文字列を、引数の並びに分ける。シェルは通さない(変数の展開、パイプ、リダイレクトは働かない。必要なら sh -c '…' と書く)。
// 空白で区切り、'…' の中はそのまま、"…" の中では \" と \\ だけを特別に扱い、引用符の外では \ が次の 1 文字を守る。
func SplitCommand(text string) ([]string, error) {
	trimmed := strings.TrimSpace(text)
	if trimmed == "" || len(trimmed) > maxCommandBytes || !utf8.ValidString(trimmed) {
		return nil, ErrCommand
	}
	var arguments []string
	var current strings.Builder
	inWord := false
	runes := []rune(trimmed)
	for index := 0; index < len(runes); index++ {
		character := runes[index]
		switch {
		case unicode.IsSpace(character):
			if inWord {
				arguments = append(arguments, current.String())
				current.Reset()
				inWord = false
			}
		case character == '\'' || character == '"':
			end, quoted, quoteError := readQuoted(runes, index, character)
			if quoteError != nil {
				return nil, quoteError
			}
			current.WriteString(quoted)
			index, inWord = end, true
		case character == '\\' && index+1 < len(runes):
			index++
			current.WriteRune(runes[index])
			inWord = true
		default:
			current.WriteRune(character)
			inWord = true
		}
	}
	if inWord {
		arguments = append(arguments, current.String())
	}
	if len(arguments) == 0 || len(arguments) > maxCommandArgs {
		return nil, ErrCommand
	}
	return arguments, nil
}

// indexOf は、runes の start 以降で、最初の target の位置を返す(無ければ -1)。
func indexOf(runes []rune, start int, target rune) int {
	for index := start; index < len(runes); index++ {
		if runes[index] == target {
			return index
		}
	}
	return -1
}

// readQuoted は、引用符で囲まれた部分(位置 open が開く引用符)を読み、閉じる引用符の位置と中身を返す。
func readQuoted(runes []rune, open int, quote rune) (int, string, error) {
	if quote == '"' {
		return readDoubleQuoted(runes, open+1)
	}
	end := indexOf(runes, open+1, '\'')
	if end < 0 {
		return 0, "", ErrQuote
	}
	return end, string(runes[open+1 : end]), nil
}

// readDoubleQuoted は、"…" の中身を読み、閉じる引用符の位置と中身を返す。
func readDoubleQuoted(runes []rune, start int) (int, string, error) {
	var quoted strings.Builder
	for index := start; index < len(runes); index++ {
		switch {
		case runes[index] == '"':
			return index, quoted.String(), nil
		case runes[index] == '\\' && index+1 < len(runes) && (runes[index+1] == '"' || runes[index+1] == '\\'):
			index++
			quoted.WriteRune(runes[index])
		default:
			quoted.WriteRune(runes[index])
		}
	}
	return 0, "", ErrQuote
}
