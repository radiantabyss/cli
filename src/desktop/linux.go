package desktop

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"crypto/md5"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"time"

	"github.com/radiantabyss/cli/src/support"
)

// debArch is the arch in .deb and AppImage names, as Tauri names them.
func debArch() string {
	return map[string]string{"amd64": "amd64", "arm64": "arm64", "386": "i386"}[runtime.GOARCH]
}

// desktopEntry is the app's .desktop entry. Its icon and StartupWMClass are APP_ID, the
// window's app id (Wayland) and class (X11), so the desktop shows the running window
// under this entry's name and icon.
func (app *App) desktopEntry() string {
	categories := app.Category
	if categories == "" {
		categories = "Utility"
	}

	return "[Desktop Entry]\nType=Application\nName=" + app.Name + "\nComment=" + app.Description +
		"\nExec=" + app.Name + "\nIcon=" + app.ID + "\nCategories=" + categories + ";\nStartupWMClass=" + app.ID +
		"\nTerminal=false\n"
}

// iconSize is a png's width and height as the icon theme's folder names it (512x512).
func iconSize(png []byte) string {
	if len(png) < 24 {
		return "512x512"
	}

	return fmt.Sprintf("%dx%d", binary.BigEndian.Uint32(png[16:20]), binary.BigEndian.Uint32(png[20:24]))
}

var reDebName = regexp.MustCompile(`[^a-z0-9.+-]+`)

// Deb builds {Name}_{Version}_{arch}.deb into dir: the binary in /usr/bin, its .desktop
// entry and icon, depending on [package.metadata.installer] deb_depends, which apt
// installs with it.
func (app *App) Deb(binary, dir string) (string, error) {
	icon, err := os.ReadFile(Asset("icon.png"))
	if err != nil {
		return "", errors.New("assets/icon.png not found: the app's icon on linux.")
	}

	exe, err := os.ReadFile(binary)
	if err != nil {
		return "", err
	}

	files := []debFile{
		{"usr/bin/" + app.Name, exe, 0755},
		{"usr/share/applications/" + app.ID + ".desktop", []byte(app.desktopEntry()), 0644},
		{"usr/share/icons/hicolor/" + iconSize(icon) + "/apps/" + app.ID + ".png", icon, 0644},
	}

	data, size, err := debData(files)
	if err != nil {
		return "", err
	}

	pkg := strings.Trim(reDebName.ReplaceAllString(strings.ToLower(app.Name), "-"), "-.")
	control := "Package: " + pkg + "\nVersion: " + app.Version + "\nArchitecture: " + debArch() +
		"\nMaintainer: " + app.Publisher + "\nInstalled-Size: " + fmt.Sprint((size+1023)/1024) +
		"\nSection: utils\nPriority: optional\n"
	if app.Homepage != "" {
		control += "Homepage: " + app.Homepage + "\n"
	}
	if len(app.DebDepends) > 0 {
		control += "Depends: " + strings.Join(app.DebDepends, ", ") + "\n"
	}
	control += "Description: " + app.Description + "\n"
	for _, line := range strings.Split(strings.TrimSpace(app.LongDescription), "\n") {
		if app.LongDescription == "" {
			break
		}

		if strings.TrimSpace(line) == "" {
			line = "."
		}
		control += " " + line + "\n"
	}

	var sums strings.Builder
	for _, file := range files {
		sum := md5.Sum(file.data)
		sums.WriteString(hex.EncodeToString(sum[:]) + "  " + file.path + "\n")
	}

	controlTar, _, err := debData([]debFile{
		{"control", []byte(control), 0644},
		{"md5sums", []byte(sums.String()), 0644},
	})
	if err != nil {
		return "", err
	}

	//an ar archive of debian-binary, control.tar.gz and data.tar.gz, in that order
	var deb bytes.Buffer
	deb.WriteString("!<arch>\n")
	for _, member := range []struct {
		name string
		data []byte
	}{{"debian-binary", []byte("2.0\n")}, {"control.tar.gz", controlTar}, {"data.tar.gz", data}} {
		fmt.Fprintf(&deb, "%-16s%-12d%-6d%-6d%-8s%-10d`\n", member.name, time.Now().Unix(), 0, 0, "100644", len(member.data))
		deb.Write(member.data)
		if len(member.data)%2 == 1 {
			deb.WriteByte('\n')
		}
	}

	if err := os.MkdirAll(dir, 0755); err != nil {
		return "", err
	}

	file := filepath.Join(dir, app.FileName(debArch()+".deb"))
	return file, os.WriteFile(file, deb.Bytes(), 0644)
}

type debFile struct {
	path string
	data []byte
	mode int64
}

// debData tars and gzips files as root's, with the folders they're in, and says
// how many bytes they hold.
func debData(files []debFile) ([]byte, int, error) {
	var out bytes.Buffer
	gz := gzip.NewWriter(&out)
	tw := tar.NewWriter(gz)
	now := time.Now()
	size := 0
	dirs := map[string]bool{}

	for _, file := range files {
		parts := strings.Split(file.path, "/")
		for i := 1; i < len(parts); i++ {
			dir := strings.Join(parts[:i], "/") + "/"
			if dirs[dir] {
				continue
			}

			dirs[dir] = true
			header := &tar.Header{Name: "./" + dir, Mode: 0755, Typeflag: tar.TypeDir, ModTime: now, Uname: "root", Gname: "root"}
			if err := tw.WriteHeader(header); err != nil {
				return nil, 0, err
			}
		}

		header := &tar.Header{Name: "./" + file.path, Mode: file.mode, Size: int64(len(file.data)), Typeflag: tar.TypeReg, ModTime: now, Uname: "root", Gname: "root"}
		if err := tw.WriteHeader(header); err != nil {
			return nil, 0, err
		}

		if _, err := tw.Write(file.data); err != nil {
			return nil, 0, err
		}

		size += len(file.data)
	}

	if err := tw.Close(); err != nil {
		return nil, 0, err
	}

	if err := gz.Close(); err != nil {
		return nil, 0, err
	}

	return out.Bytes(), size, nil
}

// AppImage builds the thin {Name}_{Version}_{arch}.AppImage into dir: the binary, its
// .desktop entry and icon, and none of the libraries it uses (GTK, the tray's
// appindicator), which the desktop already has. assets/linux/AppRun starts it, and
// says what to install when one is missing. Needs appimagetool on PATH, or its path
// in APPIMAGETOOL.
func (app *App) AppImage(binary, dir string) (string, error) {
	tool := os.Getenv("APPIMAGETOOL")
	if tool == "" {
		tool = "appimagetool"
	}

	if _, err := exec.LookPath(tool); err != nil {
		return "", errors.New(tool + " not found. Install it (github.com/AppImage/appimagetool), or set APPIMAGETOOL to its path in .ra.")
	}

	apprun := Asset("linux/AppRun")
	if apprun == "" {
		return "", errors.New("assets/linux/AppRun not found: the AppImage's launcher.")
	}

	icon, err := os.ReadFile(Asset("icon.png"))
	if err != nil {
		return "", errors.New("assets/icon.png not found: the app's icon on linux.")
	}

	exe, err := os.ReadFile(binary)
	if err != nil {
		return "", err
	}

	work, err := os.MkdirTemp("", "ra-appimage-")
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(work)

	//usr/ as a package installs it, and the .desktop entry and the icon once more at the
	//top, where appimagetool and desktop integration look for them
	appDir := filepath.Join(work, app.Name+".AppDir")
	launcher := strings.ReplaceAll(strings.ReplaceAll(support.FileGetContents(apprun), "\r\n", "\n"), "__NAME__", app.Name)
	entry := []byte(app.desktopEntry())

	for path, file := range map[string]struct {
		data []byte
		mode os.FileMode
	}{
		"usr/bin/" + app.Name:                                                    {exe, 0755},
		"usr/share/applications/" + app.ID + ".desktop":                          {entry, 0644},
		"usr/share/icons/hicolor/" + iconSize(icon) + "/apps/" + app.ID + ".png": {icon, 0644},
		app.ID + ".desktop":                                                      {entry, 0644},
		app.ID + ".png":                                                          {icon, 0644},
		".DirIcon":                                                               {icon, 0644},
		"AppRun":                                                                 {[]byte(launcher), 0755},
	} {
		dest := filepath.Join(appDir, filepath.FromSlash(path))
		if err := os.MkdirAll(filepath.Dir(dest), 0755); err != nil {
			return "", err
		}

		if err := os.WriteFile(dest, file.data, file.mode); err != nil {
			return "", err
		}
	}

	if err := os.MkdirAll(dir, 0755); err != nil {
		return "", err
	}

	image, _ := filepath.Abs(filepath.Join(dir, app.FileName(map[string]string{"amd64": "amd64", "arm64": "aarch64"}[runtime.GOARCH]+".AppImage")))
	cmd := exec.Command(tool, appDir, image)
	cmd.Env = append(os.Environ(), "ARCH="+map[string]string{"amd64": "x86_64", "arm64": "aarch64"}[runtime.GOARCH])
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		return "", errors.New("appimagetool failed.")
	}

	return image, nil
}
