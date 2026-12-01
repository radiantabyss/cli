package desktop

import (
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/radiantabyss/cli/src/console"
	"github.com/radiantabyss/cli/src/support"
)

// MacBinary compiles the app for macOS: one universal binary (Apple silicon and
// Intel) for a release, this Mac's architecture for a dev build. It runs from the
// dmg's minimum macOS, the App Store build only raising its plist's.
func (app *App) MacBinary(profile string, universal bool, work string) (string, error) {
	env := []string{"MACOSX_DEPLOYMENT_TARGET=" + app.MacosMinimum}
	if !universal {
		return app.Compile(profile, "", env...)
	}

	targets := []string{"aarch64-apple-darwin", "x86_64-apple-darwin"}
	if err := run("rustup", append([]string{"target", "add"}, targets...)...); err != nil {
		return "", errors.New("rustup couldn't add the macOS targets.")
	}

	binary := filepath.Join(work, app.Bin)
	lipo := []string{"-create", "-output", binary}
	for _, target := range targets {
		built, err := app.Compile(profile, target, env...)
		if err != nil {
			return "", err
		}

		lipo = append(lipo, built)
	}

	if err := run("lipo", lipo...); err != nil {
		return "", errors.New("lipo couldn't make the universal binary.")
	}

	return binary, nil
}

// MacApp makes {Name}.app in dir around the binary: assets/icon.icns, and
// assets/macos/Info.plist with __NAME__, __ID__, __VERSION__ and __MIN_OS__ filled in.
func (app *App) MacApp(binary, dir, minOS string) (string, error) {
	plist := Asset("macos/Info.plist")
	icon := Asset("icon.icns")
	if plist == "" || icon == "" {
		return "", errors.New("assets/macos/Info.plist and assets/icon.icns are needed for the .app.")
	}

	bundle := filepath.Join(dir, app.Name+".app")
	_ = os.RemoveAll(bundle)

	contents := strings.NewReplacer("__NAME__", app.Name, "__ID__", app.ID, "__VERSION__", app.Version, "__MIN_OS__", minOS).
		Replace(support.FileGetContents(plist))

	exe, err := os.ReadFile(binary)
	if err != nil {
		return "", err
	}

	icns, err := os.ReadFile(icon)
	if err != nil {
		return "", err
	}

	for path, file := range map[string]struct {
		data []byte
		mode os.FileMode
	}{
		"Contents/MacOS/" + app.Name:   {exe, 0755},
		"Contents/Resources/icon.icns": {icns, 0644},
		"Contents/Info.plist":          {[]byte(contents), 0644},
		"Contents/PkgInfo":             {[]byte("APPL????"), 0644},
	} {
		dest := filepath.Join(bundle, filepath.FromSlash(path))
		if err := os.MkdirAll(filepath.Dir(dest), 0755); err != nil {
			return "", err
		}

		if err := os.WriteFile(dest, file.data, file.mode); err != nil {
			return "", err
		}
	}

	if err := run("plutil", "-lint", filepath.Join(bundle, "Contents", "Info.plist")); err != nil {
		return "", errors.New("assets/macos/Info.plist isn't a valid plist.")
	}

	return bundle, nil
}

// Codesign signs with the hardened runtime: with a certificate and a secure timestamp
// (which notarizing needs), or ad hoc when identity is empty.
func Codesign(path, identity string, extra ...string) error {
	args := []string{"--force", "--options", "runtime"}
	if identity == "" {
		args = append(args, "--timestamp=none", "--sign", "-")
	} else {
		args = append(args, "--timestamp", "--sign", identity)
	}

	if err := run("codesign", append(append(args, extra...), path)...); err != nil {
		return errors.New("codesign failed for " + filepath.Base(path) + ".")
	}

	if err := run("codesign", "--verify", "--strict", path); err != nil {
		return errors.New(filepath.Base(path) + "'s signature doesn't verify.")
	}

	return nil
}

// Dmg packs the .app with a link to /Applications into {Name}_{Version}_universal.dmg,
// signed when there's an identity.
func (app *App) Dmg(bundle, dir, identity string) (string, error) {
	stage, err := os.MkdirTemp("", "ra-dmg-")
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(stage)

	if err := run("cp", "-R", bundle, stage+"/"); err != nil {
		return "", err
	}

	if err := os.Symlink("/Applications", filepath.Join(stage, "Applications")); err != nil {
		return "", err
	}

	dmg := filepath.Join(dir, app.FileName("universal.dmg"))
	_ = os.Remove(dmg)
	if err := run("hdiutil", "create", "-volname", app.Name, "-srcfolder", stage, "-fs", "HFS+", "-format", "UDZO", dmg); err != nil {
		return "", errors.New("hdiutil couldn't make the dmg.")
	}

	if identity != "" {
		if err := run("codesign", "--sign", identity, "--timestamp", dmg); err != nil {
			return "", errors.New("codesign failed for the dmg.")
		}
	}

	return dmg, nil
}

// MacZip zips the .app into file. ditto keeps its
// symlinks, permissions and signature, as Finder's compress does.
func (app *App) MacZip(bundle, file string) error {
	_ = os.Remove(file)
	if err := run("ditto", "-c", "-k", "--keepParent", bundle, file); err != nil {
		return errors.New("ditto couldn't zip the app.")
	}

	return nil
}

// NotaryAuth is how notarytool signs in: an App Store Connect API key
// (APPLE_API_KEY, APPLE_API_ISSUER, APPLE_API_KEY_PATH), else the keychain profile
// NOTARY_PROFILE, saved for APPLE_ID the first time. nil when neither is set.
func NotaryAuth(identity string) ([]string, error) {
	key, issuer, path := os.Getenv("APPLE_API_KEY"), os.Getenv("APPLE_API_ISSUER"), os.Getenv("APPLE_API_KEY_PATH")
	if key != "" && issuer != "" && path != "" {
		return []string{"--key", support.ExpandHome(path), "--key-id", key, "--issuer", issuer}, nil
	}

	profile := os.Getenv("NOTARY_PROFILE")
	if profile == "" {
		return nil, nil
	}

	auth := []string{"--keychain-profile", profile}
	if exec.Command("xcrun", append([]string{"notarytool", "history"}, auth...)...).Run() == nil {
		return auth, nil
	}

	//the first release on a Mac: notarytool asks for an app-specific password
	//(account.apple.com > Sign-In and Security) and keeps it in the keychain
	appleID := os.Getenv("APPLE_ID")
	team := reIdentityTeam.FindStringSubmatch(identity)
	if appleID == "" || team == nil {
		return nil, errors.New("The keychain has no notary profile " + profile + " yet: set APPLE_ID in .ra to save it.")
	}

	console.Log("Saving the notarization credentials for "+appleID+" as \""+profile+"\" in the keychain", "light_cyan")
	if err := run("xcrun", "notarytool", "store-credentials", profile, "--apple-id", appleID, "--team-id", team[1]); err != nil {
		return nil, errors.New("Saving the notary profile failed.")
	}

	return auth, nil
}

var reIdentityTeam = regexp.MustCompile(`\(([A-Z0-9]{10})\)\s*$`)

// Notarize sends a dmg, pkg or zip to Apple and waits for the verdict (usually
// minutes; a team's first ones can take hours), printing Apple's log when it's
// refused.
func Notarize(file string, auth []string) error {
	console.Log("Notarizing "+filepath.Base(file)+" (waiting for Apple)", "light_cyan")

	args := append([]string{"notarytool", "submit", file, "--wait", "--output-format", "json"}, auth...)
	cmd := exec.Command("xcrun", args...)
	cmd.Stderr = os.Stderr
	out, _ := cmd.Output()

	var result struct {
		ID     string `json:"id"`
		Status string `json:"status"`
	}
	_ = json.Unmarshal(out, &result)

	if result.Status == "Accepted" {
		return nil
	}

	if result.ID != "" {
		_ = run("xcrun", append([]string{"notarytool", "log", result.ID}, auth...)...)
	}

	return errors.New("Notarizing " + filepath.Base(file) + " failed: " + result.Status)
}

// Staple attaches the notarization ticket, so Gatekeeper opens it offline too.
func Staple(path string) error {
	if err := run("xcrun", "stapler", "staple", path); err != nil {
		return errors.New("Stapling " + filepath.Base(path) + " failed.")
	}

	return nil
}

// AppStorePkg builds the Mac App Store's {Name}_{Version}.pkg into dir, for Transporter:
// sandboxed with assets/macos/AppStore.entitlements (__TEAM__ and __ID__ filled in),
// MAS_PROFILE's provisioning profile inside, the app signed with MAS_APP_IDENTITY and
// the pkg with MAS_INSTALLER_IDENTITY.
func (app *App) AppStorePkg(binary, dir string) (string, error) {
	profile := support.ExpandHome(os.Getenv("MAS_PROFILE"))
	if profile == "" || !support.FileExists(profile) {
		return "", errors.New("MAS_PROFILE in .ra: no provisioning profile at " + profile + ".")
	}

	template := Asset("macos/AppStore.entitlements")
	if template == "" {
		return "", errors.New("assets/macos/AppStore.entitlements not found: the App Store build's sandbox.")
	}

	work, err := os.MkdirTemp("", "ra-appstore-")
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(work)

	//the team comes from the profile, and the profile has to be for this app
	decoded, err := exec.Command("security", "cms", "-D", "-i", profile).Output()
	if err != nil {
		return "", errors.New("MAS_PROFILE can't be read.")
	}

	plist := filepath.Join(work, "profile.plist")
	if err := os.WriteFile(plist, decoded, 0644); err != nil {
		return "", err
	}

	team := plistValue(plist, ":TeamIdentifier:0")
	if appID := plistValue(plist, ":Entitlements:com.apple.application-identifier"); appID != team+"."+app.ID {
		return "", errors.New("MAS_PROFILE is for " + appID + ", not " + team + "." + app.ID + ": make a Mac App Store profile for " + app.ID + ".")
	}

	entitlements := filepath.Join(work, "AppStore.entitlements")
	filled := strings.NewReplacer("__TEAM__", team, "__ID__", app.ID).Replace(support.FileGetContents(template))
	if err := os.WriteFile(entitlements, []byte(filled), 0644); err != nil {
		return "", err
	}

	bundle, err := app.MacApp(binary, work, app.AppStoreMinimum)
	if err != nil {
		return "", err
	}

	//a profile downloaded in a browser carries com.apple.quarantine, which App Store
	//Connect refuses anywhere in the app: the bytes are copied without the attributes
	data, err := os.ReadFile(profile)
	if err != nil {
		return "", err
	}

	if err := os.WriteFile(filepath.Join(bundle, "Contents", "embedded.provisionprofile"), data, 0644); err != nil {
		return "", err
	}

	_ = run("xattr", "-cr", bundle)

	identity := os.Getenv("MAS_APP_IDENTITY")
	if identity == "" {
		identity = "Apple Distribution"
	}

	installer := os.Getenv("MAS_INSTALLER_IDENTITY")
	if installer == "" {
		installer = "3rd Party Mac Developer Installer"
	}

	if err := run("codesign", "--force", "--options", "runtime", "--entitlements", entitlements, "--sign", identity, bundle); err != nil {
		return "", errors.New("codesign failed for the App Store build.")
	}

	pkg := filepath.Join(dir, app.Name+"_"+app.Version+".pkg")
	_ = os.Remove(pkg)
	if err := run("productbuild", "--component", bundle, "/Applications", "--sign", installer, pkg); err != nil {
		return "", errors.New("productbuild couldn't make the App Store pkg.")
	}

	return pkg, nil
}

func plistValue(file, key string) string {
	out, _ := exec.Command("/usr/libexec/PlistBuddy", "-c", "Print "+key, file).Output()
	return strings.TrimSpace(string(out))
}

func run(name string, args ...string) error {
	cmd := exec.Command(name, args...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	return cmd.Run()
}
