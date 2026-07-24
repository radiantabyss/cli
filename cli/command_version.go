package cli

import "github.com/radiantabyss/cli/console"

// VersionCommand mirrors Commands\VersionCommand.
func VersionCommand(options *Options) error {
	version := "1.1.0"
	console.Log(version)
	return nil
}
