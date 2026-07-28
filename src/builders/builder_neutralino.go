package builders

import (
	"errors"
	"github.com/radiantabyss/cli/src/commands"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/radiantabyss/cli/src/console"
	"github.com/radiantabyss/cli/src/support"
)

// NeutralinoBuilder mirrors Builders\NeutralinoBuilder.
func NeutralinoBuilder(options *commands.Options) error {
	neutralinoSetVersion(options)

	if err := neutralinoBundle(options); err != nil {
		return err
	}

	if err := neutralinoBuildFront(options, false); err != nil {
		return err
	}

	if err := neutralinoCopyFront(options); err != nil {
		return err
	}

	if err := neutralinoBuild(); err != nil {
		return err
	}

	neutralinoPublish()

	return nil
}

func neutralinoSetVersion(options *commands.Options) {
	if !options.Has("version") {
		return
	}

	console.Log("setting version to " + options.Get("version"))

	contents := support.FileGetContents("neutralino.config.build.json")
	contents = reVersionJson.ReplaceAllLiteralString(contents, `"version": "`+options.Get("version")+`"`)
	_ = support.FilePutContents("neutralino.config.build.json", contents)
}

func neutralinoBundle(options *commands.Options) error {
	if !options.Has("full") {
		return nil
	}

	console.Log("bundling js")
	support.ShellExec("npx vite build")
	console.Log("bundle finished")

	//check if build was successful
	if !support.FileExists("front") {
		return errors.New("vite build failed.")
	}

	console.Log("build finished")
	return nil
}

func neutralinoBuildFront(options *commands.Options, force bool) error {
	if !options.Has("front") && !force {
		return nil
	}

	console.Log("building front")

	frontPath := os.Getenv("FRONT_PATH")

	//check if front path is defined correctly
	if !support.FileExists(frontPath) {
		return errors.New("FRONT_PATH is invalid, folder not found.")
	}

	cwd := support.Cwd()
	_ = os.Chdir(filepath.Join(cwd, frontPath))
	support.ShellExec("ra build")
	_ = os.Chdir(cwd)

	if !support.FileExists(frontPath + "/dist") {
		return errors.New("vue build failed.")
	}

	console.Log("finished building front")
	return nil
}

func neutralinoCopyFront(options *commands.Options) error {
	if !options.Has("full") {
		return nil
	}

	console.Log("copying front")

	frontPath := os.Getenv("FRONT_PATH")

	if !support.FileExists(frontPath + "/dist") {
		console.Log("front is not built")
		if err := neutralinoBuildFront(options, true); err != nil {
			return err
		}
	}

	//check if front path is defined correctly
	if !support.FileExists(frontPath) {
		return errors.New("FRONT_PATH is invalid, folder not found.")
	}

	_ = support.CopyRecursive(frontPath+"/dist", "front")

	console.Log("finished copying front")
	return nil
}

func neutralinoBuild() error {
	support.ShellExec("npx neu build --config-file=neutralino.config.build.json")

	neutralinoConfig := support.DecodeJSON(support.FileGetContents("neutralino.config.json"))

	applicationName := ""
	if name, ok := neutralinoConfig["applicationName"].(string); ok {
		applicationName = name
	}

	distPath := "dist/" + applicationName

	//delete platform exes if not used
	platforms := strings.Split(os.Getenv("PLATFORMS"), ",")
	availablePlatforms := []string{
		"linux_arm64", "linux_armhf", "linux_x64",
		"mac_arm64", "mac_universal", "mac_x64",
		"win_x64",
	}

	for _, platform := range availablePlatforms {
		if !slices.Contains(platforms, platform) {
			if platform == "win_x64" {
				platform += ".exe"
			}

			support.Unlink(distPath + "/" + applicationName + "-" + platform)
		}
	}

	if len(platforms) == 1 {
		platform := platforms[0]
		if platform == "win_x64" {
			platform += ".exe"
		}

		_ = support.Rename(distPath+"/"+applicationName+"-"+platform, distPath+"/"+applicationName+".exe")
	}

	if support.FileExists("after-build.js") {
		support.ShellExec("node after-build.js")
	}

	return nil
}

func neutralinoPublish() {
	console.Log("publishing")

	if support.FileExists("after-publish.js") {
		support.ShellExec("node after-publish.js")
	}
}
