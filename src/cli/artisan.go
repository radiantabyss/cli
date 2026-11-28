// Package cli mirrors src/Artisan.php — command parsing and dispatch. It wires
// the builders and publishers into the commands package's registries at
// startup (breaking the commands<->builders import cycle).
package cli

import (
	"fmt"
	"os"
	"regexp"
	"slices"
	"strings"

	"github.com/radiantabyss/cli/src/builders"
	"github.com/radiantabyss/cli/src/commands"
	"github.com/radiantabyss/cli/src/console"
	"github.com/radiantabyss/cli/src/publishers"
	"github.com/radiantabyss/cli/src/support"
)

var commandMap = map[string]func(*commands.Options) error{
	"boilerplate":     commands.BoilerplateCommand,
	"build":           commands.BuildCommand,
	"crud":            commands.CrudCommand,
	"help":            commands.HelpCommand,
	"lang":            commands.LangCommand,
	"publish":         commands.PublishCommand,
	"publish-sources": commands.PublishSourcesCommand,
	"sass":            commands.SassCommand,
	"sprite":          commands.SpriteCommand,
	"update":          commands.UpdateCommand,
	"version":         commands.VersionCommand,
}

var commandsWithoutRaEnv = []string{"boilerplate", "bundle", "publish-sources", "update", "version"}

func init() {
	//register builders/publishers so commands.BuildCommand / PublishCommand can
	//resolve them by name without a compile-time dependency (mirrors PHP's
	//dynamic \RA\CLI\Builders\... class resolution)
	commands.BuilderRegistry["vue"] = builders.VueBuilder
	commands.BuilderRegistry["electron"] = builders.ElectronBuilder
	commands.BuilderRegistry["neutralino"] = builders.NeutralinoBuilder
	commands.BuilderRegistry["vuetralino"] = builders.VuetralinoBuilder

	commands.PublisherRegistry["electron"] = publishers.ElectronPublisher
	commands.PublisherRegistry["tauri"] = publishers.TauriPublisher
}

// Run mirrors Artisan::run().
func Run(argv []string) {
	commands.CleanupOldBinary()

	command, options := parseArgv(argv)

	if cwd := options.Get("cwd"); cwd != "" {
		_ = os.Chdir(cwd)
	}

	fn, ok := commandMap[command]
	if !ok {
		console.Error("Command doesn't exist.")
		return
	}

	if !support.FileExists(".ra") && !slices.Contains(commandsWithoutRaEnv, command) {
		fmt.Print("\033[31mError:\033[0m .ra file is missing.")
		os.Exit(1)
	}

	loadRA()
	setProjectType()

	if err := fn(options); err != nil {
		console.Error(err.Error())
	}
}

var reFlagValue = regexp.MustCompile(`--(.+)=(.+)`)
var reFlag = regexp.MustCompile(`--(.+)`)

func parseArgv(argv []string) (string, *commands.Options) {
	command := ""
	options := commands.NewOptions()

	for i, a := range argv {
		if i == 0 {
			continue
		}

		if i == 1 {
			command = a
			continue
		}

		if m := reFlagValue.FindStringSubmatch(a); m != nil {
			options.Flags[m[1]] = m[2]
		} else if m := reFlag.FindStringSubmatch(a); m != nil {
			options.Flags[m[1]] = "true"
		} else {
			options.Args = append(options.Args, a)
		}
	}

	return command, options
}

func loadRA() {
	if !support.FileExists(".ra") {
		return
	}

	for _, line := range strings.Split(support.FileGetContents(".ra"), "\n") {
		line = strings.TrimRight(line, "\r")
		if strings.TrimSpace(line) == "" || strings.HasPrefix(strings.TrimSpace(line), "#") {
			continue
		}

		parts := strings.SplitN(line, "=", 2)
		if len(parts) != 2 {
			continue
		}

		_ = os.Setenv(strings.TrimSpace(parts[0]), strings.TrimSpace(parts[1]))
	}
}

func setProjectType() {
	projectType := ""

	if support.FileExists("env.php") {
		projectType = "laravel"
	} else if support.FileExists(".env") {
		if regexp.MustCompile(`BUILDER=electron`).MatchString(support.FileGetContents(".ra")) {
			projectType = "laravel"
		} else {
			projectType = "vue"
		}
	}

	if projectType == "" && os.Getenv("BUILDER") != "" {
		projectType = os.Getenv("BUILDER")
	}

	_ = os.Setenv("PROJECT_TYPE", projectType)
}
