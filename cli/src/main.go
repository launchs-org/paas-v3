// Package main は、launchs の CLI の入口。
package main

import (
	"context"
	"os"
	"os/signal"

	"github.com/launchs-org/paas-v3/cli/src/cli"
	"github.com/launchs-org/paas-v3/cli/src/commands"
)

// version は、配布のときに -ldflags で入れる。
var version = "dev"

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	code := cli.Execute(ctx, commands.All(version), os.Args[1:], cli.Streams{In: os.Stdin, Out: os.Stdout, Err: os.Stderr}, os.Getenv)
	stop()
	os.Exit(code)
}
