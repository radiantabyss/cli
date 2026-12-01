package bundle

import (
	"archive/zip"
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/radiantabyss/cli/src/console"
	"github.com/radiantabyss/cli/src/support"
)

// Dir is where a release's files go, named {name}_{version}_{suffix}: what
// `ra publish` uploads.
const Dir = "release"

// Flag reads one of .ra's true/false settings.
func Flag(key string) bool {
	value := strings.ToLower(os.Getenv(key))
	return value == "true" || value == "1"
}

// WindowsArch is the arch in Windows file names (x64, as Tauri names them).
func WindowsArch() string {
	return map[string]string{"amd64": "x64", "arm64": "arm64", "386": "x86"}[runtime.GOARCH]
}

// SignCommand splits WINDOWS_SIGN_COMMAND into the program and its arguments,
// "double quotes" keeping spaces in one; nil when it's empty.
func SignCommand() []string {
	var parts []string
	var part strings.Builder
	quoted, started := false, false

	for _, r := range os.Getenv("WINDOWS_SIGN_COMMAND") {
		switch {
		case r == '"':
			quoted = !quoted
			started = true
		case (r == ' ' || r == '\t') && !quoted:
			if started {
				parts = append(parts, part.String())
				part.Reset()
				started = false
			}
		default:
			part.WriteRune(r)
			started = true
		}
	}

	if started {
		parts = append(parts, part.String())
	}

	return parts
}

// SignWindows Authenticode-signs a file with the sign command, %1 standing for it.
func SignWindows(sign []string, file string) error {
	args := make([]string, len(sign)-1)
	for i, arg := range sign[1:] {
		args[i] = strings.ReplaceAll(arg, "%1", file)
	}

	cmd := exec.Command(sign[0], args...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		return errors.New("Signing " + filepath.Base(file) + " failed.")
	}

	return nil
}

// Zip writes one file into a new zip, under its own name.
func Zip(file, source string) error {
	info, err := os.Stat(source)
	if err != nil {
		return err
	}

	header, err := zip.FileInfoHeader(info)
	if err != nil {
		return err
	}
	header.Method = zip.Deflate

	out, err := os.Create(file)
	if err != nil {
		return err
	}
	defer out.Close()

	in, err := os.Open(source)
	if err != nil {
		return err
	}
	defer in.Close()

	writer := zip.NewWriter(out)
	entry, err := writer.CreateHeader(header)
	if err != nil {
		return err
	}

	if _, err := io.Copy(entry, in); err != nil {
		return err
	}

	return writer.Close()
}

// Collect copies finished files into release/, replacing the ones of the same
// name, and lists them.
func Collect(files ...string) error {
	if err := os.MkdirAll(Dir, 0755); err != nil {
		return err
	}

	for _, file := range files {
		dest := filepath.Join(Dir, filepath.Base(file))
		if err := support.CopyRecursive(file, dest); err != nil {
			return err
		}

		console.Log("  "+dest, "green")
	}

	return nil
}

// SignUpdates writes the updater .sig of each file, when there's a key.
func SignUpdates(key *UpdaterKey, files ...string) ([]string, error) {
	if key == nil {
		return nil, nil
	}

	var sigs []string
	for _, file := range files {
		sig, err := key.Sign(file)
		if err != nil {
			return nil, err
		}

		sigs = append(sigs, sig)
	}

	return sigs, nil
}
