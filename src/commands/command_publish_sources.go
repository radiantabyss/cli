package commands

import (
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"github.com/radiantabyss/cli/src/support"
)

// PublishSourcesCommand mirrors Commands\PublishSourcesCommand — splits the
// sources monorepo folders into per-boilerplate branches and pushes them.
func PublishSourcesCommand(options *Options) error {
	//change cwd
	cwd := filepath.Join(support.Cwd(), "..", "sources")
	if err := os.Chdir(cwd); err != nil {
		return err
	}

	//checkout the base branch
	mainBranch := "master"
	support.ShellExec("git checkout " + mainBranch)

	//update the base branch
	support.ShellExec("git pull origin " + mainBranch)

	entries, _ := os.ReadDir(cwd)
	var branches []string
	for _, entry := range entries {
		if entry.Name() == ".git" || !entry.IsDir() {
			continue
		}

		branches = append(branches, entry.Name())
	}

	//fetch every tag; they live on the boilerplate commits, not on the base branch
	support.ShellExec("git fetch origin --tags --force")

	for _, branch := range branches {
		//tags are shared by all boilerplate branches, so bump the highest one
		version := "v1.0.0"
		if latest := latestVersion(support.ShellExec("git tag -l v*")); latest != nil {
			version = "v" + strconv.Itoa(latest[0]) + "." + strconv.Itoa(latest[1]) + "." + strconv.Itoa(latest[2]+1)
		}

		//checkout to a new temporary branch
		support.ShellExec("git checkout -B temp_" + branch + " " + mainBranch)

		//remove all files except the folder of interest
		for _, other := range branches {
			if branch != other {
				support.DeleteRecursive(other)
			}
		}

		//commit changes
		support.ShellExec("git add .")
		support.ShellExec("git commit -m \"" + version + "\"")

		//tag this commit
		support.ShellExec("git tag " + version)

		//force move the branch pointer to the current commit
		support.ShellExec("git branch -f " + branch)
		support.ShellExec("git checkout " + branch)

		//delete temp branch
		support.ShellExec("git branch -D temp_" + branch)

		//push changes to remote
		support.ShellExec("git push origin " + branch + " --force")
		support.ShellExec("git push origin " + version)

		//checkout to the base branch before processing the next folder
		support.ShellExec("git checkout " + mainBranch)
	}

	return nil
}

// latestVersion returns the highest vX.Y.Z among the given tag lines, or nil.
func latestVersion(tags string) []int {
	var latest []int
	for _, tag := range strings.Fields(tags) {
		match := reSemverTag.FindStringSubmatch(tag)
		if match == nil {
			continue
		}

		current := make([]int, 3)
		for i := range current {
			current[i], _ = strconv.Atoi(match[i+1])
		}

		if latest == nil || compareVersions(current, latest) > 0 {
			latest = current
		}
	}

	return latest
}

func compareVersions(a, b []int) int {
	for i := range a {
		if a[i] != b[i] {
			return a[i] - b[i]
		}
	}

	return 0
}

var reSemverTag = regexp.MustCompile(`^v(\d+)\.(\d+)\.(\d+)$`)
