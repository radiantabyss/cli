package releasers

import (
	"errors"
	"os"
	"runtime"

	"github.com/radiantabyss/cli/src/bundle"
	"github.com/radiantabyss/cli/src/commands"
	"github.com/radiantabyss/cli/src/console"
	"github.com/radiantabyss/cli/src/desktop"
)

// DesktopReleaser builds this platform's release files of a RA desktop app into
// release/, which `ra publish` uploads. .ra says which and how they're signed:
//
//	          RELEASE_INSTALLER    RELEASE_PORTABLE        RELEASE_STORE    signing
//	windows   one-click setup.exe  the exe, zipped         -                WINDOWS_SIGN_COMMAND
//	macos     dmg                  the .app, zipped        App Store pkg    APPLE_SIGNING_IDENTITY, notarized;
//	                                                                        MAS_* for the pkg
//	linux     deb                  thin AppImage           -
//
// .env.release, when there is one, wins over .env: the release's urls without
// touching the dev setup. When the app checks for updates (UPDATE_URL and
// UPDATE_PUBKEY), the setup.exe, deb and AppImage get updater .sig files, signed
// with TAURI_SIGNING_PRIVATE_KEY.
func DesktopReleaser(options *commands.Options) error {
	desktop.LoadReleaseEnv()

	app, err := desktop.ReadApp()
	if err != nil {
		return err
	}

	installer := bundle.Flag("RELEASE_INSTALLER")
	portable := bundle.Flag("RELEASE_PORTABLE")
	store := bundle.Flag("RELEASE_STORE")
	if !installer && !portable && !store {
		return errors.New("Nothing to release: set RELEASE_INSTALLER, RELEASE_PORTABLE and/or RELEASE_STORE to true in .ra (see .ra.example).")
	}

	//opened before the long build, so a key with a password asks for it now
	var key *bundle.UpdaterKey
	if app.Updater {
		if key, err = bundle.OpenUpdaterKey(); err != nil {
			return err
		}

		if key == nil {
			return errors.New("The app checks for updates (UPDATE_URL and UPDATE_PUBKEY in .env), so its release files are signed: set TAURI_SIGNING_PRIVATE_KEY in .ra.")
		}
	}

	var files, updatable []string
	switch runtime.GOOS {
	case "windows":
		files, updatable, err = desktopReleaseWindows(app, installer, portable, store)
	case "darwin":
		files, err = desktopReleaseMacos(app, installer, portable, store)
	case "linux":
		files, updatable, err = desktopReleaseLinux(app, installer, portable, store)
	default:
		return errors.New("Desktop releases are built on windows, macos and linux.")
	}

	if err != nil {
		return err
	}

	sigs, err := bundle.SignUpdates(key, updatable...)
	if err != nil {
		return err
	}

	console.Log("Release files:", "light_cyan")
	for _, file := range append(files, sigs...) {
		console.Log("  "+file, "green")
	}

	return nil
}

func desktopReleaseWindows(app *desktop.App, installer, portable, store bool) ([]string, []string, error) {
	if store && !installer && !portable {
		return nil, nil, errors.New("There's no store build on Windows: the Microsoft Store takes the signed installer (RELEASE_INSTALLER).")
	}

	binary, err := app.Compile("release", "")
	if err != nil {
		return nil, nil, err
	}

	sign := bundle.SignCommand()
	if sign == nil {
		console.Log("WINDOWS_SIGN_COMMAND is empty in .ra: the release isn't signed.", "yellow")
	}

	var files, updatable []string
	if installer {
		file, err := app.Installer(binary, bundle.Dir, sign)
		if err != nil {
			return nil, nil, err
		}

		files = append(files, file)
		updatable = append(updatable, file)
	}

	if portable {
		file, err := app.Portable(binary, bundle.Dir, sign)
		if err != nil {
			return nil, nil, err
		}

		files = append(files, file)
	}

	return files, updatable, nil
}

// desktopReleaseMacos builds one universal binary for all of them. The website's app
// is signed with the Developer ID certificate and notarized: the zip's app is
// stapled before it's zipped again, the dmg after it's made.
func desktopReleaseMacos(app *desktop.App, installer, portable, store bool) ([]string, error) {
	work, err := os.MkdirTemp("", "ra-macos-")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(work)

	if err := os.MkdirAll(bundle.Dir, 0755); err != nil {
		return nil, err
	}

	binary, err := app.MacBinary("release", true, work)
	if err != nil {
		return nil, err
	}

	var files []string
	if store {
		pkg, err := app.AppStorePkg(binary, bundle.Dir)
		if err != nil {
			return nil, err
		}

		files = append(files, pkg)
	}

	if !installer && !portable {
		return files, nil
	}

	identity := os.Getenv("APPLE_SIGNING_IDENTITY")
	var auth []string
	if identity == "" {
		console.Log("APPLE_SIGNING_IDENTITY is empty in .ra: the release isn't signed or notarized, and Gatekeeper won't open it.", "yellow")
	} else if auth, err = desktop.NotaryAuth(identity); err != nil {
		return nil, err
	} else if auth == nil {
		console.Log("No notarizing credentials in .ra (APPLE_API_* or NOTARY_PROFILE): the release is signed but not notarized.", "yellow")
	}

	bundleApp, err := app.MacApp(binary, work, app.MacosMinimum)
	if err != nil {
		return nil, err
	}

	if err := desktop.Codesign(bundleApp, identity); err != nil {
		return nil, err
	}

	if portable {
		zip := bundle.Dir + "/" + app.FileName("universal-portable.zip")
		if err := app.MacZip(bundleApp, zip); err != nil {
			return nil, err
		}

		if auth != nil {
			if err := desktop.Notarize(zip, auth); err != nil {
				return nil, err
			}

			if err := desktop.Staple(bundleApp); err != nil {
				return nil, err
			}

			if err := app.MacZip(bundleApp, zip); err != nil {
				return nil, err
			}
		}

		files = append(files, zip)
	}

	if installer {
		dmg, err := app.Dmg(bundleApp, bundle.Dir, identity)
		if err != nil {
			return nil, err
		}

		if auth != nil {
			if err := desktop.Notarize(dmg, auth); err != nil {
				return nil, err
			}

			if err := desktop.Staple(dmg); err != nil {
				return nil, err
			}
		}

		files = append(files, dmg)
	}

	return files, nil
}

func desktopReleaseLinux(app *desktop.App, installer, portable, store bool) ([]string, []string, error) {
	if store && !installer && !portable {
		return nil, nil, errors.New("There's no store build on Linux.")
	}

	binary, err := app.Compile("release", "")
	if err != nil {
		return nil, nil, err
	}

	var files []string
	if installer {
		file, err := app.Deb(binary, bundle.Dir)
		if err != nil {
			return nil, nil, err
		}

		files = append(files, file)
	}

	if portable {
		file, err := app.AppImage(binary, bundle.Dir)
		if err != nil {
			return nil, nil, err
		}

		files = append(files, file)
	}

	return files, files, nil
}
