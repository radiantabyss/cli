package builders

import (
	"errors"
	"github.com/radiantabyss/cli/src/commands"

	"github.com/radiantabyss/cli/src/support"
)

// VuetralinoBuilder mirrors Builders\VuetralinoBuilder.
func VuetralinoBuilder(options *commands.Options) error {
	if !options.Has("skip-sprites") {
		_ = commands.SpriteCommand(commands.NewOptions())
	}

	_ = commands.SassCommand(commands.NewOptions())

	if err := vuetralinoBuild(options); err != nil {
		return err
	}

	return nil
}

func vuetralinoBuild(options *commands.Options) error {
	//strip symlinks out of public before building so `vite build` never
	//dereferences a symlinked asset dir into a real folder. they're restored in
	//public (source) via defer and recreated in dist (build output) on success.
	symlinks := support.CollectSymlinks("public")
	support.RemoveSymlinks("public", symlinks)
	defer support.CreateSymlinks("public", symlinks)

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
