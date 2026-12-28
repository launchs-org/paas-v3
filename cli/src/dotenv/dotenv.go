// Package dotenv は、.env の形のファイルを読む(画面の貼り付けと同じ書き方)。
package dotenv

import (
	"fmt"
	"strings"
)

// Entry は、名前と値。
type Entry struct {
	Name  string
	Value string
}

// Parse は、NAME=値 の行を読む。空の行と # の行は飛ばす。export は付いていてよい。
// 値を " か ' で囲むと、囲みを外す。
func Parse(text string) ([]Entry, error) {
	entries := []Entry{}
	for number, line := range strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		name, value, found := strings.Cut(strings.TrimPrefix(line, "export "), "=")
		name, value = strings.TrimSpace(name), strings.TrimSpace(value)
		if !found || name == "" {
			// 行の中身は、秘密の値かもしれないので、出さない。
			return nil, fmt.Errorf("%d 行目が NAME=値 の形ではありません", number+1)
		}
		if len(value) >= 2 && (value[0] == '"' || value[0] == '\'') && value[len(value)-1] == value[0] {
			value = value[1 : len(value)-1]
		}
		entries = append(entries, Entry{Name: name, Value: value})
	}
	return entries, nil
}
