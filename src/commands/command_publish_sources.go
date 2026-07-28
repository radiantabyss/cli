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

	reFatal := regexp.MustCompile(`fatal`)

	for _, branch := range branches {
		var version string

		//check if branch exists
		if !reFatal.MatchString(support.ShellExec("git show-ref --verify --quiet refs/heads/" + branch)) {
			//branch exists; get its latest version
			currentVersion := strings.TrimSpace(support.ShellExec("git tag -l"))
			if currentVersion == "" {
				currentVersion = "v1.0.0"
			}

			version = incrementVersion(currentVersion)
		} else {
			//branch doesn't exist; create it with an initial version of v1.0.0
			version = "v1.0.0"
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
		support.ShellExec("git commit -m '" + version + "'")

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

func incrementVersion(version string) string {
	parts := strings.SplitN(version, ".", 3)
	if len(parts) < 3 {
		return version
	}

	patch, _ := strconv.Atoi(parts[2])
	return parts[0] + "." + parts[1] + "." + strconv.Itoa(patch+1)
}
