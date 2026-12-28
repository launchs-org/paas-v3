// Package commands は、launchs の各コマンドを持つ。
package commands

import "github.com/launchs-org/paas-v3/cli/src/cli"

// All は、全部のコマンドを返す。
func All(version string) []cli.Command {
	groups := [][]cli.Command{
		authCommands(version), projectCommands(), workloadCommands(), envCommands(), volumeCommands(), routeCommands(),
		templateCommands(), specCommands(), jobCommands(), pipelineCommands(), buildCommands(), miscCommands(), guideCommands(),
	}
	all := []cli.Command{}
	for _, group := range groups {
		all = append(all, group...)
	}
	return all
}
