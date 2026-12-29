package builders

import (
	"github.com/radiantabyss/cli/src/capacitor"
	"github.com/radiantabyss/cli/src/commands"
)

// CapacitorBuilder makes a dev build: www/ filled with the front, then `cap sync`
// copies it into the native projects, ready to run from Android Studio or Xcode. It has
// the front's local .env, or .env.{mode} over it with --env={mode}. `ra release` builds
// the release files.
func CapacitorBuilder(options *commands.Options) error {
	if err := capacitor.BuildWww(options.Get("env")); err != nil {
		return err
	}

	return capacitor.Npm("npx", "cap", "sync")
}
