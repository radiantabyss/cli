package builders

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"

	"github.com/radiantabyss/cli/src/commands"
	"github.com/radiantabyss/cli/src/console"
	"github.com/radiantabyss/cli/src/desktop"
)

// DesktopBuilder makes a dev build of a RA desktop app, to try out: cargo's
// dev-release profile (quick to compile), unsigned, with updates off (UPDATE_URL
// emptied), packaged as this platform's installer into the target folder's
// dev-release/bundle: the setup.exe on windows, the deb on linux, the .app (this
// Mac's architecture, signed ad hoc) on macos. `ra release` builds the release files.
func DesktopBuilder(options *commands.Options) error {
	app, err := desktop.ReadApp()
	if err != nil {
		return err
	}

	dir := filepath.Join(app.TargetDir, "dev-release", "bundle")
	var file string

	switch runtime.GOOS {
	case "windows":
		binary, err := app.Compile("dev-release", "", "UPDATE_URL=")
		if err != nil {
			return err
		}

		file, err = app.Installer(binary, dir, nil)
		if err != nil {
			return err
		}
	case "linux":
		binary, err := app.Compile("dev-release", "", "UPDATE_URL=")
		if err != nil {
			return err
		}

		file, err = app.Deb(binary, dir)
		if err != nil {
			return err
		}
	case "darwin":
		work, err := os.MkdirTemp("", "ra-macos-")
		if err != nil {
			return err
		}
		defer os.RemoveAll(work)

		binary, err := app.MacBinary("dev-release", false, work)
		if err != nil {
			return err
		}

		file, err = app.MacApp(binary, dir, app.MacosMinimum)
		if err != nil {
			return err
		}

		if err := desktop.Codesign(file, ""); err != nil {
			return err
		}
	default:
		return errors.New("Desktop apps are built on windows, macos and linux.")
	}

	console.Log("Dev build: "+file, "green")
	return nil
}
