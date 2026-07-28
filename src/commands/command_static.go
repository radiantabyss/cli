package commands

import "github.com/radiantabyss/cli/src/support"

// StaticCommand mirrors Commands\StaticCommand.
func StaticCommand(options *Options) error {
	support.EmptyDirRecursive("public")
	_ = support.CopyRecursive("static", "public")
	return nil
}
