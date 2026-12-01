package builders

import (
	"github.com/radiantabyss/cli/src/commands"
	"github.com/radiantabyss/cli/src/tauri"
)

// TauriBuilder makes a dev build: tauri.conf.json (no release conf) with cargo's
// dev-release profile, quick to compile, unsigned and without updater files.
// `ra release` builds the release files.
func TauriBuilder(options *commands.Options) error {
	return tauri.Run("build", "--", "--profile", "dev-release")
}
