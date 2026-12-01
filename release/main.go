// Releases a new ra version.
//
//	go run ./release          the next patch version
//	go run ./release 1.4.0    that version
//
// It sets Version in src/commands/command_version.go, commits it as v<version>,
// tags that commit and pushes the branch and the tag together. The pushed tag
// starts the Release workflow, which builds every platform and publishes the
// GitHub release.
package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"

	"github.com/radiantabyss/cli/src/commands"
)

const versionFile = "src/commands/command_version.go"

var reVersionConst = regexp.MustCompile(`const Version = "[^"]*"`)
var reVersion = regexp.MustCompile(`^\d+\.\d+\.\d+$`)

func main() {
	//run from the module root (this file's parent folder), whatever the cwd is
	_, file, _, _ := runtime.Caller(0)
	if err := os.Chdir(filepath.Dir(filepath.Dir(file))); err != nil {
		fail(err.Error())
	}

	if status, _ := gitOutput("status", "--porcelain"); status != "" {
		fail("There are uncommitted changes. Commit or stash them first.")
	}

	if _, err := gitOutput("symbolic-ref", "-q", "HEAD"); err != nil {
		fail("Not on a branch. Check out the branch to release from first.")
	}

	//tags pushed from other machines count too
	if err := gitRun("fetch", "--tags", "--quiet", "origin"); err != nil {
		fail("Couldn't fetch the tags from origin.")
	}

	version := ""
	if len(os.Args) > 1 {
		version = strings.TrimPrefix(os.Args[1], "v")
	}

	if version == "" {
		tags, _ := gitOutput("tag", "--list", "v*")
		latest := commands.LatestVersion("v" + commands.Version + "\n" + tags)
		version = fmt.Sprintf("%d.%d.%d", latest[0], latest[1], latest[2]+1)
	} else if !reVersion.MatchString(version) {
		fail("The version must look like 1.2.3.")
	}

	tag := "v" + version
	if _, err := gitOutput("rev-parse", "-q", "--verify", "refs/tags/"+tag); err == nil {
		fail("The tag " + tag + " already exists.")
	}

	fmt.Println("Releasing " + tag + " (was " + commands.Version + ")")

	//the version is already set when it was bumped by hand: only tag it
	if version != commands.Version {
		setVersion(version)
	}

	if err := gitRun("tag", "-a", tag, "-m", tag); err != nil {
		fail("Couldn't create the tag " + tag + ".")
	}

	if err := gitRun("push", "--atomic", "origin", "HEAD", tag); err != nil {
		fail(tag + " is ready locally, but the push failed. Push it with: git push --atomic origin HEAD " + tag)
	}

	fmt.Println("Pushed " + tag + ", GitHub Actions builds and publishes the release now.")
}

// setVersion writes the version into the Version constant and commits it as
// v<version>.
func setVersion(version string) {
	contents, err := os.ReadFile(versionFile)
	if err != nil {
		fail(err.Error())
	}

	if !reVersionConst.Match(contents) {
		fail("No Version constant found in " + versionFile + ".")
	}

	contents = reVersionConst.ReplaceAll(contents, []byte(`const Version = "`+version+`"`))
	if err := os.WriteFile(versionFile, contents, 0666); err != nil {
		fail(err.Error())
	}

	if err := gitRun("commit", "--quiet", "-m", "v"+version, versionFile); err != nil {
		fail("Couldn't commit the version change.")
	}
}

func gitOutput(args ...string) (string, error) {
	out, err := exec.Command("git", args...).Output()
	return strings.TrimSpace(string(out)), err
}

func gitRun(args ...string) error {
	cmd := exec.Command("git", args...)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	return cmd.Run()
}

func fail(message string) {
	fmt.Println(message)
	os.Exit(1)
}
