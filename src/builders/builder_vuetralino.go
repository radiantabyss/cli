package builders

import (
	"errors"
	"github.com/radiantabyss/cli/src/commands"

	"github.com/radiantabyss/cli/src/support"
)

// VuetralinoBuilder mirrors Builders\VuetralinoBuilder.
func VuetralinoBuilder(options *commands.Options) error {
	_ = support.CopyRecursive("static", "public")

	_ = commands.StaticCommand(commands.NewOptions())

	if !options.Has("skip-sprites") {
		_ = commands.SpriteCommand(commands.NewOptions())
	}

	_ = commands.SassCommand(commands.NewOptions())

	if err := vuetralinoBuild(options); err != nil {
		return err
	}

	_ = support.CopyRecursive("static", "dist")

	return nil
}

func vuetralinoBuild(options *commands.Options) error {
	//strip symlinks out of static before building so `vite build` never
	//dereferences a symlinked asset dir into a real folder. they're restored in
	//static (source) via defer and recreated in dist (build output) on success.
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
