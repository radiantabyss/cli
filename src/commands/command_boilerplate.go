package commands

import (
	"archive/zip"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/radiantabyss/cli/src/console"
	"github.com/radiantabyss/cli/src/support"
)

var boilerplates = []string{"laravel", "vue", "tauri", "capacitor", "realtime"}

// BoilerplateCommand mirrors Commands\BoilerplateCommand.
func BoilerplateCommand(options *Options) error {
	cwd := support.Cwd()
	if isDevScript() {
		cwd = cwd + "/test"
	}

	boilerplate := options.Positional(0)

	if options.Has("help") {
		boilerplateHelp()
		return nil
	}

	if isDevScript() {
		_ = os.Mkdir(cwd, 0777)
	}

	if !boilerplateValidate(boilerplate) {
		return nil
	}

	if !boilerplateValidateDirectory(cwd, options) {
		return nil
	}

	if !boilerplateDownload(cwd, boilerplate) {
		return nil
	}

	if !boilerplateExtract(cwd) {
		return nil
	}

	//copy
	_ = support.CopyRecursive(cwd+"/sources-"+boilerplate+"/"+boilerplate, "")
	support.DeleteRecursive(cwd + "/sources-" + boilerplate)

	if isDevScript() {
		support.DeleteRecursive(cwd)
	}

	fmt.Print(console.Green("Success!"))
	return nil
}

func boilerplateHelp() {
	fmt.Print(console.Normal("This command will copy the selected boilerplate from ") +
		console.LightPurple("https://github.com/radiantabyss/sources") +
		console.Normal(" into the current directory.") + "\n" +
		console.Normal("Example: ") + console.Green("ra boilerplate vue") + console.Normal(" will copy the contents of ") +
		console.LightPurple("https://github.com/radiantabyss/sources/archive/refs/heads/vue.zip") +
		console.Normal(" into the current directory.") + "\n" +
		console.Normal("Note: If the directory is not empty the command will not continue unless ") +
		console.Yellow("--force") +
		console.Normal(" parameter is added.") + "\n" +
		"\n" +
		console.Normal("Available boilerplates:") + "\n")

	for _, boilerplate := range boilerplates {
		fmt.Print(console.Green(boilerplate) + "\n")
	}
}

func boilerplateValidate(boilerplate string) bool {
	for _, b := range boilerplates {
		if boilerplate == b {
			return true
		}
	}

	fmt.Print(console.Red("Error: ") + console.Normal("Boilerplate is not valid.") + "\n\n" +
		console.Normal("Available boilerplates:") + "\n")

	for _, b := range boilerplates {
		fmt.Print(console.Green(b) + "\n")
	}

	return false
}

func boilerplateValidateDirectory(cwd string, options *Options) bool {
	entries, _ := os.ReadDir(cwd)

	cwdIsEmpty := true
	for _, entry := range entries {
		if entry.Name() == ".git" || entry.Name() == ".gitignore" {
			continue
		}

		cwdIsEmpty = false
		break
	}

	if !cwdIsEmpty && !options.Has("force") {
		fmt.Print(console.Red("Error: ") + console.Normal("Directory is not empty. Use ") + console.Yellow("--force") + console.Normal(" ignore current contents."))
		return false
	}

	return true
}

func boilerplateDownload(cwd, boilerplate string) bool {
	url := "https://github.com/radiantabyss/sources/archive/refs/heads/" + boilerplate + ".zip"

	if _, err := os.Stat(cwd); err != nil {
		console.Error(cwd + " is not writable or does not exist.")
		return false
	}

	resp, err := http.Get(url)
	if err != nil {
		console.Error(err.Error())
		return false
	}
	defer resp.Body.Close()

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		console.Error(err.Error())
		return false
	}

	if err := support.FilePutContents("boilerplate.zip", string(data)); err != nil {
		console.Error(cwd + " is not writable or does not exist.")
		return false
	}

	return true
}

func boilerplateExtract(cwd string) bool {
	zipPath := filepath.Join(support.Cwd(), "boilerplate.zip")

	reader, err := zip.OpenReader(zipPath)
	if err != nil {
		console.Error(err.Error())
		return false
	}

	ok := boilerplateExtractFiles(cwd, reader)

	//closed before removing: windows can't delete a file that's still open
	reader.Close()
	_ = os.Remove(zipPath)

	return ok
}

func boilerplateExtractFiles(cwd string, reader *zip.ReadCloser) bool {
	for _, f := range reader.File {
		path := filepath.Join(cwd, filepath.FromSlash(f.Name))

		//zip-slip guard
		if path != filepath.Clean(cwd) && !strings.HasPrefix(path, filepath.Clean(cwd)+string(os.PathSeparator)) {
			continue
		}

		if f.FileInfo().IsDir() {
			_ = os.MkdirAll(path, 0777)
			continue
		}

		_ = os.MkdirAll(filepath.Dir(path), 0777)

		rc, err := f.Open()
		if err != nil {
			console.Error(err.Error())
			return false
		}

		data, err := io.ReadAll(rc)
		rc.Close()
		if err != nil {
			console.Error(err.Error())
			return false
		}

		if err := os.WriteFile(path, data, f.Mode().Perm()|0200); err != nil {
			console.Error(err.Error())
			return false
		}
	}

	return true
}
