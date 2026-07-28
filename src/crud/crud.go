// Package crud mirrors src/Crud/*.php. The file templates were extracted
// byte-for-byte from the PHP heredocs (see PORTING.md) and are embedded with
// placeholder tokens that get replaced per domain.
package crud

import (
	"embed"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/radiantabyss/cli/src/support"
)

//go:embed all:templates
var templatesFS embed.FS

// Laravel mirrors Crud\Laravel::run().
func Laravel(folderPath, namespace, modelName, itemName string) {
	generate("laravel", folderPath, replacer(namespace, modelName, itemName, ""))
}

// Vue mirrors Crud\Vue::run().
func Vue(folderPath, namespace, itemName, url string) {
	generate("vue", folderPath, replacer(namespace, "", itemName, url))
}

// Electron mirrors Crud\Electron::run().
func Electron(folderPath, namespace, modelName, itemName string) {
	generate("electron", folderPath, replacer(namespace, modelName, itemName, ""))
}

// Neutralino mirrors Crud\Neutralino::run().
func Neutralino(folderPath, namespace, modelName, itemName string) {
	generate("neutralino", folderPath, replacer(namespace, modelName, itemName, ""))
}

func replacer(namespace, modelName, itemName, url string) *strings.Replacer {
	return strings.NewReplacer(
		"__MODEL_NAME_SNAKE__", support.SnakeCase(modelName),
		"__MODEL_NAME__", modelName,
		"__ITEM_NAME_PLURAL__", support.Plural(itemName),
		"__ITEM_NAME__", itemName,
		"__NAMESPACE__", namespace,
		"__URL__", url,
	)
}

func generate(platform, folderPath string, repl *strings.Replacer) {
	root := "templates/" + platform

	_ = fs.WalkDir(templatesFS, root, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return nil
		}

		contents, err := templatesFS.ReadFile(path)
		if err != nil {
			return nil
		}

		rel := strings.TrimPrefix(path, root+"/")
		out := filepath.Join(support.Cwd(), folderPath, filepath.FromSlash(rel))

		_ = os.MkdirAll(filepath.Dir(out), 0777)
		_ = os.WriteFile(out, []byte(repl.Replace(string(contents))), 0666)

		return nil
	})
}
