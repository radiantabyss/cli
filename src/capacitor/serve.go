package capacitor

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/radiantabyss/cli/src/console"
	"github.com/radiantabyss/cli/src/support"
)

// How often www/ is looked at, and how long it must stay unchanged before a deploy: a
// front build writes its files and copies them a moment later.
const (
	servePoll   = 500 * time.Millisecond
	serveSettle = time.Second
)

// Serve is the phone's counterpart of front's `npm run serve`, run next to it when that
// one rebuilds front on save and copies it into www/. It rebuilds capacitor-app.js into
// www/ when app/ changes, injects it again after front overwrites index.html, and once
// www/ settles runs `cap run android`: sync, gradle build, install and launch.
//
// The app is reinstalled on every change, so expect a gradle build each time, not a hot
// reload. Native changes (plugins, the manifest) aren't watched: run it again.
//
// The target is a device's id, else the first phone connected, else the first emulator.
func Serve(target string) error {
	if !support.FileExists("android") {
		return errors.New("There's no android/ yet: add it once with npx cap add android.")
	}

	//gradle runs inside `cap run`, which takes it from JAVA_HOME
	_, home, err := FindJava()
	if err != nil {
		return err
	}

	if home != "" {
		_ = os.Setenv("JAVA_HOME", home)
	}

	if target == "" {
		if target, err = serveTarget(); err != nil {
			return err
		}
	}

	vite, err := nodeTool("vite/bin/vite.js", "build", "--watch", "--logLevel", "warn")
	if err != nil {
		return err
	}

	if err := vite.Start(); err != nil {
		return err
	}
	defer func() { _ = vite.Process.Kill() }()

	stopped := make(chan error, 1)
	go func() { stopped <- vite.Wait() }()

	console.Log("Watching "+Www+"/, target "+target, "light_cyan")

	last := wwwState(Www)
	changed := time.Now()
	pending := true

	for {
		select {
		case <-stopped:
			return errors.New("vite stopped watching app/.")
		case <-time.After(servePoll):
		}

		if state := wwwState(Www); state != last {
			last, changed, pending = state, time.Now(), true
			continue
		}

		if !pending || time.Since(changed) < serveSettle {
			continue
		}

		pending = false
		if !support.FileExists(Www+"/index.html") || !support.FileExists(Www+"/capacitor-app.js") {
			console.Log("Waiting for a build in "+Www+"/: front's serve copies one there, or run ra build.", "yellow")
			continue
		}

		if _, err := injectApp(Www); err != nil {
			console.Log(err.Error(), "red")
			continue
		}

		//what changes from here on, during the deploy too, is another deploy
		last = wwwState(Www)
		serveDeploy(target)
	}
}

func serveDeploy(target string) {
	started := time.Now()

	cap, err := nodeTool("@capacitor/cli/bin/capacitor", "run", "android", "--target", target)
	if err == nil {
		err = cap.Run()
	}

	took := fmt.Sprintf(" in %ds", int(time.Since(started).Round(time.Second).Seconds()))
	if err != nil {
		console.Log("cap run failed"+took, "red")
		return
	}

	console.Log("Deployed"+took, "green")
}

// wwwState tells one state of a folder's files from another, by path, size and time.
func wwwState(dir string) string {
	var state strings.Builder
	_ = filepath.WalkDir(dir, func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return nil
		}

		if info, err := entry.Info(); err == nil {
			fmt.Fprintf(&state, "%s|%d|%d\n", path, info.Size(), info.ModTime().UnixNano())
		}

		return nil
	})

	return state.String()
}

type device struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

func serveTarget() (string, error) {
	cap, err := nodeTool("@capacitor/cli/bin/capacitor", "run", "android", "--list", "--json")
	if err != nil {
		return "", err
	}

	cap.Stdout = nil
	output, err := cap.Output()
	if err != nil {
		return "", errors.New("Listing the Android devices failed (cap run android --list).")
	}

	target, phone, err := pickTarget(output)
	if err == nil && !phone {
		console.Log("No phone connected over adb, using an emulator.", "yellow")
	}

	return target, err
}

// pickTarget picks the first phone of cap's list, else its first emulator. A running
// emulator is listed as emulator-NNNN and one that isn't as "Name (emulator)"; anything
// else is a phone, over USB or Wi-Fi.
func pickTarget(output []byte) (id string, phone bool, err error) {
	var devices []device
	if start := bytes.IndexByte(output, '['); start != -1 {
		if err := json.Unmarshal(output[start:], &devices); err != nil {
			return "", false, errors.New("cap's list of Android devices couldn't be read: " + err.Error())
		}
	}

	if len(devices) == 0 {
		return "", false, errors.New("No Android device or emulator found. Create one in Android Studio.")
	}

	for _, device := range devices {
		if !strings.HasPrefix(device.ID, "emulator-") && !strings.HasSuffix(device.Name, "(emulator)") {
			return device.ID, true, nil
		}
	}

	return devices[0].ID, false, nil
}
