package builders

import (
	"github.com/radiantabyss/cli/src/capacitor"
	"github.com/radiantabyss/cli/src/commands"
)

// CapacitorBuilder makes a dev build: the app's own `npm run build` fills www/ (the
// front with its local .env), then `cap sync` copies it into the native projects,
// ready to run from Android Studio or Xcode. `ra release` builds the release files.
func CapacitorBuilder(options *commands.Options) error {
	if err := capacitor.Npm("npm", "run", "build"); err != nil {
		return err
	}

	return capacitor.Npm("npx", "cap", "sync")
}
