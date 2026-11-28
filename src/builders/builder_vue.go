package builders

import (
	"errors"
	"github.com/radiantabyss/cli/src/commands"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/radiantabyss/cli/src/support"
)

// VueBuilder mirrors Builders\VueBuilder.
func VueBuilder(options *commands.Options) error {
	if !options.Has("skip-sprites") {
		_ = commands.SpriteCommand(commands.NewOptions())
	}

	_ = commands.SassCommand(commands.NewOptions())

	if err := vueBuild(options, vueNextVersion()); err != nil {
		return err
	}

	vueSsr()
	vueHtaccess()
	vueErrorPage()

	return vueVersionOutput(options)
}

func vueBuild(options *commands.Options, version int) error {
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

	//hashed files go to dist/<version>/assets, vite writes those URLs into
	//index.html, the css and the chunk imports, so nothing else needs rewriting
	viteBuildCommand := "npx vite build --assetsDir " + strconv.Itoa(version) + "/assets"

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

var reVueJs = regexp.MustCompile(`<script type="module" crossorigin src="/(?:\d+/)?assets/index-(.*)?\.js`)
var reVueCss = regexp.MustCompile(`<link rel="stylesheet" crossorigin href="/(?:\d+/)?assets/index-(.*)?\.css`)

func vueSsr() {
	if !support.FileExists("ssr-env.php") {
		return
	}

	_ = support.Rename("dist/index.html", "dist/index.php")
	indexContents := support.FileGetContents("dist/index.php")

	jsVersion := ""
	if m := reVueJs.FindStringSubmatch(indexContents); m != nil {
		jsVersion = m[1]
	}

	cssVersion := ""
	if m := reVueCss.FindStringSubmatch(indexContents); m != nil {
		cssVersion = m[1]
	}

	ssrEnvContents := support.FileGetContents("ssr-env.php")
	ssrEnvContents = regexp.MustCompile(`'APP_CSS' => '.*?'`).ReplaceAllLiteralString(ssrEnvContents, "'APP_CSS' => '"+cssVersion+"'")
	ssrEnvContents = regexp.MustCompile(`'APP_JS' => '.*?'`).ReplaceAllLiteralString(ssrEnvContents, "'APP_JS' => '"+jsVersion+"'")
	ssrEnvContents = regexp.MustCompile(`'BACK_URL' => '.*?'`).ReplaceAllLiteralString(ssrEnvContents, "'BACK_URL' => '"+os.Getenv("VITE_BACK_URL")+"'")
	ssrEnvContents = regexp.MustCompile(`'UPLOADS_URL' => '.*?'`).ReplaceAllLiteralString(ssrEnvContents, "'UPLOADS_URL' => '"+os.Getenv("VITE_UPLOADS_URL")+"'")

	_ = support.FilePutContents("ssr-env.php", ssrEnvContents)
}

func vueHtaccess() {
	if !support.FileExists("ssr-env.php") {
		return
	}

	_ = support.FilePutContents("dist/.htaccess", `<IfModule mod_rewrite.c>
            RewriteEngine On
            RewriteBase /
            RewriteRule ^index\.php$ - [L]
            RewriteCond %{REQUEST_FILENAME} !-f
            RewriteCond %{REQUEST_FILENAME} !-d
            RewriteRule . /index.php [L]
        </IfModule>
        `)
}

func vueErrorPage() {
	if !support.FileExists("ssr-env.php") {
		return
	}

	//make error page
	_ = support.CopyRecursive("dist/index.php", "dist/404.php")
	contents := support.FileGetContents("dist/404.php")

	replaced := `<div id=app>` +
		`<div class="content text-center pt-30">` +
		`    <div class="title title--small mb-20 mt-40">(404) Not found.</div>` +
		`    <div class="subtitle">We're sorry, the page you're looking for doesn't exist.</div>` +
		`</div></div>`

	contents = strings.ReplaceAll(contents, "<div id=app></div>", replaced)
	_ = support.FilePutContents("dist/404.php", contents)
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
	var entryDocs []string
	for _, entry := range entries {
		if entry.Name() == "index.html" || entry.Name() == "index.php" {
			entryDocs = append(entryDocs, entry.Name())
			continue
		}

		_ = support.CopyRecursive(filepath.Join(dist, entry.Name()), filepath.Join(release, entry.Name()))
	}

	support.CreateSymlinks("release", symlinks)

	for _, name := range entryDocs {
		_ = support.CopyRecursive(filepath.Join(dist, name), filepath.Join(release, name))
	}

	//keep only the current and the previous version
	all := vueVersions("release")
	for i := 0; i < len(all)-2; i++ {
		_ = os.RemoveAll(filepath.Join(release, strconv.Itoa(all[i])))
	}

	support.DeleteRecursive("dist")

	return nil
}
