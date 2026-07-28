package commands

import (
	"os"
	"path/filepath"
	"strings"
)

// isDevScript mirrors the in_array($_SERVER['SCRIPT_NAME'], ['a', 'artisan'])
// checks used by BoilerplateCommand for local testing.
func isDevScript() bool {
	name := strings.TrimSuffix(filepath.Base(os.Args[0]), ".exe")
	return name == "a" || name == "artisan"
}
