package commands

import (
	"os"
	"os/exec"
	"runtime"
)

// BuildCliCommand replaces Commands\BuildCliCommand. The PHP version packed a
// phar; the Go version compiles a standalone binary into dist/.
func BuildCliCommand(options *Options) error {
	output := "dist/ra"
	if runtime.GOOS == "windows" {
		output += ".exe"
	}

	cmd := exec.Command("go", "build", "-ldflags", "-s -w", "-o", output, ".")
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	return cmd.Run()
}
