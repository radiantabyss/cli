package commands

import (
	"fmt"
	"os"
	"strings"

	"github.com/radiantabyss/cli/src/console"
	"github.com/radiantabyss/cli/src/crud"
	"github.com/radiantabyss/cli/src/support"
)

// CrudCommand mirrors Commands\CrudCommand.
func CrudCommand(options *Options) error {
	if len(options.Args) == 0 && len(options.Flags) == 0 {
		fmt.Print(console.Red("Error!") + " Crud Domain name is required.")
		return nil
	}

	domain := options.Positional(0)
	force := options.Has("force")
	projectType := os.Getenv("PROJECT_TYPE")

	if projectType == "" {
		fmt.Print(console.Red("Error!") + " Project could not be identified. Call this command in the root folder of the project.")
		return nil
	}

	//split domain on / and \ and pascal-case each part
	var parts []string
	for _, part := range strings.Split(domain, "/") {
		for _, p := range strings.Split(part, "\\") {
			parts = append(parts, support.PascalCase(p))
		}
	}

	folderPath := "app/Domains/" + strings.Join(parts, "/")
	namespace := strings.Join(parts, "\\")
	modelName := strings.Join(parts, "")
	itemName := strings.Join(parts, " ")

	kebab := make([]string, len(parts))
	for i, p := range parts {
		kebab[i] = strings.ReplaceAll(support.SnakeCase(p), "_", "-")
	}
	url := "/" + strings.Join(kebab, "/")

	if support.FileExists(folderPath) && !force {
		fmt.Print(console.Red("Error!") + " A Domain with this name already exists.")
		return nil
	}

	switch projectType {
	case "laravel":
		crud.Laravel(folderPath, namespace, modelName, itemName)
	case "electron":
		crud.Electron(folderPath, namespace, modelName, itemName)
	case "vue":
		crud.Vue(folderPath, namespace, itemName, url)
	case "neutralino":
		//NOTE: mirrors the PHP argument order, which passes item_name as
		//model_name and url as item_name into Crud\Neutralino::run().
		crud.Neutralino(folderPath, namespace, itemName, url)
	default:
		fmt.Print(console.Red("Error!") + " Project could not be identified. Call this command in the root folder of the project.")
	}

	return nil
}
