// Package capacitor builds a Capacitor app's native packages: the Android bundle and
// apk with gradle, the iOS ipa with xcodebuild. www.go fills www/ for them and serve.go
// runs the app on a phone while it's worked on. Everything runs from the app's root, the
// folder with capacitor.config.json.
package capacitor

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

	"golang.org/x/term"

	"github.com/radiantabyss/cli/src/support"
)

// App is what the packages are named after: {Name}_{Version}...
type App struct {
	Name    string //capacitor.config.json's appName
	Version string //package.json's
}

// ReadApp reads the app from capacitor.config.json and package.json.
func ReadApp() (*App, error) {
	var config struct {
		AppName string `json:"appName"`
	}
	var pkg struct {
		Version string `json:"version"`
	}

	_ = json.Unmarshal([]byte(support.FileGetContents("capacitor.config.json")), &config)
	_ = json.Unmarshal([]byte(support.FileGetContents("package.json")), &pkg)

	if config.AppName == "" {
		return nil, errors.New("appName missing in capacitor.config.json.")
	}

	if pkg.Version == "" {
		return nil, errors.New("version missing in package.json.")
	}

	return &App{Name: config.AppName, Version: pkg.Version}, nil
}

// Npm runs a command of the app's node tooling: an npm script, npx cap.
func Npm(name string, args ...string) error {
	cmd := exec.Command(name, args...)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		return errors.New(name + " " + strings.Join(args, " ") + " failed.")
	}

	return nil
}

// AndroidKey is the Play upload key the release is signed with (Play App Signing
// re-signs it with the app's key): ANDROID_KEYSTORE, its alias ANDROID_KEY_ALIAS
// ("upload" when empty), and the password, ANDROID_KEYSTORE_PASSWORD or asked for
// (hidden). The key's own password is ANDROID_KEY_PASSWORD, else the keystore's, as
// keytool's PKCS12 keystores share one.
type AndroidKey struct {
	Keystore, Alias, StorePassword, KeyPassword string
}

// ReadAndroidKey checks the keystore is there and gets its password, before the
// long build.
func ReadAndroidKey() (*AndroidKey, error) {
	key := &AndroidKey{
		Keystore:      support.ExpandHome(os.Getenv("ANDROID_KEYSTORE")),
		Alias:         os.Getenv("ANDROID_KEY_ALIAS"),
		StorePassword: os.Getenv("ANDROID_KEYSTORE_PASSWORD"),
		KeyPassword:   os.Getenv("ANDROID_KEY_PASSWORD"),
	}

	if key.Keystore == "" {
		return nil, errors.New("ANDROID_KEYSTORE is missing in .ra: the Play upload keystore the release is signed with.")
	}

	if !support.FileExists(key.Keystore) {
		return nil, errors.New("Upload keystore not found at " + key.Keystore + ". Make one once with:\n  keytool -genkeypair -v -keystore \"" + key.Keystore + "\" -alias upload -keyalg RSA -keysize 2048 -validity 10000\nand back it up: losing it means asking Google for an upload key reset.")
	}

	if key.Alias == "" {
		key.Alias = "upload"
	}

	if key.StorePassword == "" {
		if !term.IsTerminal(int(os.Stdin.Fd())) {
			return nil, errors.New("No terminal to ask the keystore password on: set ANDROID_KEYSTORE_PASSWORD.")
		}

		fmt.Print("Upload keystore password: ")
		typed, err := term.ReadPassword(int(os.Stdin.Fd()))
		fmt.Println()
		if err != nil {
			return nil, err
		}

		key.StorePassword = string(typed)
	}

	if key.KeyPassword == "" {
		key.KeyPassword = key.StorePassword
	}

	return key, nil
}

// Gradle runs android/'s gradle wrapper with java itself, as gradlew does, so no shell
// (cmd on windows) gets in the way of the arguments. The JDK is FindJava's.
func Gradle(args ...string) error {
	java, home, err := FindJava()
	if err != nil {
		return err
	}

	if home != "" {
		_ = os.Setenv("JAVA_HOME", home)
	}

	wrapper, _ := filepath.Abs("android/gradle/wrapper/gradle-wrapper.jar")
	if !support.FileExists(wrapper) {
		return errors.New("android/gradle/wrapper/gradle-wrapper.jar not found: add the android platform first (npx cap add android).")
	}

	cmd := exec.Command(java, append([]string{"-classpath", wrapper, "org.gradle.wrapper.GradleWrapperMain"}, args...)...)
	cmd.Dir = "android"
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		return errors.New("gradle failed.")
	}

	return nil
}

// studioJavaHome is where Android Studio installs its own JDK.
var studioJavaHome = map[string]string{
	"windows": `C:\Program Files\Android\Android Studio\jbr`,
	"darwin":  "/Applications/Android Studio.app/Contents/jbr/Contents/Home",
	"linux":   "/opt/android-studio/jbr",
}[runtime.GOOS]

// FindJava finds the java gradle runs with, and its home: .ra's ANDROID_JAVA_HOME,
// else Android Studio's own JDK when it's where it installs (Capacitor 7 compiles with
// Java 21, which it bundles), else JAVA_HOME's, else java on PATH, whose home is "". A
// wrong ANDROID_JAVA_HOME is an error, not a reason to build with another JDK.
func FindJava() (java, home string, err error) {
	if home := support.ExpandHome(os.Getenv("ANDROID_JAVA_HOME")); home != "" {
		if java := javaIn(home); java != "" {
			return java, home, nil
		}

		return "", "", errors.New("No Java in ANDROID_JAVA_HOME (.ra): " + home + " has no bin/java. Set it to a JDK's folder.")
	}

	for _, home := range []string{studioJavaHome, os.Getenv("JAVA_HOME")} {
		if java := javaIn(home); java != "" {
			return java, home, nil
		}
	}

	//run, not only looked up: macOS has a /usr/bin/java that only says there's none
	if java, err := exec.LookPath("java"); err == nil && exec.Command(java, "-version").Run() == nil {
		return java, "", nil
	}

	return "", "", errors.New("Java is missing: Android builds need a JDK (21 for Capacitor 7). There's none in Android Studio's default folder (" + studioJavaHome + "), JAVA_HOME or PATH. Install Android Studio, or set ANDROID_JAVA_HOME in .ra to a JDK's folder.")
}

// javaIn is the java of a JDK's folder, "" when it has none.
func javaIn(home string) string {
	if home == "" {
		return ""
	}

	java := filepath.Join(home, "bin", "java")
	if runtime.GOOS == "windows" {
		java += ".exe"
	}

	if !support.FileExists(java) {
		return ""
	}

	return java
}

// AndroidRelease builds the release bundle (.aab, for Play) and/or apk (to download
// from a website), signed with the upload key through Android Gradle's injected
// signing, so build.gradle needs no signing config of its own. It says where they are.
func AndroidRelease(key *AndroidKey, bundle, apk bool) ([]string, error) {
	args := []string{
		"-Pandroid.injected.signing.store.file=" + key.Keystore,
		"-Pandroid.injected.signing.store.password=" + key.StorePassword,
		"-Pandroid.injected.signing.key.alias=" + key.Alias,
		"-Pandroid.injected.signing.key.password=" + key.KeyPassword,
	}

	var outputs []string
	if bundle {
		args = append(args, "bundleRelease")
		outputs = append(outputs, "android/app/build/outputs/bundle/release/app-release.aab")
	}

	if apk {
		args = append(args, "assembleRelease")
		outputs = append(outputs, "android/app/build/outputs/apk/release/app-release.apk")
	}

	if err := Gradle(args...); err != nil {
		return nil, err
	}

	return outputs, nil
}

var reDevelopmentTeam = regexp.MustCompile(`DEVELOPMENT_TEAM = (\w+);`)

// IosRelease archives the app and exports it for App Store Connect into
// {dir}/{Name}_{Version}.ipa, which `ra publish` uploads. The archive is unsigned
// (Xcode would sign it with a development profile first, which it can't make for a
// team with no iPhones registered); the export signs it, automatically, for the
// team set in the Xcode project. Xcode makes the Apple Distribution certificate and
// App Store profile itself when they're missing, through the Apple ID in its
// Settings > Accounts or the APPLE_API_* key.
func IosRelease(app *App, dir string) (string, error) {
	if runtime.GOOS != "darwin" {
		return "", errors.New("iOS builds need Xcode, so a Mac.")
	}

	project := support.FileGetContents("ios/App/App.xcodeproj/project.pbxproj")
	team := reDevelopmentTeam.FindStringSubmatch(project)
	if team == nil {
		return "", errors.New("No DEVELOPMENT_TEAM in ios/App/App.xcodeproj. Pick the team under Signing & Capabilities in Xcode.")
	}

	work, err := os.MkdirTemp("", "ra-ios-")
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(work)

	//a CocoaPods project builds from its workspace, an SPM one from the project
	source := []string{"-project", "ios/App/App.xcodeproj"}
	if support.FileExists("ios/App/App.xcworkspace") {
		source = []string{"-workspace", "ios/App/App.xcworkspace"}
	}

	archive := filepath.Join(work, "App.xcarchive")
	args := append([]string{"archive"}, source...)
	args = append(args, "-scheme", "App", "-configuration", "Release", "-destination", "generic/platform=iOS", "-archivePath", archive, "CODE_SIGNING_ALLOWED=NO")
	if err := run("xcodebuild", args...); err != nil {
		return "", errors.New("xcodebuild archive failed.")
	}

	options := filepath.Join(work, "ExportOptions.plist")
	plist := `<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
    <key>method</key>
    <string>app-store-connect</string>
    <key>destination</key>
    <string>export</string>
    <key>teamID</key>
    <string>` + team[1] + `</string>
    <key>signingStyle</key>
    <string>automatic</string>
    <key>manageAppVersionAndBuildNumber</key>
    <false/>
</dict>
</plist>
`
	if err := os.WriteFile(options, []byte(plist), 0644); err != nil {
		return "", err
	}

	exported := filepath.Join(work, "export")
	args = []string{"-exportArchive", "-archivePath", archive, "-exportOptionsPlist", options, "-exportPath", exported, "-allowProvisioningUpdates"}
	if key, issuer, path := os.Getenv("APPLE_API_KEY"), os.Getenv("APPLE_API_ISSUER"), os.Getenv("APPLE_API_KEY_PATH"); key != "" && issuer != "" && path != "" {
		args = append(args, "-authenticationKeyPath", support.ExpandHome(path), "-authenticationKeyID", key, "-authenticationKeyIssuerID", issuer)
	}

	if err := run("xcodebuild", args...); err != nil {
		return "", errors.New("xcodebuild -exportArchive failed.")
	}

	ipas, _ := filepath.Glob(filepath.Join(exported, "*.ipa"))
	if len(ipas) == 0 {
		return "", errors.New("The export made no .ipa.")
	}

	if err := os.MkdirAll(dir, 0755); err != nil {
		return "", err
	}

	//copied: the temp folder can be on another drive
	ipa, _ := filepath.Abs(filepath.Join(dir, app.Name+"_"+app.Version+".ipa"))
	return ipa, support.CopyRecursive(ipas[0], ipa)
}

func run(name string, args ...string) error {
	cmd := exec.Command(name, args...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	return cmd.Run()
}
