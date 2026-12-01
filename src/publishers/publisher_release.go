package publishers

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/radiantabyss/cli/src/bundle"
	"github.com/radiantabyss/cli/src/capacitor"
	"github.com/radiantabyss/cli/src/commands"
	"github.com/radiantabyss/cli/src/console"
	"github.com/radiantabyss/cli/src/desktop"
	"github.com/radiantabyss/cli/src/support"
	"github.com/radiantabyss/cli/src/tauri"
)

// TauriPublisher publishes a Tauri app's release files.
func TauriPublisher(options *commands.Options) error {
	app, err := tauri.ReadApp()
	if err != nil {
		return err
	}

	return publishRelease(app.Name, app.Version)
}

// DesktopPublisher publishes a RA desktop app's release files.
func DesktopPublisher(options *commands.Options) error {
	app, err := desktop.ReadApp()
	if err != nil {
		return err
	}

	return publishRelease(app.Name, app.Version)
}

// CapacitorPublisher publishes a Capacitor app's release files.
func CapacitorPublisher(options *commands.Options) error {
	app, err := capacitor.ReadApp()
	if err != nil {
		return err
	}

	return publishRelease(app.Name, app.Version)
}

// publishRelease sends the current version's release files (what `ra release` put in
// release/ on this machine) where each belongs:
//
//	{name}_{version}_*        installers, portable builds, the apk, with their updater .sig:
//	                          the server, over scp (PUBLISHER_SSH_*)
//	{name}_{version}.ipa      App Store Connect, with altool and the APPLE_API_* key, on a Mac
//	{name}_{version}.pkg      (the Mac App Store's)
//	{name}_{version}.aab      Google Play: uploaded in Play Console for now
func publishRelease(name, version string) error {
	var server []string
	matches, _ := filepath.Glob(filepath.Join(bundle.Dir, name+"_"+version+"_*"))
	for _, match := range matches {
		if info, err := os.Stat(match); err == nil && !info.IsDir() {
			server = append(server, match)
		}
	}

	var stores []string
	for _, ext := range []string{".ipa", ".pkg", ".aab"} {
		if file := filepath.Join(bundle.Dir, name+"_"+version+ext); support.FileExists(file) {
			stores = append(stores, file)
		}
	}

	if len(server) == 0 && len(stores) == 0 {
		return errors.New("No " + name + " " + version + " files in release/. Build them with `ra release` first.")
	}

	if len(server) > 0 {
		config, err := serverConfig()
		if err != nil && len(stores) == 0 {
			return err
		}

		if err != nil {
			console.Log("Not uploading to the server: "+err.Error(), "yellow")
		} else if err := serverUpload(config, name, version, server); err != nil {
			return err
		}
	}

	for _, file := range stores {
		if strings.HasSuffix(file, ".aab") {
			console.Log(filepath.Base(file)+": upload it in Play Console (Test and release).", "yellow")
			continue
		}

		if err := appStoreUpload(file); err != nil {
			return err
		}
	}

	return nil
}

// serverUpload uploads the files over scp, in one call: one connection, one key
// passphrase prompt. scp ships with windows 10/11 (OpenSSH client), linux and macos.
func serverUpload(config map[string]string, name, version string, files []string) error {
	if _, err := exec.LookPath("scp"); err != nil {
		return errors.New("scp not found. On Windows, add the \"OpenSSH Client\" optional feature (Settings > System > Optional features).")
	}

	console.Log(fmt.Sprintf("Uploading %s %s to %s:%s", name, version, config["host"], config["dir"]), "light_cyan")
	for _, file := range files {
		fmt.Println("  " + filepath.Base(file))
	}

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

	console.Log("Published "+name+" "+version+" to the server.", "green")
	return nil
}

// serverConfig is the server's .ra settings, all required:
//
//	PUBLISHER_SSH_USER=root
//	PUBLISHER_SSH_HOST=example.com
//	PUBLISHER_SSH_PORT=22
//	PUBLISHER_SSH_KEY=~/.ssh/id_ed25519
//	PUBLISHER_REMOTE_DIR=/var/www/back/public/desktop
func serverConfig() (map[string]string, error) {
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

	config["key"] = support.ExpandHome(config["key"])

	if !support.FileExists(config["key"]) {
		return nil, errors.New("SSH key not found: " + config["key"])
	}

	return config, nil
}

// appStoreUpload sends an .ipa or the Mac App Store .pkg to App Store Connect with
// altool and the App Store Connect API key (APPLE_API_KEY, APPLE_API_ISSUER,
// APPLE_API_KEY_PATH). altool finds the key by its file name, AuthKey_{APPLE_API_KEY}.p8,
// as App Store Connect names the download. Without a Mac or the key, it's left for
// Apple's Transporter app.
func appStoreUpload(file string) error {
	key, issuer, path := os.Getenv("APPLE_API_KEY"), os.Getenv("APPLE_API_ISSUER"), support.ExpandHome(os.Getenv("APPLE_API_KEY_PATH"))
	if runtime.GOOS != "darwin" || key == "" || issuer == "" || path == "" {
		console.Log(filepath.Base(file)+": upload it with Transporter, or run ra publish on a Mac with APPLE_API_* in .ra.", "yellow")
		return nil
	}

	if filepath.Base(path) != "AuthKey_"+key+".p8" {
		return errors.New("altool finds the API key by its name: APPLE_API_KEY_PATH must be a file named AuthKey_" + key + ".p8.")
	}

	platform := "ios"
	if strings.HasSuffix(file, ".pkg") {
		platform = "macos"
	}

	console.Log("Uploading "+filepath.Base(file)+" to App Store Connect", "light_cyan")
	cmd := exec.Command("xcrun", "altool", "--upload-app", "--type", platform, "--file", file, "--apiKey", key, "--apiIssuer", issuer)
	cmd.Env = append(os.Environ(), "API_PRIVATE_KEYS_DIR="+filepath.Dir(path))
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		return errors.New("Uploading " + filepath.Base(file) + " failed.")
	}

	console.Log("Uploaded "+filepath.Base(file)+". It shows up in App Store Connect once Apple has processed it.", "green")
	return nil
}
