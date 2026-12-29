package commands

import (
	"errors"
	"os"

	"github.com/radiantabyss/cli/src/capacitor"
)

// ServeCommand runs a capacitor app on a phone or emulator, again on every change:
// `ra serve [target]`.
func ServeCommand(options *Options) error {
	if os.Getenv("PROJECT_TYPE") != "capacitor" {
		return errors.New("There's nothing to serve here. ra serve works in capacitor projects.")
	}

	//--target=<id>, `--target <id>` (parsed as a flag and an argument) or just <id>
	target := options.Get("target")
	if target == "" || target == "true" {
		target = options.Positional(0)
	}

	return capacitor.Serve(target)
}
