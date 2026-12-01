package releasers

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"

	"github.com/radiantabyss/cli/src/bundle"
	"github.com/radiantabyss/cli/src/commands"
	"github.com/radiantabyss/cli/src/console"
	"github.com/radiantabyss/cli/src/support"
	"github.com/radiantabyss/cli/src/tauri"
)

// TauriReleaser builds this platform's release files with src-tauri/tauri.release.conf.json
// and copies them into release/, which `ra publish` uploads. .ra says which (RELEASE_INSTALLER, RELEASE_PORTABLE)
// and how they're signed:
//
//	windows  nsis installer    portable: the exe, zipped     WINDOWS_SIGN_COMMAND
//	macos    dmg (universal)   portable: the .app, zipped    APPLE_SIGNING_IDENTITY, notarized
//	                                                         with APPLE_API_* or APPLE_ID/...
//	linux    deb               portable: thin AppImage
//
// The updater files (createUpdaterArtifacts) are signed with TAURI_SIGNING_PRIVATE_KEY.
func TauriReleaser(options *commands.Options) error {
	app, err := tauri.ReadApp()
	if err != nil {
		return err
	}

	installer := bundle.Flag("RELEASE_INSTALLER")
	portable := bundle.Flag("RELEASE_PORTABLE")
	if !installer && !portable {
		return errors.New("Nothing to release: set RELEASE_INSTALLER and/or RELEASE_PORTABLE to true in .ra (see .ra.example).")
	}

	if err := tauriUpdaterKey(app); err != nil {
		return err
	}

	targetDir, err := tauri.TargetDir()
	if err != nil {
		return err
	}

	switch runtime.GOOS {
	case "windows":
		err = tauriReleaseWindows(app, targetDir, installer, portable)
	case "darwin":
		err = tauriReleaseMacos(app, targetDir, installer, portable)
	case "linux":
		err = tauriReleaseLinux(app, targetDir, installer, portable)
	default:
		return errors.New("Tauri releases are built on windows, macos and linux.")
	}

	if err != nil {
		return err
	}

	return tauriCollect(app, targetDir)
}

// tauriCollect copies this version's bundles out of the cargo target into release/:
// {bundle}/*/{Name}_{Version}_*, with their .sig files. A universal macOS build is
// under the target's own folder (universal-apple-darwin/release/bundle).
func tauriCollect(app *tauri.App, targetDir string) error {
	var files []string
	for _, dir := range []string{filepath.Join(targetDir, "release", "bundle"), filepath.Join(targetDir, "*", "release", "bundle")} {
		matches, _ := filepath.Glob(filepath.Join(dir, "*", app.Name+"_"+app.Version+"_*"))
		for _, match := range matches {
			if info, err := os.Stat(match); err == nil && !info.IsDir() {
				files = append(files, match)
			}
		}
	}

	console.Log("Release files:", "light_cyan")
	return bundle.Collect(files...)
}

// tauriUpdaterKey checks the updater key is set, when the release makes updater
// files, and expands a ~ in its path, which tauri doesn't. It's opened here, before
// the long build, so a key with a password asks for it now and hands it to tauri.
func tauriUpdaterKey(app *tauri.App) error {
	if !app.Updater {
		return nil
	}

	key := os.Getenv("TAURI_SIGNING_PRIVATE_KEY")
	if key == "" {
		return errors.New("TAURI_SIGNING_PRIVATE_KEY is missing in .ra. The release makes updater files (createUpdaterArtifacts), signed with it: set it to the key's path or contents.")
	}

	if path := support.ExpandHome(key); path != key {
		if !support.FileExists(path) {
			return errors.New("Updater signing key not found: " + path)
		}

		_ = os.Setenv("TAURI_SIGNING_PRIVATE_KEY", path)
	}

	_, err := bundle.OpenUpdaterKey()
	return err
}

func tauriBuild(args ...string) error {
	return tauri.Run(append([]string{"build", "--config", tauri.ReleaseConf}, args...)...)
}

// tauriReleaseWindows builds the nsis installer and/or the portable zip.
func tauriReleaseWindows(app *tauri.App, targetDir string, installer, portable bool) error {
	sign := bundle.SignCommand()
	args := []string{"--no-bundle"}
	if installer {
		args = []string{"--bundles", "nsis"}
	}

	if sign == nil {
		console.Log("WINDOWS_SIGN_COMMAND is empty in .ra: the release isn't signed.", "yellow")
	} else {
		//a config file rather than a json argument, which cmd (npx is npx.cmd) would mangle
		work, err := os.MkdirTemp("", "ra-tauri-")
		if err != nil {
			return err
		}
		defer os.RemoveAll(work)

		conf := map[string]any{"bundle": map[string]any{"windows": map[string]any{
			"signCommand": map[string]any{"cmd": sign[0], "args": sign[1:]},
		}}}
		data, _ := json.Marshal(conf)

		file := filepath.Join(work, "sign.conf.json")
		if err := os.WriteFile(file, data, 0644); err != nil {
			return err
		}

		args = append(args, "--config", file)
	}

	if err := tauriBuild(args...); err != nil {
		return err
	}

	if !portable {
		return nil
	}

	return tauriWindowsPortable(app, targetDir, sign)
}

// tauriWindowsPortable zips the exe as {Name}_{Version}_{arch}-portable.zip, next to
// the installer's folder. The bundler signs the exe only inside the installer and
// leaves target/release's unsigned, so a copy is signed for the zip.
func tauriWindowsPortable(app *tauri.App, targetDir string, sign []string) error {
	work, err := os.MkdirTemp("", "ra-tauri-portable-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(work)

	exe := filepath.Join(work, app.Binary+".exe")
	if err := support.CopyRecursive(filepath.Join(targetDir, "release", app.Binary+".exe"), exe); err != nil {
		return errors.New("The built exe wasn't found: " + err.Error())
	}

	if sign != nil {
		if err := bundle.SignWindows(sign, exe); err != nil {
			return err
		}
	}

	dir := filepath.Join(targetDir, "release", "bundle", "portable")
	file := filepath.Join(dir, fmt.Sprintf("%s_%s_%s-portable.zip", app.Name, app.Version, bundle.WindowsArch()))

	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}

	if err := bundle.Zip(file, exe); err != nil {
		return err
	}

	console.Log("Portable build: "+file, "green")
	return nil
}

// tauriReleaseMacos builds one universal app (Apple silicon and Intel): the dmg and/or
// the .app zipped. The .app is built whenever there are updater files, which are made
// from it ({Name}.app.tar.gz), renamed to {Name}_{Version}_universal.app.tar.gz so
// they're named like every other bundle.
func tauriReleaseMacos(app *tauri.App, targetDir string, installer, portable bool) error {
	if os.Getenv("APPLE_SIGNING_IDENTITY") == "" {
		console.Log("APPLE_SIGNING_IDENTITY is empty in .ra: the release isn't signed or notarized, and Gatekeeper won't open it.", "yellow")
	}

	var bundles []string
	if portable || app.Updater {
		bundles = append(bundles, "app")
	}

	if installer {
		bundles = append(bundles, "dmg")
	}

	if err := tauriBuild("--target", "universal-apple-darwin", "--bundles", strings.Join(bundles, ",")); err != nil {
		return err
	}

	bundle := filepath.Join(targetDir, "universal-apple-darwin", "release", "bundle")
	prefix := fmt.Sprintf("%s_%s_universal", app.Name, app.Version)

	if app.Updater {
		for _, ext := range []string{".app.tar.gz", ".app.tar.gz.sig"} {
			if err := os.Rename(filepath.Join(bundle, "macos", app.Name+ext), filepath.Join(bundle, "macos", prefix+ext)); err != nil {
				return errors.New("The updater files weren't found: " + err.Error())
			}
		}
	}

	if !portable {
		return nil
	}

	//ditto keeps the .app's symlinks, permissions and signature, as Finder's compress does
	dir := filepath.Join(bundle, "portable")
	file := filepath.Join(dir, prefix+"-portable.zip")
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}

	cmd := exec.Command("ditto", "-c", "-k", "--keepParent", filepath.Join(bundle, "macos", app.Name+".app"), file)
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		return errors.New("Zipping the portable app failed.")
	}

	console.Log("Portable build: "+file, "green")
	return nil
}

// tauriReleaseLinux builds the deb and/or the thin AppImage.
func tauriReleaseLinux(app *tauri.App, targetDir string, installer, portable bool) error {
	appimagetool := os.Getenv("APPIMAGETOOL")
	if appimagetool == "" {
		appimagetool = "appimagetool"
	}

	var bundles []string
	if installer {
		bundles = append(bundles, "deb")
	}

	//checked before the long build
	if portable {
		if _, err := exec.LookPath(appimagetool); err != nil {
			return errors.New(appimagetool + " not found. Install it, or set APPIMAGETOOL to its path in .ra.")
		}

		if !support.FileExists(tauriAppRun) {
			return errors.New(tauriAppRun + " not found: the thin AppImage's launcher.")
		}

		bundles = append(bundles, "appimage")
	}

	if err := tauriBuild("--bundles", strings.Join(bundles, ",")); err != nil {
		return err
	}

	if !portable {
		return nil
	}

	return tauriThinAppImage(app, targetDir, appimagetool)
}

const tauriAppRun = "src-tauri/appimage/AppRun"

var reDesktopExec = regexp.MustCompile(`(?m)^Exec=(\S+)`)
var reDesktopIcon = regexp.MustCompile(`(?m)^Icon=(.+)$`)

// tauriThinAppImage swaps tauri's AppImage, which bundles WebKitGTK and GTK (~80 MB,
// most of every update download), for one with only the app itself (binary,
// resources, icon, .desktop), using the system's libraries as the .deb does (~3 MB).
// src-tauri/appimage/AppRun is its launcher, saying what to install when they're
// missing. It's written under tauri's name and re-signed, since tauri's .sig was for
// the full one.
func tauriThinAppImage(app *tauri.App, targetDir, appimagetool string) error {
	images, _ := filepath.Glob(filepath.Join(targetDir, "release", "bundle", "appimage", app.Name+"_"+app.Version+"_*.AppImage"))
	if len(images) == 0 {
		return errors.New("The AppImage tauri built wasn't found.")
	}
	image := images[0]

	work, err := os.MkdirTemp("", "ra-tauri-appimage-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(work)

	extract := exec.Command(image, "--appimage-extract")
	extract.Dir = work
	if err := extract.Run(); err != nil {
		return errors.New("Extracting the AppImage failed.")
	}

	full := filepath.Join(work, "squashfs-root")
	thin := filepath.Join(work, "AppDir")

	//the .desktop names the binary (Exec=) and the icon (Icon=)
	desktops, _ := filepath.Glob(filepath.Join(full, "*.desktop"))
	if len(desktops) == 0 {
		return errors.New("The AppImage has no .desktop file.")
	}

	entry := support.FileGetContents(desktops[0])
	bin := reDesktopExec.FindStringSubmatch(entry)
	icon := reDesktopIcon.FindStringSubmatch(entry)
	if bin == nil || icon == nil {
		return errors.New("The AppImage's .desktop has no Exec= or Icon=.")
	}

	icons, _ := filepath.Glob(filepath.Join(full, strings.TrimSpace(icon[1])+".*"))
	keep := []string{
		filepath.Base(desktops[0]),
		".DirIcon",
		"usr/bin/" + bin[1],
		"usr/lib/" + app.Name, //bundle resources, if any: tauri names the folder after
		"usr/lib/" + bin[1],   //the product or the binary depending on its version
		"usr/share/applications",
		"usr/share/icons",
	}
	for _, file := range icons {
		keep = append(keep, filepath.Base(file))
	}

	for _, file := range keep {
		if _, err := os.Stat(filepath.Join(full, file)); err != nil {
			continue
		}

		if err := tauriCopyResolved(filepath.Join(full, file), filepath.Join(thin, file)); err != nil {
			return err
		}
	}

	apprun := strings.ReplaceAll(support.FileGetContents(tauriAppRun), "\r\n", "\n")
	apprun = strings.ReplaceAll(strings.ReplaceAll(apprun, "__NAME__", app.Name), "__BIN__", bin[1])
	if err := os.WriteFile(filepath.Join(thin, "AppRun"), []byte(apprun), 0755); err != nil {
		return err
	}

	arch := map[string]string{"amd64": "x86_64", "arm64": "aarch64"}[runtime.GOARCH]
	pack := exec.Command(appimagetool, thin, image)
	pack.Env = append(os.Environ(), "ARCH="+arch)
	pack.Stdout = os.Stdout
	pack.Stderr = os.Stderr
	if err := pack.Run(); err != nil {
		return errors.New("appimagetool failed.")
	}

	if support.FileExists(image + ".sig") {
		//`tauri signer sign` takes a key file as TAURI_SIGNING_PRIVATE_KEY_PATH, the key
		//itself as TAURI_SIGNING_PRIVATE_KEY
		if key := os.Getenv("TAURI_SIGNING_PRIVATE_KEY"); support.FileExists(key) {
			_ = os.Unsetenv("TAURI_SIGNING_PRIVATE_KEY")
			_ = os.Setenv("TAURI_SIGNING_PRIVATE_KEY_PATH", key)
		}

		if err := tauri.Run("signer", "sign", "--app-version", app.Version, image); err != nil {
			return err
		}
	}

	info, _ := os.Stat(image)
	console.Log(fmt.Sprintf("Thin AppImage: %s (%.1f MB)", image, float64(info.Size())/1024/1024), "green")
	return nil
}

// tauriCopyResolved copies a file or folder with every symlink in it resolved: the
// AppDir is full of them (the root .desktop and icon point into usr/share). Modes
// are kept, so the binary stays executable.
func tauriCopyResolved(source, dest string) error {
	real, err := filepath.EvalSymlinks(source)
	if err != nil {
		return err
	}

	info, err := os.Stat(real)
	if err != nil {
		return err
	}

	if info.IsDir() {
		entries, err := os.ReadDir(real)
		if err != nil {
			return err
		}

		if err := os.MkdirAll(dest, 0755); err != nil {
			return err
		}

		for _, entry := range entries {
			if err := tauriCopyResolved(filepath.Join(real, entry.Name()), filepath.Join(dest, entry.Name())); err != nil {
				return err
			}
		}

		return nil
	}

	if err := os.MkdirAll(filepath.Dir(dest), 0755); err != nil {
		return err
	}

	data, err := os.ReadFile(real)
	if err != nil {
		return err
	}

	return os.WriteFile(dest, data, info.Mode().Perm())
}
