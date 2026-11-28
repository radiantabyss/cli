package commands

import "github.com/radiantabyss/cli/src/console"

// Version is the CLI version. `ra update` compares it with the latest GitHub
// release tag (v<Version>), so bump it before cutting a release.
const Version = "1.2.2"

// VersionCommand mirrors Commands\VersionCommand.
func VersionCommand(options *Options) error {
	console.Log(Version)
	return nil
}
