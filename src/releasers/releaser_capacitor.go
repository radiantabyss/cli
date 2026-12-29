package releasers

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"

	"github.com/radiantabyss/cli/src/bundle"
	"github.com/radiantabyss/cli/src/capacitor"
	"github.com/radiantabyss/cli/src/commands"
	"github.com/radiantabyss/cli/src/console"
	"github.com/radiantabyss/cli/src/support"
)

// CapacitorReleaser builds the release files of a Capacitor app into release/: the
// app's `npm run build:release` fills www/, `cap sync` copies it into the native
// projects, then .ra says what's built:
//
//	          RELEASE_STORE                    RELEASE_PORTABLE
//	android   {name}_{version}.aab, for Play   {name}_{version}_android.apk, to download
//	ios       {name}_{version}.ipa, for the    -
//	          App Store (on a Mac)
//
// RELEASE_ANDROID and RELEASE_IOS pick the platforms. Android is signed with the
// Play upload key (ANDROID_KEYSTORE), iOS by Xcode for the team in its project.
// The version is package.json's, which `ra release` also wrote into the native
// projects.
func CapacitorReleaser(options *commands.Options) error {
	app, err := capacitor.ReadApp()
	if err != nil {
		return err
	}

	store := bundle.Flag("RELEASE_STORE")
	portable := bundle.Flag("RELEASE_PORTABLE")
	android := bundle.Flag("RELEASE_ANDROID") && (store || portable)
	ios := bundle.Flag("RELEASE_IOS") && store

	if ios && runtime.GOOS != "darwin" {
		console.Log("RELEASE_IOS is skipped: iOS builds need Xcode, so a Mac.", "yellow")
		ios = false
	}

	if !android && !ios {
		return errors.New("Nothing to release: set RELEASE_ANDROID and/or RELEASE_IOS, and RELEASE_STORE and/or RELEASE_PORTABLE, to true in .ra (see .ra.example).")
	}

	//java is looked for and the keystore's password asked for now, not after the long build
	var key *capacitor.AndroidKey
	if android {
		if _, _, err := capacitor.FindJava(); err != nil {
			return err
		}

		if key, err = capacitor.ReadAndroidKey(); err != nil {
			return err
		}
	}

	warnReleaseEnv()
	if err := capacitor.Npm("npm", "run", "build:release"); err != nil {
		return err
	}

	if err := capacitor.Npm("npx", "cap", "sync"); err != nil {
		return err
	}

	if err := os.MkdirAll(bundle.Dir, 0755); err != nil {
		return err
	}

	var files []string
	if android {
		outputs, err := capacitor.AndroidRelease(key, store, portable)
		if err != nil {
			return err
		}

		names := map[string]string{
			".aab": app.Name + "_" + app.Version + ".aab",
			".apk": app.Name + "_" + app.Version + "_android.apk",
		}

		for _, output := range outputs {
			file, _ := filepath.Abs(filepath.Join(bundle.Dir, names[filepath.Ext(output)]))
			if err := support.CopyRecursive(output, file); err != nil {
				return err
			}

			files = append(files, file)
		}
	}

	if ios {
		ipa, err := capacitor.IosRelease(app, bundle.Dir)
		if err != nil {
			return err
		}

		files = append(files, ipa)
	}

	console.Log("Release files:", "light_cyan")
	for _, file := range files {
		console.Log("  "+file, "green")
	}

	//again, as the build's output has long scrolled the first one away
	warnReleaseEnv()
	return nil
}

// warnReleaseEnv warns when the front has no .env.release: vite says nothing and builds
// with .env, so the release would have the dev setup's urls.
func warnReleaseEnv() {
	if !support.FileExists("../front/.env.release") {
		console.Log("Warning: ../front/.env.release is missing, the release is built with the front's .env.", "yellow")
	}
}
