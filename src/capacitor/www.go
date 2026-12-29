package capacitor

import (
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"regexp"
	"strings"

	"github.com/radiantabyss/cli/src/console"
	"github.com/radiantabyss/cli/src/support"
)

// Front is the folder of the shared Vue app, next to the capacitor project.
const Front = "../front"

// Www is what cap copies into the native projects (capacitor.config.json's webDir).
const Www = "www"

// BuildWww fills www/: front's build, with the app's own (app/, capacitor-app.js) in
// it and injected. A mode is vite's --mode for both: "release" builds them with front's
// .env.release (the production urls), none with its local .env.
func BuildWww(mode string) error {
	WarnMissingEnv(mode)

	if err := buildFront(mode); err != nil {
		return err
	}

	dist := Front + "/dist"
	if !support.FileExists(dist + "/index.html") {
		return errors.New("The front's build made no dist/index.html.")
	}

	//`ra build` links dist/'s symlinks (uploads) to the backend's files: not for a phone
	support.RemoveSymlinks(dist, support.CollectSymlinks(dist))

	support.EmptyDirRecursive(Www)
	if err := support.CopyRecursive(dist, Www); err != nil {
		return err
	}

	args := []string{"build"}
	if mode != "" {
		args = append(args, "--mode="+mode)
	}

	vite, err := nodeTool("vite/bin/vite.js", args...)
	if err != nil {
		return err
	}

	if err := vite.Run(); err != nil {
		return errors.New("Building capacitor-app.js failed.")
	}

	_, err = injectApp(Www)
	return err
}

// WarnMissingEnv warns when the front has no .env file for the mode: vite says nothing
// and builds with .env, so a release would have the dev setup's urls.
func WarnMissingEnv(mode string) {
	if mode != "" && !support.FileExists(Front+"/.env."+mode) {
		console.Log("Warning: "+Front+"/.env."+mode+" is missing, building with the front's .env.", "yellow")
	}
}

// buildFront builds front's dist/ with its own npm script: build-mobile when it has a
// build of its own for the phone, else build, with :{mode} after it. A front with
// neither is built by `ra build`.
func buildFront(mode string) error {
	if !support.FileExists(Front + "/package.json") {
		return errors.New("The front wasn't found at " + Front + ".")
	}

	script, err := frontScript(support.FileGetContents(Front+"/package.json"), mode)
	if err != nil {
		return err
	}

	//a front's `ra build` then only builds dist/, instead of making the web release
	_ = os.Setenv("RA_PLAIN_BUILD", "1")

	if script != "" {
		return Npm("npm", "--prefix", Front, "run", script)
	}

	//a failed vite build would leave the last build's dist/ there, to be shipped
	support.DeleteRecursive(Front + "/dist")

	ra, err := os.Executable()
	if err != nil {
		return err
	}

	args := []string{"build"}
	if mode != "" {
		args = append(args, "--env="+mode)
	}

	cmd := exec.Command(ra, args...)
	cmd.Dir = Front
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	if err := cmd.Run(); err != nil {
		return errors.New("Building the front failed.")
	}

	return nil
}

// frontScript picks the script that builds front, "" when it has none for the mode. A
// front with build-mobile must have it for the mode too: its web build isn't the phone's.
func frontScript(packageJSON, mode string) (string, error) {
	var pkg struct {
		Scripts map[string]string `json:"scripts"`
	}
	if err := json.Unmarshal([]byte(packageJSON), &pkg); err != nil {
		return "", errors.New("The front's package.json couldn't be read: " + err.Error())
	}

	suffix := ""
	if mode != "" {
		suffix = ":" + mode
	}

	if _, ok := pkg.Scripts["build-mobile"]; ok {
		if _, ok := pkg.Scripts["build-mobile"+suffix]; !ok {
			return "", errors.New("The front's package.json has a build-mobile script but no build-mobile" + suffix + ".")
		}

		return "build-mobile" + suffix, nil
	}

	if _, ok := pkg.Scripts["build"+suffix]; ok {
		return "build" + suffix, nil
	}

	return "", nil
}

var reModuleScript = regexp.MustCompile(`<script\b[^>]*type="module"[^>]*\bsrc="([^"]+)"[^>]*></script>`)

// injectApp swaps front's module script in index.html for capacitor-app.js and hands
// front's url over as VUE_SCRIPT_URL. The app loads front itself once its routes are
// registered (app/Providers/AppProvider.js), so front's first IPC call always finds
// them. It says whether it rewrote the page: false when it was already done.
func injectApp(www string) (bool, error) {
	index := www + "/index.html"
	html := support.FileGetContents(index)
	if strings.Contains(html, "capacitor-app.js") {
		return false, nil
	}

	front := reModuleScript.FindStringSubmatch(html)
	if front == nil {
		return false, errors.New("Could not find front's module script tag in " + index + ".")
	}

	url, err := json.Marshal(front[1])
	if err != nil {
		return false, err
	}

	tags := "<script>window.VUE_SCRIPT_URL = " + string(url) + ";</script>\n" +
		`    <script type="module" src="capacitor-app.js"></script>`

	return true, os.WriteFile(index, []byte(strings.Replace(html, front[0], tags, 1)), 0644)
}

// nodeTool is one of the app's node tools, by its script in node_modules. It's run with
// node itself: npx is a batch file on windows, which asks to terminate on every ctrl+c.
func nodeTool(script string, args ...string) (*exec.Cmd, error) {
	path := "node_modules/" + script
	if !support.FileExists(path) {
		return nil, errors.New(path + " not found: run npm install first.")
	}

	cmd := exec.Command("node", append([]string{path}, args...)...)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	return cmd, nil
}
