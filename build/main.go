// Builds the ra binary.
//
//	go run ./build            this machine's binary into dist/ra(.exe)
//	go run ./build <platform> windows, linux or macos: that platform's amd64 and
//	                          arm64 binaries into dist/release/, named
//	                          ra-<os>-<arch>[.exe] as `ra update` downloads them
package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
)

func main() {
	//build from the module root (this file's parent folder), whatever the cwd is
	_, file, _, _ := runtime.Caller(0)
	root := filepath.Dir(filepath.Dir(file))

	if len(os.Args) < 2 {
		native := "dist/ra"
		if runtime.GOOS == "windows" {
			native += ".exe"
		}

		if err := build(root, runtime.GOOS, runtime.GOARCH, native); err != nil {
			os.Exit(1)
		}

		fmt.Println("Built " + filepath.Join(root, native))
		return
	}

	goos, ok := map[string]string{"windows": "windows", "linux": "linux", "macos": "darwin"}[os.Args[1]]
	if !ok {
		fmt.Println("Unknown platform " + os.Args[1] + ". Use windows, linux or macos.")
		os.Exit(1)
	}

	for _, goarch := range []string{"amd64", "arm64"} {
		name := "ra-" + goos + "-" + goarch
		if goos == "windows" {
			name += ".exe"
		}

		if err := build(root, goos, goarch, filepath.Join("dist", "release", name)); err != nil {
			os.Exit(1)
		}

		fmt.Println("Built " + name)
	}
}

func build(root, goos, goarch, output string) error {
	cmd := exec.Command("go", "build", "-trimpath", "-ldflags", "-s -w", "-o", output, ".")
	cmd.Dir = root
	cmd.Env = append(os.Environ(), "GOOS="+goos, "GOARCH="+goarch, "CGO_ENABLED=0")
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	return cmd.Run()
}
