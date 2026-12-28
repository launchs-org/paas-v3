package cli

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"
	"text/tabwriter"
)

// Column は、表の 1 列。
type Column struct {
	// Title は、見出し。Value は、1 行分の値を取り出す。
	Title string
	Value func(row map[string]any) string
}

// Print は、--json なら値をそのまま、そうでなければ human を呼ぶ。
func (run *Run) Print(value any, human func(out io.Writer)) error {
	if run.JSON {
		encoder := json.NewEncoder(run.Streams.Out)
		encoder.SetIndent("", "  ")
		return encoder.Encode(value)
	}
	human(run.Streams.Out)
	return nil
}

// Table は、一覧を表で出す。
func (run *Run) Table(value any, rows []any, columns []Column) error {
	return run.Print(value, func(out io.Writer) {
		if len(rows) == 0 {
			_, _ = fmt.Fprintln(out, "(ありません)")
			return
		}
		writer := tabwriter.NewWriter(out, 2, 4, 2, ' ', 0)
		titles := make([]string, len(columns))
		for index, column := range columns {
			titles[index] = column.Title
		}
		_, _ = fmt.Fprintln(writer, strings.Join(titles, "\t"))
		for _, row := range rows {
			object, _ := row.(map[string]any)
			cells := make([]string, len(columns))
			for index, column := range columns {
				cells[index] = column.Value(object)
			}
			_, _ = fmt.Fprintln(writer, strings.Join(cells, "\t"))
		}
		_ = writer.Flush()
	})
}

// Object は、1 つのものを「名前: 値」で出す。keys の順に、値のあるものだけ。
func (run *Run) Object(value map[string]any, keys ...string) error {
	return run.Print(value, func(out io.Writer) {
		for _, key := range keys {
			if text := Text(value[key]); text != "" {
				_, _ = fmt.Fprintf(out, "%s: %s\n", key, text)
			}
		}
	})
}

// Done は、返すものが無い操作の結果を出す。
func (run *Run) Done(format string, args ...any) error {
	message := fmt.Sprintf(format, args...)
	return run.Print(map[string]any{"ok": true, "message": message}, func(out io.Writer) { _, _ = fmt.Fprintln(out, message) })
}

// Note は、進み具合などの補足。--json のときは出さない(標準エラーをエラーの JSON だけにする)。
func (run *Run) Note(format string, args ...any) {
	if !run.JSON {
		_, _ = fmt.Fprintf(run.Streams.Err, format+"\n", args...)
	}
}

// Text は、JSON の値を、表に出す文字にする。
func Text(value any) string {
	switch typed := value.(type) {
	case nil:
		return ""
	case string:
		return typed
	case float64:
		return strings.TrimSuffix(strings.TrimRight(fmt.Sprintf("%.3f", typed), "0"), ".")
	case []any:
		parts := make([]string, len(typed))
		for index, item := range typed {
			parts[index] = Text(item)
		}
		return strings.Join(parts, ", ")
	case map[string]any:
		encoded, _ := json.Marshal(typed)
		return string(encoded)
	default:
		return fmt.Sprint(typed)
	}
}

// Field は、列の定義を短く書くためのもの。
func Field(title string, key string) Column {
	return Column{Title: title, Value: func(row map[string]any) string { return Text(row[key]) }}
}
