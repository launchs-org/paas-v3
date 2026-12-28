package cli

import (
	"context"
	"io"
	"strconv"
	"strings"
)

// Flag は、コマンドのオプション 1 つ。
type Flag struct {
	// Name は、-- を除いた名前。
	Name string `json:"name"`
	// Value は、値の見本(空なら、値を取らないスイッチ)。
	Value string `json:"value,omitempty"`
	// Help は、説明。
	Help string `json:"help"`
	// Repeat は、何度も指定できるか。
	Repeat bool `json:"repeat,omitempty"`
}

// Command は、コマンド 1 つ。
type Command struct {
	// Name は、「workloads env set」のような呼び名。
	Name string
	// Args は、位置引数の見本。[ ] は省けるもの。
	Args string
	// Summary は、説明。
	Summary string
	// Flags は、このコマンドのオプション。
	Flags []Flag
	// Destructive は、元に戻せない操作(--yes が無ければ実行しない)。Mutates は、何かを変える操作。
	Destructive bool
	Mutates     bool
	// Run は、実行する中身。
	Run func(run *Run) error
}

// Streams は、入出力。
type Streams struct {
	In  io.Reader
	Out io.Writer
	Err io.Writer
}

// Run は、コマンド 1 回の実行。
type Run struct {
	// Context は、中断(Ctrl+C)で取り消される。
	Context context.Context
	// Command は、実行しているコマンド。Commands は、全部(help が使う)。
	Command  Command
	Commands []Command
	// Args は、位置引数。
	Args []string
	// Streams は、入出力。Getenv は、環境変数。
	Streams Streams
	Getenv  func(string) string
	// JSON は、--json(か LAUNCHS_JSON=1)。
	JSON bool
	// flags は、指定されたオプションの値。
	flags map[string][]string
}

// Has は、オプションが指定されたか。
func (run *Run) Has(name string) bool { return len(run.flags[name]) > 0 }

// String は、オプションの最後の値(指定されなければ空)。
func (run *Run) String(name string) string {
	values := run.flags[name]
	if len(values) == 0 {
		return ""
	}
	return values[len(values)-1]
}

// Strings は、何度も指定できるオプションの値。
func (run *Run) Strings(name string) []string { return run.flags[name] }

// Int は、数のオプション。指定されなければ fallback。
func (run *Run) Int(name string, fallback int) (int, error) {
	if !run.Has(name) {
		return fallback, nil
	}
	number, parseError := strconv.Atoi(run.String(name))
	if parseError != nil {
		return 0, Usage("--%s は数にしてください", name)
	}
	return number, nil
}

// Float は、小数のオプション。指定されなければ fallback。
func (run *Run) Float(name string, fallback float64) (float64, error) {
	if !run.Has(name) {
		return fallback, nil
	}
	number, parseError := strconv.ParseFloat(run.String(name), 64)
	if parseError != nil {
		return 0, Usage("--%s は数にしてください", name)
	}
	return number, nil
}

// minArgs と maxArgs は、見本から、位置引数の数の範囲を決める。末尾の ... は、いくつでも。
func (command Command) argRange() (int, int) {
	required, total, unlimited := 0, 0, false
	for _, word := range strings.Fields(command.Args) {
		total++
		if !strings.HasPrefix(word, "[") {
			required++
		}
		if strings.Contains(word, "...") {
			unlimited = true
		}
	}
	if unlimited {
		return required, 1 << 30
	}
	return required, total
}
