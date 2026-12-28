package cli

import (
	"fmt"
	"io"
	"strings"
	"text/tabwriter"
)

// Help は、コマンドの一覧を出す。prefix があれば、その下だけ。
func Help(out io.Writer, commands []Command, prefix string) {
	matched := group(commands, prefix)
	if len(matched) == 1 && matched[0].Name == strings.TrimSpace(prefix) {
		HelpCommand(out, matched[0])
		return
	}
	_, _ = fmt.Fprintln(out, "launchs: ターミナルから launchs を操作します。\n\n使い方: launchs <コマンド> [引数] [--json]")
	_, _ = fmt.Fprintln(out)
	writer := tabwriter.NewWriter(out, 2, 4, 2, ' ', 0)
	for _, command := range matched {
		_, _ = fmt.Fprintf(writer, "  %s\t%s\n", command.Name, command.Summary)
	}
	_ = writer.Flush()
	_, _ = fmt.Fprintln(out, "\n各コマンドの使い方は launchs <コマンド> --help。AI は launchs guide を読んでください。")
}

// HelpCommand は、コマンド 1 つの使い方を出す。
func HelpCommand(out io.Writer, command Command) {
	_, _ = fmt.Fprintf(out, "%s\n\n使い方: launchs %s %s\n\n", command.Summary, command.Name, command.Args)
	writer := tabwriter.NewWriter(out, 2, 4, 2, ' ', 0)
	for _, flag := range append(append([]Flag{}, command.Flags...), CommonFlags()...) {
		_, _ = fmt.Fprintf(writer, "  --%s %s\t%s\n", flag.Name, flag.Value, flag.Help)
	}
	_ = writer.Flush()
}
