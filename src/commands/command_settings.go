package commands

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"

	"github.com/radiantabyss/cli/src/console"
	"github.com/radiantabyss/cli/src/support"
)

const settingsTemplate = `# User-level ra settings, loaded in every project before the project's own .ra,
# which overrides them. KEY=value lines; lines starting with # are comments.

# DeepL API key, for ra lang --translate
DEEPL_KEY=
`

// SettingsPath is the user-level .ra, in the user config folder.
func SettingsPath() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}

	return filepath.Join(dir, "ra", ".ra"), nil
}

// SettingsCommand opens the user-level .ra in the default text editor, creating
// it first when it doesn't exist.
func SettingsCommand(options *Options) error {
	file, err := SettingsPath()
	if err != nil {
		return err
	}

	if !support.FileExists(file) {
		if err := os.MkdirAll(filepath.Dir(file), 0777); err != nil {
			return err
		}

		//it holds api keys, so it's readable by this user only
		if err := os.WriteFile(file, []byte(settingsTemplate), 0600); err != nil {
			return err
		}
	}

	console.Log("Opening " + file)

	switch runtime.GOOS {
	case "windows":
		return exec.Command(settingsWindowsEditor(), file).Start()
	case "darwin":
		return exec.Command("open", "-t", file).Run()
	default:
		return exec.Command("xdg-open", file).Run()
	}
}

var reRegValue = regexp.MustCompile(`REG_(?:EXPAND_)?SZ\s+(.+)`)
var reWindowsEnvVar = regexp.MustCompile(`%([^%]+)%`)

// settingsWindowsEditor finds the program that opens .txt files: the user's choice,
// else the system's. .ra has no file association of its own, so opening it
// directly would only bring up the "open with" dialog. Notepad when there's none,
// or when the choice has no plain open command (as with the Windows 11 Notepad,
// which plain notepad.exe starts anyway).
func settingsWindowsEditor() string {
	progId := settingsRegQuery(`HKCU\Software\Microsoft\Windows\CurrentVersion\Explorer\FileExts\.txt\UserChoice`, "ProgId")
	if progId == "" {
		progId = settingsRegQuery(`HKCR\.txt`, "")
	}

	command := ""
	if progId != "" {
		command = settingsRegQuery(`HKCR\`+progId+`\shell\open\command`, "")
	}

	//the exe is the command's first part, quoted or up to the first space, e.g.
	//"C:\Program Files\Notepad++\notepad++.exe" "%1" or %SystemRoot%\system32\NOTEPAD.EXE %1
	exe := ""
	if strings.HasPrefix(command, `"`) {
		exe, _, _ = strings.Cut(command[1:], `"`)
	} else {
		exe, _, _ = strings.Cut(command, " ")
	}

	exe = reWindowsEnvVar.ReplaceAllStringFunc(exe, func(match string) string {
		return os.Getenv(match[1 : len(match)-1])
	})

	if exe == "" || !support.FileExists(exe) {
		return "notepad"
	}

	return exe
}

// settingsRegQuery reads a registry string value ("" for the key's default value).
func settingsRegQuery(key, name string) string {
	args := []string{"query", key, "/ve"}
	if name != "" {
		args = []string{"query", key, "/v", name}
	}

	out, err := exec.Command("reg", args...).Output()
	if err != nil {
		return ""
	}

	m := reRegValue.FindStringSubmatch(string(out))
	if m == nil {
		return ""
	}

	return strings.TrimSpace(m[1])
}
