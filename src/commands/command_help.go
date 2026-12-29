package commands

import (
	"fmt"
	"strings"

	"github.com/radiantabyss/cli/src/console"
)

// HelpCommand mirrors Commands\HelpCommand.
func HelpCommand(options *Options) error {
	rep := strings.Repeat

	console.Log("Commands list:")
	fmt.Print("\n")
	fmt.Print(console.Green("version") + "\n")
	fmt.Print(console.Green("update") + console.Grey(rep(".", 15)) + console.Normal("Updates ra to the latest GitHub release.") + "\n")
	fmt.Print(console.Green("settings") + console.Grey(rep(".", 13)) + console.Normal("Opens the user-level .ra (keys for every project, like DEEPL_KEY) in the text editor.") + "\n")
	fmt.Print("\n")

	fmt.Print(console.Green("build") + console.Grey(rep(".", 16)) + console.Normal("Builds the code. A dev build in a Tauri, desktop or capacitor project.") + "\n")
	fmt.Print(rep(" ", 2) + console.Yellow("--full") + rep(" ", 13) + console.Grey("Runs 'npm install' first (vue)") + "\n")
	fmt.Print(rep(" ", 2) + console.Yellow("--env=<mode>") + rep(" ", 7) + console.Grey("Builds with vite's --mode, e.g. .env.release (vue, capacitor)") + "\n")
	fmt.Print(rep(" ", 2) + console.Yellow("--skip-sprites") + "\n")
	fmt.Print(rep(" ", 2) + console.Yellow("--skip-build") + "\n")
	fmt.Print("\n")

	fmt.Print(console.Green("serve ") + console.LightCyan(" [target]") + rep(" ", 6) + console.Normal("Runs a capacitor app on a phone or emulator, again on every change in www/ or app/. The target is a device's id (npx cap run android --list), else the first phone, else the first emulator.") + "\n")
	fmt.Print("\n")

	fmt.Print(console.Green("publish") + console.Grey(rep(".", 14)) + console.Normal("Sends release/'s files of the current version to the server and the stores (Tauri, desktop and capacitor projects).") + "\n")
	fmt.Print("\n")

	fmt.Print(console.Green("release ") + console.LightCyan(" [version]") + rep(" ", 3) + console.Normal("Sets the version (the next patch without one), tags it v{version} and pushes it to origin. Then builds the Tauri, desktop or capacitor release files .ra asks for, into release/.") + "\n")
	fmt.Print("\n")

	fmt.Print(console.Green("sass") + console.Grey(rep(".", 17)) + console.Normal("Generates app.scss file. Called automatically when ") + console.Green("build") + console.Normal("ing.") + "\n")
	fmt.Print("\n")

	fmt.Print(console.Green("sprite") + console.Grey(rep(".", 15)) + console.Normal("Generates sprites. Called automatically when ") + console.Green("build") + console.Normal("ing.") + "\n")
	fmt.Print("\n")

	fmt.Print(console.Green("lang") + console.Grey(rep(".", 17)) + console.Normal("Parses translated text from app and puts them in lang/{lang}.json") + "\n")
	fmt.Print(rep(" ", 2) + console.Yellow("--translate") + rep(" ", 8) + console.Grey("Translates using DeepL. Requires an api key.") + "\n")
	fmt.Print("\n")

	fmt.Print(console.Green("boilerplate ") + console.LightCyan(" <boilerplate_name>") + rep(" ", 3) + console.Normal(" Copies a RA Boilerplate in the current working folder.") + "\n")
	fmt.Print(rep(" ", 6) + console.Yellow("--help") + rep(" ", 23) + console.Grey("displays more info about the command") + "\n")

	fmt.Print(console.Green("bundle ") + console.LightCyan(" <bundle_name>") + rep(" ", 3) + console.Normal(" Copies a RA Bundle in the current working folder.") + "\n")
	fmt.Print(rep(" ", 6) + console.Yellow("--help") + rep(" ", 23) + console.Grey("displays more info about the command") + "\n")

	return nil
}
