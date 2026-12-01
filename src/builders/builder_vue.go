package builders

import (
	"errors"
	"github.com/radiantabyss/cli/src/commands"
	"os"
	"path/filepath"
	"sort"
	"strconv"

	"github.com/radiantabyss/cli/src/support"
)

// VueBuilder builds the front. A plain `ra build` makes the web release: a versioned
// release/ folder that's switched over without downtime. Inside an app's build
// (Tauri sets TAURI_ENV_PLATFORM for its beforeBuildCommand / beforeDevCommand, other
// app build scripts set RA_PLAIN_BUILD) it only builds dist/, which the app bundles.
func VueBuilder(options *commands.Options) error {
	if !options.Has("skip-sprites") {
		_ = commands.SpriteCommand(commands.NewOptions())
	}

	_ = commands.SassCommand(commands.NewOptions())

	if os.Getenv("TAURI_ENV_PLATFORM") != "" || os.Getenv("RA_PLAIN_BUILD") != "" {
		return vueBuild(options, "")
	}

	//hashed files go to dist/<version>/assets, vite writes those URLs into
	//index.html, the css and the chunk imports, so nothing else needs rewriting
	if err := vueBuild(options, strconv.Itoa(vueNextVersion())+"/assets"); err != nil {
		return err
	}

	return vueVersionOutput(options)
}

// vueBuild runs vite build into dist/, with the hashed files under assetsDir when
// it's given (vite's default, assets/, otherwise).
func vueBuild(options *commands.Options, assetsDir string) error {
	if options.Has("skip-build") {
		return nil
	}

	//strip symlinks out of public before building so `vite build` never
	//dereferences a symlinked asset dir (e.g. uploads) into a real folder full
	//of copied files. they're restored in public (source) via defer and
	//recreated in dist (build output) once the build succeeds.
	symlinks := support.CollectSymlinks("public")
	support.RemoveSymlinks("public", symlinks)
	defer support.CreateSymlinks("public", symlinks)

	if options.Has("full") {
		support.ShellExec("npm install")
	}

	viteBuildCommand := "npx vite build"

	if assetsDir != "" {
		viteBuildCommand += " --assetsDir " + assetsDir
	}

	if env := options.Get("env"); env != "" {
		viteBuildCommand += " --mode=" + env
	}

	support.ShellExec(viteBuildCommand)

	if !support.FileExists("dist") {
		return errors.New("Vue build failed.")
	}

	//recreate the symlinks in the build output as symlinks
	support.CreateSymlinks("dist", symlinks)

	return nil
}

// vueVersions returns the integer-named folders directly under dir, ascending.
func vueVersions(dir string) []int {
	entries, err := os.ReadDir(filepath.Join(support.Cwd(), dir))
	if err != nil {
		return nil
	}

	var versions []int
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}

		if n, err := strconv.Atoi(entry.Name()); err == nil && n > 0 {
			versions = append(versions, n)
		}
	}

	sort.Ints(versions)

	return versions
}

// vueNextVersion is the number the upcoming build is stored under: one more
// than the highest version already in release/.
func vueNextVersion() int {
	versions := vueVersions("release")
	if len(versions) == 0 {
		return 1
	}

	return versions[len(versions)-1] + 1
}

// vueVersionOutput moves the build into the output folder (release/) without ever
// leaving it half-replaced:
// the hashed build files live in release/<version>/ (vite's assetsDir), so the
// new version is added next to the live one, then the entry document (index.html)
// is overwritten last to flip traffic over, and only then are old versions
// pruned. The current and the previous version are kept, so pages still open
// on the old index.html keep finding their lazy-loaded chunks.
func vueVersionOutput(options *commands.Options) error {
	if options.Has("skip-build") {
		return nil
	}

	dist := filepath.Join(support.Cwd(), "dist")
	release := filepath.Join(support.Cwd(), "release")

	versions := vueVersions("dist")
	if len(versions) != 1 {
		return errors.New("Expected exactly one version folder in dist.")
	}

	version := strconv.Itoa(versions[0])

	if err := os.MkdirAll(release, 0777); err != nil {
		return err
	}

	//a leftover folder with the same number (failed build) is replaced
	_ = os.RemoveAll(filepath.Join(release, version))
	if err := os.Rename(filepath.Join(dist, version), filepath.Join(release, version)); err != nil {
		return err
	}

	//symlinks (e.g. uploads) are recreated as symlinks, never copied through
	symlinks := support.CollectSymlinks("dist")
	support.RemoveSymlinks("dist", symlinks)

	entries, err := os.ReadDir(dist)
	if err != nil {
		return err
	}

	//everything that isn't the entry document first, the entry document last
	for _, entry := range entries {
		if entry.Name() == "index.html" {
			continue
		}

		_ = support.CopyRecursive(filepath.Join(dist, entry.Name()), filepath.Join(release, entry.Name()))
	}

	support.CreateSymlinks("release", symlinks)

	_ = support.CopyRecursive(filepath.Join(dist, "index.html"), filepath.Join(release, "index.html"))

	//keep only the current and the previous version
	all := vueVersions("release")
	for i := 0; i < len(all)-2; i++ {
		_ = os.RemoveAll(filepath.Join(release, strconv.Itoa(all[i])))
	}

	support.DeleteRecursive("dist")

	return nil
}
