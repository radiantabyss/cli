package builders

import (
	"errors"
	"github.com/radiantabyss/cli/src/commands"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/radiantabyss/cli/src/console"
	"github.com/radiantabyss/cli/src/support"
)

// ElectronBuilder mirrors Builders\ElectronBuilder.
func ElectronBuilder(options *commands.Options) error {
	electronSetVersion(options)

	if err := electronCopyFront(options); err != nil {
		return err
	}

	electronFixSprites()

	if err := electronBuild(options); err != nil {
		return err
	}

	electronPublish()

	return nil
}

var reVersionJson = regexp.MustCompile(`"version": ".*?"`)

func electronSetVersion(options *commands.Options) {
	if !options.Has("version") {
		return
	}

	console.Log("setting version to " + options.Get("version"))

	contents := support.FileGetContents("package.json")
	contents = reVersionJson.ReplaceAllLiteralString(contents, `"version": "`+options.Get("version")+`"`)
	_ = support.FilePutContents("package.json", contents)
}

func electronCopyFront(options *commands.Options) error {
	console.Log("copying front")

	frontPath := os.Getenv("FRONT_PATH")

	//check if front path is defined correctly
	if !support.FileExists(frontPath) {
		return errors.New("FRONT_PATH is invalid, folder not found.")
	}

	//if front isn't built, build it
	if !support.FileExists(frontPath+"/release") || options.Has("front") {
		if options.Has("front") {
			console.Log("building front.")
		} else {
			console.Log("front is not built, building it.")
		}

		cwd := support.Cwd()
		_ = os.Chdir(filepath.Join(cwd, frontPath))
		support.ShellExec("ra build")
		_ = os.Chdir(cwd)
	}

	if !support.FileExists(frontPath + "/release") {
		return errors.New("Vue Builder failed.")
	}

	_ = support.CopyRecursive(frontPath+"/release", "front")

	//change index.php to index.html
	_ = support.Rename("front/index.php", "front/index.html")

	//delete useless files
	support.Unlink("front/404.php")
	support.Unlink("front/.htaccess")

	//move static folders outside so it isn't included in asar
	entries, _ := os.ReadDir(filepath.Join(support.Cwd(), "front"))
	support.EnsureDir("static")

	for _, entry := range entries {
		name := entry.Name()
		if name == "index.html" || name == "assets" || name == "sprites.svg" {
			continue
		}

		_ = support.CopyRecursive("front/"+name, "static/"+name)
		support.DeleteRecursive("front/" + name)
	}

	console.Log("finished copying front")
	return nil
}

var reSpriteVersionJs = regexp.MustCompile(`/sprites\.svg\?v=\$\{.*?\.version\}`)

func electronFixSprites() {
	console.Log("fixing sprites")

	entries, _ := os.ReadDir(filepath.Join(support.Cwd(), "front/assets"))

	file := ""
	for _, entry := range entries {
		file = entry.Name()
		if strings.Contains(file, "SpriteComponent") {
			break
		}
	}

	contents := support.FileGetContents("front/assets/" + file)
	contents = reSpriteVersionJs.ReplaceAllString(contents, "")
	_ = support.FilePutContents("front/assets/"+file, contents)

	//add sprites.svg contents to index.html
	sprites := support.FileGetContents("front/sprites.svg")
	indexContents := support.FileGetContents("front/index.html")
	indexContents = strings.ReplaceAll(indexContents, "</body>", sprites+"</body>")
	_ = support.FilePutContents("front/index.html", indexContents)

	//delete sprites file (delete_recursive is a no-op on plain files, kept for parity)
	support.DeleteRecursive("front/sprites.svg")
}

func electronBuild(options *commands.Options) error {
	console.Log("building")

	//use env prod
	_ = support.Rename(".env", ".env.temp")
	_ = support.Rename(".env.prod", ".env")

	//build
	command := "npx electron-builder build"
	if options.Has("pack") {
		command += " --dir"
	}
	response := support.ShellExec(command)

	//restore env
	_ = support.Rename(".env", ".env.prod")
	_ = support.Rename(".env.temp", ".env")

	if strings.Contains(response, "The process cannot access the file because it is being used by another process") {
		return errors.New("Electron Builder failed. app.asar is locked by another process.")
	}

	if regexp.MustCompile(`remove .*?: Access is denied.`).MatchString(response) {
		return errors.New("Electron Builder failed. Another instance of the app is open.")
	}

	//check if build was successful
	if !support.FileExists("dist") {
		return errors.New("Electron Builder failed.")
	}

	support.DeleteRecursive("front")
	support.DeleteRecursive("static")
	console.Log("build finished")

	return nil
}

func electronPublish() {
	console.Log("publishing")
	//something
}
