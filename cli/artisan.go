// Package cli mirrors src/Artisan.php plus the Commands, Builders and
// Publishers namespaces.
package cli

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/radiantabyss/cli/console"
	"github.com/radiantabyss/cli/support"
)

type commandFunc func(*Options) error

var commands = map[string]commandFunc{
	"boilerplate":     BoilerplateCommand,
	"build":           BuildCommand,
	"build-cli":       BuildCliCommand,
	"crud":            CrudCommand,
	"help":            HelpCommand,
	"lang":            LangCommand,
	"publish":         PublishCommand,
	"publish-sources": PublishSourcesCommand,
	"sass":            SassCommand,
	"sprite":          SpriteCommand,
	"static":          StaticCommand,
	"version":         VersionCommand,
}

var commandsWithoutRaEnv = []string{"build-cli", "boilerplate", "bundle", "publish-sources"}

// Run mirrors Artisan::run().
func Run(argv []string) {
	command, options := parseArgv(argv)

	if cwd := options.Get("cwd"); cwd != "" {
		_ = os.Chdir(cwd)
	}

	fn, ok := commands[command]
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

func parseArgv(argv []string) (string, *Options) {
	command := ""
	options := NewOptions()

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

// isDevScript mirrors the in_array($_SERVER['SCRIPT_NAME'], ['a', 'artisan'])
// checks used by BoilerplateCommand for local testing.
func isDevScript() bool {
	name := strings.TrimSuffix(filepath.Base(os.Args[0]), ".exe")
	return name == "a" || name == "artisan"
}
