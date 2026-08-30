package builders

import (
	"errors"
	"github.com/radiantabyss/cli/src/commands"
	"os"
	"regexp"
	"strings"

	"github.com/radiantabyss/cli/src/support"
)

// VueBuilder mirrors Builders\VueBuilder.
func VueBuilder(options *commands.Options) error {
	_ = commands.StaticCommand(commands.NewOptions())

	if !options.Has("skip-sprites") {
		_ = commands.SpriteCommand(commands.NewOptions())
	}

	_ = commands.SassCommand(commands.NewOptions())

	if err := vueBuild(options); err != nil {
		return err
	}

	vueSsr()
	vueHtaccess()
	vueCopyStatic()
	vueErrorPage()
	vueIndexPhp()
	vuePublish(options)

	return nil
}

func vueBuild(options *commands.Options) error {
	if options.Has("skip-build") {
		return nil
	}

	//strip symlinks out of static before building so `vite build` never
	//dereferences a symlinked asset dir (e.g. uploads) into a real folder full
	//of copied files. they're restored in static (source) via defer and
	//recreated in dist (build output) once the build succeeds.
	symlinks := support.CollectSymlinks("static")
	support.RemoveSymlinks("static", symlinks)
	defer support.CreateSymlinks("static", symlinks)

	//copy static for npx vite build
	support.EmptyDirRecursive("public")
	_ = support.CopyRecursive("static", "public")

	if options.Has("full") {
		support.ShellExec("npm install")
	}

	viteBuildCommand := "npx vite build"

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

var reVueJs = regexp.MustCompile(`<script type="module" crossorigin src="/assets/index-(.*)?\.js`)
var reVueCss = regexp.MustCompile(`<link rel="stylesheet" crossorigin href="/assets/index-(.*)?\.css`)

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

func vueCopyStatic() {
	//copies static into the built dist: real files overwrite vite's copies, and
	//the symlinks restored in static are recreated in dist as symlinks (matching
	//the ones vueBuild already made). dist then becomes release via vuePublish,
	//so release/<link> stays a symlink.
	_ = support.CopyRecursive("static", "dist")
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

func vueIndexPhp() {
	//rename the built entry to index.php so the server treats it as a dynamic
	//(uncached) document. index.html sits at a fixed URL (/) that never changes
	//between builds, so browsers/proxies cache it and keep serving stale hashed
	//asset references after a new build; a .php entry isn't cached by default.
	//When ssr-env.php exists vueSsr already renamed it, so this is a no-op then.
	if !support.FileExists("dist/index.html") {
		return
	}

	_ = support.Rename("dist/index.html", "dist/index.php")
}

func vuePublish(options *commands.Options) {
	if options.Has("skip-build") || options.Has("skip-publish") {
		return
	}

	_ = support.Rename("release", "release2")
	_ = support.Rename("dist", "release")
	support.DeleteRecursive("release2")
	support.DeleteRecursive("public")
}
