package publishers

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/radiantabyss/cli/src/commands"
	"github.com/radiantabyss/cli/src/console"
	"github.com/radiantabyss/cli/src/support"
)

// TauriPublisher uploads the current version's release builds (installers, their
// updater .sig files, portable builds) to the server over scp. It uploads whatever
// this machine built, so it runs the same on windows (nsis + portable zip) and linux
// (appimage + deb). scp ships with windows 10/11 (OpenSSH client), linux and macos.
//
// .ra config (all required):
//
//	PUBLISHER=tauri
//	PUBLISHER_SSH_USER=root
//	PUBLISHER_SSH_HOST=example.com
//	PUBLISHER_SSH_PORT=22
//	PUBLISHER_SSH_KEY=~/.ssh/id_ed25519
//	PUBLISHER_REMOTE_DIR=/var/www/back/public/desktop
func TauriPublisher(options *commands.Options) error {
	config, err := tauriPublisherConfig()
	if err != nil {
		return err
	}

	name, version, err := tauriPublisherApp()
	if err != nil {
		return err
	}

	files := tauriPublisherFiles(name, version)
	if len(files) == 0 {
		return errors.New("No " + name + " " + version + " builds found in target/release/bundle. Build the release first.")
	}

	if _, err := exec.LookPath("scp"); err != nil {
		return errors.New("scp not found. On Windows, add the \"OpenSSH Client\" optional feature (Settings > System > Optional features).")
	}

	console.Log(fmt.Sprintf("Uploading %s %s to %s:%s", name, version, config["host"], config["dir"]), "light_cyan")
	for _, file := range files {
		fmt.Println("  " + filepath.Base(file))
	}

	//one scp call for all files: one connection, one key passphrase prompt
	args := []string{"-P", config["port"], "-i", config["key"]}
	args = append(args, files...)
	args = append(args, config["user"]+"@"+config["host"]+":"+strings.TrimRight(config["dir"], "/")+"/")

	cmd := exec.Command("scp", args...)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		return errors.New("Upload failed: " + err.Error())
	}

	console.Log("Published "+name+" "+version+".", "green")
	return nil
}

func tauriPublisherConfig() (map[string]string, error) {
	//in .ra order, so the missing-keys error reads the same way
	keys := [][2]string{
		{"user", "PUBLISHER_SSH_USER"},
		{"host", "PUBLISHER_SSH_HOST"},
		{"port", "PUBLISHER_SSH_PORT"},
		{"key", "PUBLISHER_SSH_KEY"},
		{"dir", "PUBLISHER_REMOTE_DIR"},
	}

	config := map[string]string{}
	var missing []string
	for _, key := range keys {
		config[key[0]] = os.Getenv(key[1])
		if config[key[0]] == "" {
			missing = append(missing, key[1])
		}
	}

	if len(missing) > 0 {
		return nil, errors.New("Missing in .ra: " + strings.Join(missing, ", "))
	}

	//~ isn't expanded when scp is started without a shell (and never by cmd on windows)
	if config["key"] == "~" || strings.HasPrefix(config["key"], "~/") || strings.HasPrefix(config["key"], `~\`) {
		home, _ := os.UserHomeDir()
		config["key"] = filepath.Join(home, config["key"][1:])
	}

	if !support.FileExists(config["key"]) {
		return nil, errors.New("SSH key not found: " + config["key"])
	}

	return config, nil
}

var reTauriProductName = regexp.MustCompile(`"productName"\s*:\s*"([^"]+)"`)
var reTauriVersion = regexp.MustCompile(`"version"\s*:\s*"([^"]+)"`)

// tauriPublisherApp reads the product name and version the release was built with:
// tauri.release.conf.json when the project has one, else tauri.conf.json.
func tauriPublisherApp() (string, string, error) {
	file := "src-tauri/tauri.release.conf.json"
	if !support.FileExists(file) {
		file = "src-tauri/tauri.conf.json"
	}

	if !support.FileExists(file) {
		return "", "", errors.New("src-tauri/tauri.conf.json not found. Run this from the tauri project's root.")
	}

	contents := support.FileGetContents(file)
	name := reTauriProductName.FindStringSubmatch(contents)
	version := reTauriVersion.FindStringSubmatch(contents)
	if name == nil || version == nil {
		return "", "", errors.New("productName or version missing in " + file + ".")
	}

	return name[1], version[1], nil
}

// tauriPublisherFiles finds every bundle of this version, whatever the os built:
// {bundle}/{name}_{version}_* covers nsis/msi/appimage/deb/rpm, their .sig files and
// the portable zip. The cargo target dir is either the project root's or src-tauri's.
func tauriPublisherFiles(name, version string) []string {
	var files []string

	for _, target := range []string{"target", "src-tauri/target"} {
		matches, _ := filepath.Glob(filepath.Join(support.Cwd(), target, "release", "bundle", "*", name+"_"+version+"_*"))
		for _, match := range matches {
			if info, err := os.Stat(match); err == nil && !info.IsDir() {
				files = append(files, match)
			}
		}
	}

	return files
}
