// Package desktop packages RA desktop apps, plain Rust apps (egui and the like) with
// no framework doing it for them: the Windows installer, the .deb and AppImage, and
// the macOS app, dmg and App Store pkg. Everything runs from the app's root, the
// folder with Cargo.toml, .env and assets/.
package desktop

import (
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"

	"github.com/radiantabyss/cli/src/console"
	"github.com/radiantabyss/cli/src/support"
)

// App is what the packages are made of and named after: the name and id from .env
// (build.rs compiles them in), the rest from Cargo.toml. Every package is named
// {Name}_{Version}_{suffix}.
type App struct {
	Name    string //APP_NAME: the exe, the .app, the window, the shortcuts
	ID      string //APP_ID: reverse domain, the bundle id, the uninstall entry
	Version string
	Bin     string //cargo's binary
	Updater bool   //UPDATE_URL and UPDATE_PUBKEY are set: the app checks for updates, whose files need a .sig

	Description     string
	Homepage        string
	Publisher       string //the first of authors
	Copyright       string
	Category        string
	LongDescription string
	DebDepends      []string
	MacosMinimum    string //the dmg's minimum macOS
	AppStoreMinimum string //the Mac App Store build's

	TargetDir string
}

// ReadApp reads the app from .env and `cargo metadata`, which has Cargo.toml's
// [package] and [package.metadata.installer] as json.
func ReadApp() (*App, error) {
	out, err := exec.Command("cargo", "metadata", "--no-deps", "--format-version", "1").Output()
	if err != nil {
		return nil, errors.New("cargo metadata failed. Run this from the app's root, the folder with Cargo.toml.")
	}

	var metadata struct {
		TargetDirectory string `json:"target_directory"`
		Packages        []struct {
			Name         string
			Version      string
			Description  string
			Homepage     string
			Authors      []string
			ManifestPath string `json:"manifest_path"`
			Metadata     struct {
				Installer struct {
					Copyright       string
					Category        string
					LongDescription string   `json:"long_description"`
					DebDepends      []string `json:"deb_depends"`
					MacosMinimum    string   `json:"macos_minimum"`
					AppStoreMinimum string   `json:"app_store_minimum"`
				}
			}
			Targets []struct {
				Kind []string
				Name string
			}
		}
	}

	if err := json.Unmarshal(out, &metadata); err != nil {
		return nil, errors.New("cargo metadata's answer can't be read.")
	}

	//the root's package, not a workspace member's
	root, _ := filepath.Abs(support.Cwd())
	for _, pkg := range metadata.Packages {
		if !strings.EqualFold(filepath.Dir(pkg.ManifestPath), root) {
			continue
		}

		env := readEnv()
		installer := pkg.Metadata.Installer
		app := &App{
			Name:            env("APP_NAME"),
			ID:              env("APP_ID"),
			Version:         pkg.Version,
			Updater:         env("UPDATE_URL") != "" && env("UPDATE_PUBKEY") != "",
			Description:     pkg.Description,
			Homepage:        pkg.Homepage,
			Copyright:       installer.Copyright,
			Category:        installer.Category,
			LongDescription: installer.LongDescription,
			DebDepends:      installer.DebDepends,
			MacosMinimum:    installer.MacosMinimum,
			AppStoreMinimum: installer.AppStoreMinimum,
			TargetDir:       metadata.TargetDirectory,
		}

		if len(pkg.Authors) > 0 {
			app.Publisher = pkg.Authors[0]
		}

		for _, target := range pkg.Targets {
			if len(target.Kind) > 0 && target.Kind[0] == "bin" && (app.Bin == "" || target.Name == pkg.Name) {
				app.Bin = target.Name
			}
		}

		if app.MacosMinimum == "" {
			app.MacosMinimum = "11.0"
		}

		if app.AppStoreMinimum == "" {
			app.AppStoreMinimum = app.MacosMinimum
		}

		if app.Name == "" || app.ID == "" {
			return nil, errors.New("APP_NAME and APP_ID must be set in .env.")
		}

		if app.Bin == "" {
			return nil, errors.New("Cargo.toml has no binary to package.")
		}

		return app, nil
	}

	return nil, errors.New("No Cargo.toml in this folder.")
}

var reEnvLine = regexp.MustCompile(`^\s*([A-Za-z_][A-Za-z0-9_]*)\s*=\s*(.*?)\s*$`)

// LoadReleaseEnv puts .env.release, when the app has one, into the environment, where
// it wins over .env for ra and for build.rs, which compiles it in: a release can point
// at production while .env stays the dev setup. An environment variable already set
// (a CI server's) still wins over the file.
func LoadReleaseEnv() {
	if !support.FileExists(".env.release") {
		return
	}

	console.Log("Building with .env.release over .env", "light_cyan")
	for key, value := range parseEnv(".env.release") {
		if _, ok := os.LookupEnv(key); !ok {
			_ = os.Setenv(key, value)
		}
	}
}

// parseEnv reads an env file's KEY=value lines, quotes around a value dropped.
func parseEnv(path string) map[string]string {
	file := map[string]string{}
	for _, line := range strings.Split(support.FileGetContents(path), "\n") {
		match := reEnvLine.FindStringSubmatch(line)
		if match == nil {
			continue
		}

		value := match[2]
		if len(value) >= 2 && (value[0] == '"' || value[0] == '\'') && value[len(value)-1] == value[0] {
			value = value[1 : len(value)-1]
		}

		file[match[1]] = value
	}

	return file
}

// readEnv reads .env as build.rs does: an environment variable of the same name
// wins.
func readEnv() func(string) string {
	file := parseEnv(".env")

	return func(key string) string {
		if value, ok := os.LookupEnv(key); ok {
			return value
		}

		return file[key]
	}
}

// Compile builds the app's binary with a cargo profile, for a target triple ("" is
// this machine's), and says where it is.
func (app *App) Compile(profile, target string, env ...string) (string, error) {
	args := []string{"build", "--profile", profile, "--bin", app.Bin}
	if target != "" {
		args = append(args, "--target", target)
	}

	cmd := exec.Command("cargo", args...)
	cmd.Env = append(os.Environ(), env...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		return "", errors.New("cargo build failed.")
	}

	dir := profile
	if profile == "dev" {
		dir = "debug"
	}

	exe := app.Bin
	if runtime.GOOS == "windows" && (target == "" || strings.Contains(target, "windows")) {
		exe += ".exe"
	}

	return filepath.Join(app.TargetDir, target, dir, exe), nil
}

// FileName is a package's name: {Name}_{Version}_{suffix}.
func (app *App) FileName(suffix string) string {
	return app.Name + "_" + app.Version + "_" + suffix
}

// Asset is a file of the app's assets/ folder, "" when it doesn't have it.
func Asset(path string) string {
	file, _ := filepath.Abs(filepath.Join("assets", path))
	if !support.FileExists(file) {
		return ""
	}

	return file
}
