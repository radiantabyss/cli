package commands

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/radiantabyss/cli/src/console"
	"github.com/radiantabyss/cli/src/support"
)

// ReleaserRegistry maps a project type to what builds its release files after the
// version is tagged. Populated by the cli package at startup; see BuilderRegistry
// for the rationale.
var ReleaserRegistry = map[string]func(*Options) error{}

var rePackageVersion = regexp.MustCompile(`"version"\s*:\s*"([^"]*)"`)
var reLockRootVersion = regexp.MustCompile(`"packages"\s*:\s*\{\s*""\s*:\s*\{[^{}]*?"version"\s*:\s*"([^"]*)"`)
var reCargoVersion = cargoPackageKey("version")
var reCargoName = cargoPackageKey("name")
var reReleaseVersion = regexp.MustCompile(`^\d+\.\d+\.\d+$`)

// cargoPackageKey matches a key's value in Cargo.toml's [package] section: the
// header, any lines that don't start a new section, then the key's line.
func cargoPackageKey(key string) *regexp.Regexp {
	return regexp.MustCompile(`(?m)^\[package\][^\n]*(?:\n[^\[\n][^\n]*|\n)*?\n` + key + `\s*=\s*"([^"]*)"`)
}

// ReleaseCommand sets the new version, commits it as "v{version}", tags that commit
// and pushes the branch and the tag: `ra release [version]`, the next patch version
// without one. Then it builds this platform's release files, for the project types
// that have them (tauri). vue, tauri and capacitor projects keep the version in
// package.json, desktop (rust) apps in Cargo.toml.
//
// When HEAD is already tagged with the current version, it only builds: the same
// version released from another platform, or again after a failed build.
func ReleaseCommand(options *Options) error {
	projectType := os.Getenv("PROJECT_TYPE")
	if !slices.Contains([]string{"vue", "tauri", "capacitor", "desktop"}, projectType) {
		return errors.New("There's nothing to release here. ra release works in vue, tauri, capacitor and desktop projects.")
	}

	file := "package.json"
	re := rePackageVersion
	if projectType == "desktop" {
		file = "Cargo.toml"
		re = reCargoVersion
	}

	contents := support.FileGetContents(file)
	match := re.FindStringSubmatch(contents)
	if match == nil {
		return errors.New("No version found in " + file + ".")
	}

	status, err := releaseGitOutput("status", "--porcelain")
	if err != nil {
		return errors.New("This folder isn't in a git repository.")
	}

	if status != "" {
		return errors.New("There are uncommitted changes. Commit or stash them first.")
	}

	if _, err := releaseGitOutput("symbolic-ref", "-q", "HEAD"); err != nil {
		return errors.New("Not on a branch. Check out the branch to release from first.")
	}

	//tags pushed from other machines count too
	if err := releaseGitRun("fetch", "--tags", "--quiet", "origin"); err != nil {
		return errors.New("Couldn't fetch the tags from origin.")
	}

	version := strings.TrimPrefix(options.Positional(0), "v")
	headTags, _ := releaseGitOutput("tag", "--points-at", "HEAD")

	releaser, hasReleaser := ReleaserRegistry[projectType]

	if (version == "" || version == match[1]) && slices.Contains(strings.Fields(headTags), "v"+match[1]) {
		if !hasReleaser {
			return errors.New("HEAD is already released as v" + match[1] + ".")
		}

		console.Log("HEAD is already v"+match[1]+", building its release files.", "light_cyan")
	} else if err := releaseTag(projectType, file, contents, re, match[1], version); err != nil {
		return err
	}

	if !hasReleaser {
		return nil
	}

	return releaser(options)
}

// releaseTag tags the new version (current's next patch when version is empty),
// committing it first when the file has another one, and pushes both.
func releaseTag(projectType, file, contents string, re *regexp.Regexp, current, version string) error {
	if version == "" {
		tags, _ := releaseGitOutput("tag", "--list", "v*")
		latest := LatestVersion("v" + current + "\n" + tags)
		if latest == nil {
			latest = []int{0, 0, 0}
		}

		version = fmt.Sprintf("%d.%d.%d", latest[0], latest[1], latest[2]+1)
	} else if !reReleaseVersion.MatchString(version) {
		return errors.New("The version must look like 1.2.3.")
	}

	tag := "v" + version
	if _, err := releaseGitOutput("rev-parse", "-q", "--verify", "refs/tags/"+tag); err == nil {
		return errors.New("The tag " + tag + " already exists.")
	}

	console.Log("Releasing "+tag+" (was "+current+")", "light_cyan")

	//the version is already set (bumped by hand, released elsewhere): only tag it
	if version != current {
		if err := releaseVersion(projectType, file, contents, re, version); err != nil {
			return err
		}
	}

	if err := releaseGitRun("tag", "-a", tag, "-m", tag); err != nil {
		return errors.New("Couldn't create the tag " + tag + ".")
	}

	if err := releaseGitRun("push", "--atomic", "origin", "HEAD", tag); err != nil {
		return errors.New(tag + " is ready locally, but the push failed. Push it with: git push --atomic origin HEAD " + tag)
	}

	console.Log("Tagged and pushed "+tag+".", "green")
	return nil
}

// releaseVersion writes the new version into the manifest and its lock file and
// commits them as the tag's name.
func releaseVersion(projectType, file, contents string, re *regexp.Regexp, version string) error {
	var err error

	contents = releaseReplace(contents, re, version)
	if err := support.FilePutContents(file, contents); err != nil {
		return err
	}

	if projectType == "desktop" {
		err = releaseCargoLock(contents, version)
	} else {
		err = releasePackageLock(version)
	}

	if err != nil {
		return err
	}

	if projectType == "capacitor" {
		if err := releaseNativeVersion(version); err != nil {
			return err
		}
	}

	//the tree was clean, so this stages only the version files
	if err := releaseGitRun("add", "-u"); err != nil {
		return errors.New("Couldn't stage the version change.")
	}

	if err := releaseGitRun("commit", "--quiet", "-m", "v"+version); err != nil {
		return errors.New("Couldn't commit the version change.")
	}

	return nil
}

// releasePackageLock sets the version in package-lock.json, when there is one, as
// `npm version` would: the root's and the root package's.
func releasePackageLock(version string) error {
	if !support.FileExists("package-lock.json") {
		return nil
	}

	lock := support.FileGetContents("package-lock.json")
	lock = releaseReplace(lock, rePackageVersion, version)
	lock = releaseReplace(lock, reLockRootVersion, version)

	return support.FilePutContents("package-lock.json", lock)
}

var reGradleVersionCode = regexp.MustCompile(`(?m)^(\s*versionCode\s+)\d+`)
var reGradleVersionName = regexp.MustCompile(`(?m)^(\s*versionName\s+)"[^"]*"`)
var reXcodeVersion = regexp.MustCompile(`(MARKETING_VERSION\s*=\s*)[^;\r\n]+`)
var reXcodeBuild = regexp.MustCompile(`(CURRENT_PROJECT_VERSION\s*=\s*)[^;\r\n]+`)

// nativeVersion is one version line in a native project: its pattern, and what
// replaces it (${1} keeping the key).
type nativeVersion struct {
	re          *regexp.Regexp
	replacement string
}

// releaseNativeVersion writes a capacitor app's version into its native projects, as
// written lines: android/app/build.gradle's versionName and versionCode, and the iOS
// project's MARKETING_VERSION and CURRENT_PROJECT_VERSION (in the .pbxproj, or an
// ios/*.xcconfig that sets them). The stores want an ever-increasing build number:
// 1.2.3 is 10203, so minor and patch stay under 100. A project that reads the version
// from package.json some other way has nothing to write.
func releaseNativeVersion(version string) error {
	var major, minor, patch int
	fmt.Sscanf(version, "%d.%d.%d", &major, &minor, &patch)
	code := fmt.Sprint(major*10000 + minor*100 + patch)

	android := []nativeVersion{{reGradleVersionCode, "${1}" + code}, {reGradleVersionName, `${1}"` + version + `"`}}
	ios := []nativeVersion{{reXcodeVersion, "${1}" + version}, {reXcodeBuild, "${1}" + code}}

	files := map[string][]nativeVersion{
		"android/app/build.gradle":              android,
		"ios/App/App.xcodeproj/project.pbxproj": ios,
	}

	xcconfigs, _ := filepath.Glob("ios/*.xcconfig")
	for _, xcconfig := range xcconfigs {
		files[filepath.ToSlash(xcconfig)] = ios
	}

	for file, versions := range files {
		if !support.FileExists(file) {
			continue
		}

		contents := support.FileGetContents(file)
		updated := contents
		for _, line := range versions {
			updated = line.re.ReplaceAllString(updated, line.replacement)
		}

		if updated == contents {
			continue
		}

		if err := support.FilePutContents(file, updated); err != nil {
			return err
		}
	}

	return nil
}

// releaseCargoLock sets the version of the app's own entry in Cargo.lock, when there
// is one, so the next cargo build doesn't change it again.
func releaseCargoLock(manifest, version string) error {
	name := reCargoName.FindStringSubmatch(manifest)
	if name == nil || !support.FileExists("Cargo.lock") {
		return nil
	}

	re := regexp.MustCompile(`(?m)^name = "` + regexp.QuoteMeta(name[1]) + `"\r?\nversion = "([^"]*)"`)
	lock := releaseReplace(support.FileGetContents("Cargo.lock"), re, version)

	return support.FilePutContents("Cargo.lock", lock)
}

// releaseReplace swaps the first match's group 1 for value.
func releaseReplace(contents string, re *regexp.Regexp, value string) string {
	m := re.FindStringSubmatchIndex(contents)
	if m == nil {
		return contents
	}

	return contents[:m[2]] + value + contents[m[3]:]
}

func releaseGitOutput(args ...string) (string, error) {
	out, err := exec.Command("git", args...).Output()
	return strings.TrimSpace(string(out)), err
}

func releaseGitRun(args ...string) error {
	cmd := exec.Command("git", args...)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	return cmd.Run()
}
