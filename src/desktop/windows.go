package desktop

import (
	"archive/zip"
	"crypto/sha1"
	_ "embed"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"

	"github.com/radiantabyss/cli/src/bundle"
	"github.com/radiantabyss/cli/src/console"
	"github.com/radiantabyss/cli/src/support"
)

//go:embed installer.nsi
var installerScript string

// NSIS as tauri-bundler fetches it, checksummed.
const nsisURL = "https://github.com/tauri-apps/binary-releases/releases/download/nsis-3.13/nsis-3.13.zip"
const nsisSHA1 = "db14f8af2ea346b786c6ae19343f61aaf5e09b8e"

// Installer builds the one-click installer, {Name}_{Version}_{arch}-setup.exe, into
// dir. With a sign command the exe, the uninstaller and the installer are signed.
func (app *App) Installer(binary, dir string, sign []string) (string, error) {
	makensis, err := findMakensis()
	if err != nil {
		return "", err
	}

	icon := Asset("icon.ico")
	if icon == "" {
		return "", errors.New("assets/icon.ico not found: the installer's and the exe's icon.")
	}

	work, err := os.MkdirTemp("", "ra-installer-")
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(work)

	exe := filepath.Join(work, app.Name+".exe")
	if err := support.CopyRecursive(binary, exe); err != nil {
		return "", err
	}

	if sign != nil {
		if err := bundle.SignWindows(sign, exe); err != nil {
			return "", err
		}
	}

	script := filepath.Join(work, "installer.nsi")
	if err := os.WriteFile(script, []byte(installerScript), 0644); err != nil {
		return "", err
	}

	if err := os.MkdirAll(dir, 0755); err != nil {
		return "", err
	}

	out, _ := filepath.Abs(filepath.Join(dir, app.FileName(bundle.WindowsArch()+"-setup.exe")))
	defines := map[string]string{
		"NAME":       app.Name,
		"ID":         app.ID,
		"VERSION":    app.Version,
		"VI_VERSION": windowsVersion(app.Version),
		"PUBLISHER":  app.Publisher,
		"HOMEPAGE":   app.Homepage,
		"COPYRIGHT":  app.Copyright,
		"EXE":        app.Name + ".exe",
		"BINARY":     exe,
		"ICON":       icon,
		"OUTFILE":    out,
		"SPLASH":     Asset("windows/installer-splash.bmp"),
		"HOOKS":      Asset("windows/installer-hooks.nsh"),
	}

	if sign != nil {
		defines["SIGN"] = filepath.Join(work, "sign.cmd")
		if err := os.WriteFile(defines["SIGN"], []byte(signScript()), 0644); err != nil {
			return "", err
		}
	}

	args := []string{"/V2", "/INPUTCHARSET", "UTF8"}
	for key, value := range defines {
		if value != "" {
			args = append(args, "/D"+key+"="+value)
		}
	}

	cmd := exec.Command(makensis, append(args, script)...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		return "", errors.New("makensis failed.")
	}

	if sign != nil {
		if err := bundle.SignWindows(sign, out); err != nil {
			return "", err
		}
	}

	return out, nil
}

// Portable zips the signed exe as {Name}_{Version}_{arch}-portable.zip into dir.
func (app *App) Portable(binary, dir string, sign []string) (string, error) {
	work, err := os.MkdirTemp("", "ra-portable-")
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(work)

	exe := filepath.Join(work, app.Name+".exe")
	if err := support.CopyRecursive(binary, exe); err != nil {
		return "", err
	}

	if sign != nil {
		if err := bundle.SignWindows(sign, exe); err != nil {
			return "", err
		}
	}

	if err := os.MkdirAll(dir, 0755); err != nil {
		return "", err
	}

	file, _ := filepath.Abs(filepath.Join(dir, app.FileName(bundle.WindowsArch()+"-portable.zip")))
	return file, bundle.Zip(file, exe)
}

var reVersionNumbers = regexp.MustCompile(`^(\d+)\.(\d+)\.(\d+)`)

// windowsVersion is the four numbers an exe's version info takes: 1.2.3 is 1.2.3.0.
func windowsVersion(version string) string {
	match := reVersionNumbers.FindStringSubmatch(version)
	if match == nil {
		return "0.0.0.0"
	}

	return match[1] + "." + match[2] + "." + match[3] + ".0"
}

// signScript is WINDOWS_SIGN_COMMAND as a batch file, for the uninstaller: its first
// argument (quoted, without its quotes as %~1) takes %1's place.
func signScript() string {
	command := os.Getenv("WINDOWS_SIGN_COMMAND")
	command = strings.ReplaceAll(command, `"%1"`, "%1")
	command = strings.ReplaceAll(command, "%1", `"%~1"`)

	return "@echo off\r\n" + command + "\r\n"
}

// findMakensis is MAKENSIS (.ra), else makensis on PATH, else, on Windows, the NSIS
// ra keeps in the user's cache folder, fetched the first time.
func findMakensis() (string, error) {
	if path := os.Getenv("MAKENSIS"); path != "" {
		return support.ExpandHome(path), nil
	}

	if path, err := exec.LookPath("makensis"); err == nil {
		return path, nil
	}

	if runtime.GOOS != "windows" {
		return "", errors.New("makensis not found. Install NSIS (apt install nsis, brew install makensis), or set MAKENSIS to its path in .ra.")
	}

	cache, err := os.UserCacheDir()
	if err != nil {
		return "", err
	}

	dir := filepath.Join(cache, "ra", "nsis-3.13")
	exe := filepath.Join(dir, "makensis.exe")
	if support.FileExists(exe) {
		return exe, nil
	}

	//unzipped next to it and renamed, so a stopped download never looks finished
	console.Log("Fetching NSIS 3.13 into "+dir, "light_cyan")
	part := dir + ".part"
	_ = os.RemoveAll(part)
	if err := fetchNsis(part); err != nil {
		return "", err
	}

	return exe, os.Rename(part, dir)
}

// fetchNsis downloads NSIS, checks its checksum and unzips it into dir, without the
// zip's own top folder.
func fetchNsis(dir string) error {
	response, err := http.Get(nsisURL)
	if err != nil {
		return errors.New("Downloading NSIS failed: " + err.Error())
	}
	defer response.Body.Close()

	if response.StatusCode != http.StatusOK {
		return fmt.Errorf("Downloading NSIS failed: %s", response.Status)
	}

	data, err := io.ReadAll(response.Body)
	if err != nil {
		return err
	}

	sum := sha1.Sum(data)
	if hex.EncodeToString(sum[:]) != nsisSHA1 {
		return errors.New("The NSIS download doesn't match its checksum.")
	}

	archive, err := zip.NewReader(strings.NewReader(string(data)), int64(len(data)))
	if err != nil {
		return err
	}

	for _, file := range archive.File {
		parts := strings.SplitN(strings.ReplaceAll(file.Name, "\\", "/"), "/", 2)
		if len(parts) < 2 || parts[1] == "" || strings.Contains(parts[1], "..") {
			continue
		}

		path := filepath.Join(dir, filepath.FromSlash(parts[1]))
		if file.FileInfo().IsDir() {
			if err := os.MkdirAll(path, 0755); err != nil {
				return err
			}
			continue
		}

		if err := unzipFile(file, path); err != nil {
			return err
		}
	}

	return nil
}

func unzipFile(file *zip.File, path string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return err
	}

	in, err := file.Open()
	if err != nil {
		return err
	}
	defer in.Close()

	out, err := os.Create(path)
	if err != nil {
		return err
	}
	defer out.Close()

	_, err = io.Copy(out, in)
	return err
}
