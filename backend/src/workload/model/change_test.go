package model

import (
	"strings"
	"testing"
)

// TestDescribeChanges_変わったものだけが文になり値は含まれない は、各項目の変更が文になり、環境変数の値と設定ファイルの中身が文に入らないことを確かめる。
func TestDescribeChanges_変わったものだけが文になり値は含まれない(test *testing.T) {
	before := Snapshot{Image: "a:1", CPUMillis: 250, MemoryMB: 256, ValuesKnown: true,
		Env: map[string]string{"KEEP": "k", "GONE": "g", "EDIT": "old-value"}, Files: map[string]string{"/etc/a": "old-content"},
		Ports: []string{"web 80/http"}, Mounts: []string{"data(/data)"}}
	after := Snapshot{Image: "a:2", CPUMillis: 500, MemoryMB: 512, ValuesKnown: true,
		Env: map[string]string{"KEEP": "k", "NEW": "n", "EDIT": "new-value"}, Files: map[string]string{"/etc/a": "new-content", "/etc/b": "b"},
		Ports: []string{"web 80/http", "db 5432/tcp"}, Mounts: nil}
	changes := DescribeChanges(before, after)
	var texts []string
	for _, change := range changes {
		texts = append(texts, change.Kind+"|"+change.Text)
	}
	joined := strings.Join(texts, "\n")
	for _, want := range []string{"image|イメージ: a:1 → a:2", "cpu|CPU: 0.25 → 0.5 コア", "memory|メモリ: 256 → 512 MB", "env|環境変数を足した: NEW", "env|環境変数を外した: GONE",
		"env|環境変数の値を書きかえた: EDIT", "files|設定ファイルを足した: /etc/b", "files|設定ファイルの値を書きかえた: /etc/a", "ports|ポートを足した: db 5432/tcp", "volumes|ボリュームを外した: data(/data)"} {
		if !strings.Contains(joined, want) {
			test.Errorf("「%s」が無い:\n%s", want, joined)
		}
	}
	for _, secret := range []string{"old-value", "new-value", "old-content", "new-content", "KEEP"} {
		if strings.Contains(joined, secret) {
			test.Errorf("値か、変えていないものが出ています: %s", secret)
		}
	}
}

// TestDescribeChanges_値が分からないときは名前の増減だけ は、控えが無い版を比べるとき、値の書きかえを言わないことを確かめる。
func TestDescribeChanges_値が分からないときは名前の増減だけ(test *testing.T) {
	before := Snapshot{Image: "a", Env: map[string]string{"X": ""}, Files: map[string]string{}}
	after := Snapshot{Image: "a", Env: map[string]string{"X": "now-known"}, Files: map[string]string{}, ValuesKnown: true}
	if changes := DescribeChanges(before, after); len(changes) != 0 {
		test.Fatalf("変わっていないはずです: %v", changes)
	}
}
