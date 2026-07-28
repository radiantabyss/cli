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
	_ = commands.SassCommand(commands.NewOptions())

	if !options.Has("skip-sprites") {
		_ = commands.SpriteCommand(commands.NewOptions())
	}

	if err := vueBuild(options); err != nil {
		return err
	}

	vueSsr()
	vueHtaccess()
	vueCopyStatic()
	vueErrorPage()
	vuePublish(options)

	return nil
}

func vueBuild(options *commands.Options) error {
	if options.Has("skip-build") {
		return nil
	}

	//copy static for npx vite build, skipping symlinks so vite doesn't
	//dereference symlinked asset dirs (e.g. uploads) into real folders.
	//the symlinks get recreated straight into dist by vueCopyStatic below.
	support.EmptyDirRecursive("public")
	_ = support.CopyRecursiveSkipSymlinks("static", "public")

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
	//copies static into the built dist: real files overwrite vite's copies,
	//and symlinks (excluded from public above) are created here as symlinks.
	//dist then becomes release via vuePublish, so release/<link> is a symlink.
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

func vuePublish(options *commands.Options) {
	if options.Has("skip-build") || options.Has("skip-publish") {
		return
	}

	_ = support.Rename("release", "release2")
	_ = support.Rename("dist", "release")
	support.DeleteRecursive("release2")
	support.DeleteRecursive("public")
}
