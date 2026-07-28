package commands

import "github.com/radiantabyss/cli/src/console"

// VersionCommand mirrors Commands\VersionCommand.
func VersionCommand(options *Options) error {
	version := "1.2.0"
	console.Log(version)
	return nil
}
