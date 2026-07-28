package commands

import (
	"os"
	"path"
	"regexp"
	"strings"

	"github.com/radiantabyss/cli/src/support"
)

var reSassExt = regexp.MustCompile(`\.scss$`)

// SassCommand mirrors Commands\SassCommand — regenerates app/Sass/app.scss.
func SassCommand(options *Options) error {
	contents := "@import \"abstracts/settings\";\n" +
		"@import \"abstracts/mixins\";\n"

	files := support.GetFilesRecursive("app/Sass")
	currentFolder := ""

	skipped := map[string]bool{
		"app.scss":                 true,
		"abstracts/_settings.scss": true,
		"abstracts/_mixins.scss":   true,
	}

	normalize := func(file string) string {
		file = strings.TrimPrefix(file, support.Cwd()+string(os.PathSeparator))
		file = strings.ReplaceAll(file, "\\", "/")
		return strings.ReplaceAll(file, "app/Sass/", "")
	}

	appendImport := func(file string) {
		dirname := path.Dir(file)
		if currentFolder != dirname {
			contents += "\n"
			currentFolder = dirname
		}

		contents += "@import \"" + reSassExt.ReplaceAllString(strings.ReplaceAll(file, "/_", "/"), "") + "\";\n"
	}

	//place vendor at the top
	for _, f := range files {
		file := normalize(f)
		if skipped[file] || !strings.HasPrefix(file, "vendor") {
			continue
		}

		appendImport(file)
	}

	//add the rest of the files
	for _, f := range files {
		file := normalize(f)
		if skipped[file] || strings.HasPrefix(file, "vendor") {
			continue
		}

		appendImport(file)
	}

	return support.FilePutContents("app/Sass/app.scss", contents)
}
