// Builds the ra binary into dist/, for the current OS by default or for the OS
// given as the first argument: go run ./build [windows|linux|darwin]
package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
)

func main() {
	target := runtime.GOOS
	if len(os.Args) > 1 {
		target = os.Args[1]
	}

	if target != "windows" && target != "linux" && target != "darwin" {
		fmt.Println("Unknown target OS: " + target + ". Use windows, linux or darwin.")
		os.Exit(1)
	}

	output := "dist/ra"
	if target == "windows" {
		output += ".exe"
	}

	//build from the module root (this file's parent folder), whatever the cwd is
	_, file, _, _ := runtime.Caller(0)
	root := filepath.Dir(filepath.Dir(file))

	cmd := exec.Command("go", "build", "-ldflags", "-s -w", "-o", output, ".")
	cmd.Dir = root
	cmd.Env = append(os.Environ(), "GOOS="+target)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		os.Exit(1)
	}

	fmt.Println("Built " + filepath.Join(root, output))
}
