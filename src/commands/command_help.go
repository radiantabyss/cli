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
	fmt.Print("\n")

	fmt.Print(console.Green("build") + console.Grey(rep(".", 16)) + console.Normal("Builds the code.") + "\n")
	fmt.Print(rep(" ", 2) + console.Yellow("--fast") + rep(" ", 13) + console.Grey("Skips 'npm install' and sprites when building") + "\n")
	fmt.Print(rep(" ", 2) + console.Yellow("--skip-sprites") + "\n")
	fmt.Print(rep(" ", 2) + console.Yellow("--skip-build") + "\n")
	fmt.Print(rep(" ", 2) + console.Yellow("--skip-publish") + "\n")
	fmt.Print(rep(" ", 2) + console.Yellow("--version") + rep(" ", 10) + console.Grey("Required for Electron") + "\n")
	fmt.Print("\n")

	fmt.Print(console.Green("publish") + console.Grey(rep(".", 14)) + console.Normal("Publishes the build (release or upload). Called automatically when ") + console.Green("build") + console.Normal("ing.") + "\n")
	fmt.Print("\n")

	fmt.Print(console.Green("sass") + console.Grey(rep(".", 17)) + console.Normal("Generates app.scss file. Called automatically when ") + console.Green("build") + console.Normal("ing.") + "\n")
	fmt.Print("\n")

	fmt.Print(console.Green("sprite") + console.Grey(rep(".", 15)) + console.Normal("Generates sprites. Called automatically when ") + console.Green("build") + console.Normal("ing.") + "\n")
	fmt.Print("\n")

	fmt.Print(console.Green("static") + console.Grey(rep(".", 15)) + console.Normal("Copies static assets to public folder. Called automatically when ") + console.Green("build") + console.Normal("ing.") + "\n")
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
