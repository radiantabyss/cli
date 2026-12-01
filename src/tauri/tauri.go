// Package tauri reads a Tauri project's config and runs its CLI, for the tauri
// builder, releaser and publisher. Everything runs from the project's root, the
// folder with package.json and src-tauri/.
package tauri

import (
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"strings"

	"github.com/radiantabyss/cli/src/support"
)

// ReleaseConf is merged over tauri.conf.json for the release build.
const ReleaseConf = "src-tauri/tauri.release.conf.json"

// App is what the release build is made of and named after.
type App struct {
	Name    string //productName: the bundles are {Name}_{Version}_*
	Binary  string //mainBinaryName, else productName: the exe / the binary in the .app
	Version string //package.json's, which tauri.conf.json points at
	Updater bool   //createUpdaterArtifacts: the bundles get .sig files, signed with the updater key
}

// ReadApp reads the app from tauri.conf.json with the release conf over it.
func ReadApp() (*App, error) {
	if !support.FileExists("src-tauri/tauri.conf.json") {
		return nil, errors.New("src-tauri/tauri.conf.json not found. Run this from the tauri project's root.")
	}

	confs := []map[string]any{readJSON("src-tauri/tauri.conf.json"), readJSON(ReleaseConf)}

	app := &App{}
	app.Name, _ = confValue(confs, "productName").(string)
	app.Binary, _ = confValue(confs, "mainBinaryName").(string)
	app.Version, _ = readJSON("package.json")["version"].(string)

	updater := confValue(confs, "bundle", "createUpdaterArtifacts")
	app.Updater = updater != nil && updater != false

	if app.Name == "" {
		return nil, errors.New("productName missing in src-tauri/tauri.conf.json.")
	}

	if app.Version == "" {
		return nil, errors.New("version missing in package.json.")
	}

	if app.Binary == "" {
		app.Binary = app.Name
	}

	return app, nil
}

// TargetDir asks cargo where src-tauri builds to: src-tauri/target, or wherever a
// .cargo/config.toml's target-dir points. Cargo reads those from the folder it runs
// in, not the manifest's, so it runs in src-tauri/, as tauri runs it.
func TargetDir() (string, error) {
	cmd := exec.Command("cargo", "metadata", "--no-deps", "--format-version", "1")
	cmd.Dir = "src-tauri"

	out, err := cmd.Output()
	if err != nil {
		return "", errors.New("cargo metadata failed for src-tauri/Cargo.toml.")
	}

	var metadata struct {
		TargetDirectory string `json:"target_directory"`
	}

	if err := json.Unmarshal(out, &metadata); err != nil || metadata.TargetDirectory == "" {
		return "", errors.New("cargo metadata didn't say where src-tauri builds to.")
	}

	return metadata.TargetDirectory, nil
}

// Run runs the project's tauri CLI (node_modules' @tauri-apps/cli).
func Run(args ...string) error {
	cmd := exec.Command("npx", append([]string{"tauri"}, args...)...)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		return errors.New("tauri " + strings.Join(args, " ") + " failed.")
	}

	return nil
}

// readJSON decodes a json file, empty when it's missing or invalid.
func readJSON(file string) map[string]any {
	var data map[string]any
	_ = json.Unmarshal([]byte(support.FileGetContents(file)), &data)

	return data
}

// confValue finds a key's value in the last conf that has it, as tauri merges them.
func confValue(confs []map[string]any, path ...string) any {
	for i := len(confs) - 1; i >= 0; i-- {
		var value any = confs[i]

		for _, key := range path {
			object, ok := value.(map[string]any)
			if !ok {
				value = nil
				break
			}

			value = object[key]
		}

		if value != nil {
			return value
		}
	}

	return nil
}
