package cli

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
)

// CommonFlags は、どのコマンドにも付けられるオプション。
func CommonFlags() []Flag {
	return []Flag{
		{Name: "json", Help: "結果を JSON で出す"},
		{Name: "yes", Help: "元に戻せない操作を、確認せずに実行する"},
		{Name: "help", Help: "使い方を出す"},
	}
}

// Execute は、引数からコマンドを選んで実行し、終了コードを返す。
func Execute(ctx context.Context, commands []Command, args []string, streams Streams, getenv func(string) string) int {
	jsonOutput := getenv("LAUNCHS_JSON") == "1"
	for _, arg := range args {
		if arg == "--json" {
			jsonOutput = true
		}
	}
	runError := execute(&Run{Context: ctx, Commands: commands, Streams: streams, Getenv: getenv, JSON: jsonOutput, flags: map[string][]string{}}, args)
	if runError == nil {
		return ExitOK
	}
	failure := asError(runError)
	if ctx.Err() != nil {
		failure = Fail(ExitFailed, "interrupted", "中断しました")
	}
	if jsonOutput {
		encoded, _ := json.Marshal(map[string]any{"error": map[string]any{"kind": failure.Kind, "message": failure.Message, "exitCode": failure.Code}})
		_, _ = fmt.Fprintln(streams.Err, string(encoded))
	} else {
		_, _ = fmt.Fprintln(streams.Err, "エラー: "+failure.Message)
	}
	return failure.Code
}

// execute は、コマンドを選び、引数を読んで、実行する。
func execute(run *Run, args []string) error {
	commands, streams := run.Commands, run.Streams
	command, rest, found := find(commands, args)
	if !found {
		words := strings.Join(leadingWords(args), " ")
		if len(args) > 0 && args[0] == "--version" {
			command, rest, found = find(commands, []string{"version"})
		} else if words != "" && words != "help" && len(group(commands, words)) == 0 {
			return Usage("知らないコマンドです: %s(launchs help で一覧を出せます)", words)
		}
		if !found {
			Help(streams.Out, commands, strings.TrimPrefix(words, "help"))
			return nil
		}
	}
	run.Command = command
	if parseError := run.parse(rest); parseError != nil {
		return parseError
	}
	if run.Has("help") {
		HelpCommand(streams.Out, command)
		return nil
	}
	least, most := command.argRange()
	if len(run.Args) < least || len(run.Args) > most {
		return Usage("使い方: launchs %s %s", command.Name, command.Args)
	}
	// 消す操作は、何も送る前に断る(AI は、利用者に確認してから --yes を付ける)。
	if command.Destructive && !run.Has("yes") {
		return &Error{Kind: "confirmation_required", Message: "元に戻せない操作です。実行するなら --yes を付けてください", Code: ExitUsage}
	}
	return command.Run(run)
}

// find は、先頭の語がいちばん長く一致するコマンドを返す。
func find(commands []Command, args []string) (Command, []string, bool) {
	words := leadingWords(args)
	for length := len(words); length > 0; length-- {
		name := strings.Join(words[:length], " ")
		for _, command := range commands {
			if command.Name == name {
				return command, args[length:], true
			}
		}
	}
	return Command{}, nil, false
}

// leadingWords は、最初のオプションより前の語。
func leadingWords(args []string) []string {
	for index, arg := range args {
		if strings.HasPrefix(arg, "-") {
			return args[:index]
		}
	}
	return args
}

// group は、名前の先頭が一致するコマンド。
func group(commands []Command, prefix string) []Command {
	prefix = strings.TrimSpace(strings.TrimPrefix(prefix, "help"))
	matched := []Command{}
	for _, command := range commands {
		if prefix == "" || command.Name == prefix || strings.HasPrefix(command.Name, prefix+" ") {
			matched = append(matched, command)
		}
	}
	return matched
}

// parse は、オプション(--name 値、--name=値)と位置引数に分ける。-- より後は、すべて位置引数。
func (run *Run) parse(args []string) error {
	known := map[string]Flag{}
	for _, flag := range append(append([]Flag{}, run.Command.Flags...), CommonFlags()...) {
		known[flag.Name] = flag
	}
	for index := 0; index < len(args); index++ {
		arg := args[index]
		if arg == "--" {
			run.Args = append(run.Args, args[index+1:]...)
			return nil
		}
		if !strings.HasPrefix(arg, "-") || arg == "-" {
			run.Args = append(run.Args, arg)
			continue
		}
		if arg == "-h" {
			arg = "--help"
		}
		name, value, inline := strings.Cut(strings.TrimLeft(arg, "-"), "=")
		flag, ok := known[name]
		if !ok {
			return Usage("知らないオプションです: --%s(launchs %s --help)", name, run.Command.Name)
		}
		switch {
		case flag.Value == "" && inline:
			return Usage("--%s は値を取りません", name)
		case flag.Value != "" && !inline:
			if index+1 >= len(args) {
				return Usage("--%s には値が要ります", name)
			}
			index++
			value = args[index]
		}
		if !flag.Repeat && len(run.flags[name]) > 0 {
			return Usage("--%s は 1 回だけ指定してください", name)
		}
		run.flags[name] = append(run.flags[name], value)
	}
	return nil
}
