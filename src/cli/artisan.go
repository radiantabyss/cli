// Package cli mirrors src/Artisan.php — command parsing and dispatch. It wires
// the builders, releasers and publishers into the commands package's registries at
// startup (breaking the commands<->builders import cycle).
package cli

import (
	"os"
	"regexp"
	"strings"

	"github.com/radiantabyss/cli/src/builders"
	"github.com/radiantabyss/cli/src/commands"
	"github.com/radiantabyss/cli/src/console"
	"github.com/radiantabyss/cli/src/publishers"
	"github.com/radiantabyss/cli/src/releasers"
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
	"release":         commands.ReleaseCommand,
	"sass":            commands.SassCommand,
	"serve":           commands.ServeCommand,
	"settings":        commands.SettingsCommand,
	"sprite":          commands.SpriteCommand,
	"update":          commands.UpdateCommand,
	"version":         commands.VersionCommand,
}

func init() {
	//register builders/publishers so commands.BuildCommand / PublishCommand can
	//resolve them by name without a compile-time dependency (mirrors PHP's
	//dynamic \RA\CLI\Builders\... class resolution)
	commands.BuilderRegistry["vue"] = builders.VueBuilder
	commands.BuilderRegistry["tauri"] = builders.TauriBuilder
	commands.BuilderRegistry["desktop"] = builders.DesktopBuilder
	commands.BuilderRegistry["capacitor"] = builders.CapacitorBuilder

	commands.ReleaserRegistry["tauri"] = releasers.TauriReleaser
	commands.ReleaserRegistry["desktop"] = releasers.DesktopReleaser
	commands.ReleaserRegistry["capacitor"] = releasers.CapacitorReleaser

	commands.PublisherRegistry["tauri"] = publishers.TauriPublisher
	commands.PublisherRegistry["desktop"] = publishers.DesktopPublisher
	commands.PublisherRegistry["capacitor"] = publishers.CapacitorPublisher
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

	loadRA()
	setProjectType()

	if err := fn(options); err != nil {
		console.Error(err.Error())

		//a script goes on to run what was built (ra build && cap run android)
		if command == "build" || command == "serve" {
			os.Exit(1)
		}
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

// loadRA puts the optional .ra env files into the environment: the user-level one
// (keys that serve every project, like DEEPL_KEY) first, then the project's own,
// which overrides it. Both are gitignored, never committed.
func loadRA() {
	if file, err := commands.SettingsPath(); err == nil {
		loadRAFile(file)
	}

	loadRAFile(".ra")
}

func loadRAFile(file string) {
	if !support.FileExists(file) {
		return
	}

	for _, line := range strings.Split(support.FileGetContents(file), "\n") {
		line = strings.TrimRight(line, "\r")
		if strings.TrimSpace(line) == "" || strings.HasPrefix(strings.TrimSpace(line), "#") {
			continue
		}

		parts := strings.SplitN(line, "=", 2)
		if len(parts) != 2 {
			continue
		}

		//an empty value is unset: it neither hides the environment's (a CI server's
		//signing keys) nor hands tauri an empty credential
		if value := strings.TrimSpace(parts[1]); value != "" {
			_ = os.Setenv(strings.TrimSpace(parts[0]), value)
		}
	}
}

// setProjectType tells the project type from its files. Laravel is checked first,
// since a laravel project has a vite config too.
func setProjectType() {
	projectType := ""

	if support.FileExists("env.php") {
		projectType = "laravel"
	} else if support.FileExists("capacitor.config.json") {
		projectType = "capacitor"
	} else if support.FileExists("vite.config.js") || support.FileExists("vite.config.mjs") || support.FileExists("vite.config.ts") {
		projectType = "vue"
	} else if support.FileExists("src-tauri/tauri.conf.json") {
		projectType = "tauri"
	} else if support.FileExists("Cargo.toml") {
		projectType = "desktop"
	}

	_ = os.Setenv("PROJECT_TYPE", projectType)
}
