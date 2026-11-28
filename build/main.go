// Builds the ra binary.
//
//	go run ./build            every platform into dist/release/ (the files a
//	                          GitHub release carries, plus checksums.txt), and
//	                          this machine's binary into dist/ra(.exe)
//	go run ./build --native   only this machine's binary into dist/ra(.exe)
package main

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/radiantabyss/cli/src/commands"
)

// the platforms a release ships; `ra update` downloads ra-<os>-<arch>[.exe]
var platforms = [][2]string{
	{"windows", "amd64"},
	{"windows", "arm64"},
	{"linux", "amd64"},
	{"linux", "arm64"},
	{"darwin", "amd64"},
	{"darwin", "arm64"},
}

func main() {
	//build from the module root (this file's parent folder), whatever the cwd is
	_, file, _, _ := runtime.Caller(0)
	root := filepath.Dir(filepath.Dir(file))

	native := "dist/ra"
	if runtime.GOOS == "windows" {
		native += ".exe"
	}

	if err := build(root, runtime.GOOS, runtime.GOARCH, native); err != nil {
		os.Exit(1)
	}

	fmt.Println("Built " + filepath.Join(root, native))

	if len(os.Args) > 1 && os.Args[1] == "--native" {
		return
	}

	releaseDir := filepath.Join(root, "dist", "release")
	_ = os.RemoveAll(releaseDir)

	var checksums []string
	for _, p := range platforms {
		name := "ra-" + p[0] + "-" + p[1]
		if p[0] == "windows" {
			name += ".exe"
		}

		if err := build(root, p[0], p[1], filepath.Join("dist", "release", name)); err != nil {
			os.Exit(1)
		}

		sum, err := sha256File(filepath.Join(releaseDir, name))
		if err != nil {
			fmt.Println(err)
			os.Exit(1)
		}

		checksums = append(checksums, sum+"  "+name)
		fmt.Println("Built " + name)
	}

	if err := os.WriteFile(filepath.Join(releaseDir, "checksums.txt"), []byte(strings.Join(checksums, "\n")+"\n"), 0666); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}

	fmt.Println("")
	fmt.Println("Release files are in " + releaseDir)
	fmt.Println("Upload all of them to a GitHub release tagged v" + commands.Version + ".")
}

func build(root, goos, goarch, output string) error {
	cmd := exec.Command("go", "build", "-trimpath", "-ldflags", "-s -w", "-o", output, ".")
	cmd.Dir = root
	cmd.Env = append(os.Environ(), "GOOS="+goos, "GOARCH="+goarch, "CGO_ENABLED=0")
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	return cmd.Run()
}

func sha256File(file string) (string, error) {
	b, err := os.ReadFile(file)
	if err != nil {
		return "", err
	}

	sum := sha256.Sum256(b)

	return hex.EncodeToString(sum[:]), nil
}
