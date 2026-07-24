package cli

import (
	"errors"

	"github.com/radiantabyss/cli/support"
)

// VuetralinoBuilder mirrors Builders\VuetralinoBuilder.
func VuetralinoBuilder(options *Options) error {
	_ = support.CopyRecursive("static", "public")

	_ = StaticCommand(NewOptions())
	_ = SassCommand(NewOptions())

	if !options.Has("skip-sprites") {
		_ = SpriteCommand(NewOptions())
	}

	if err := vuetralinoBuild(options); err != nil {
		return err
	}

	_ = support.CopyRecursive("static", "dist")

	return nil
}

func vuetralinoBuild(options *Options) error {
	//copy static for npx vite build
	_ = support.CopyRecursive("static", "public")

	if options.Has("full") {
		support.ShellExec("npm install")
	}

	support.ShellExec("npx vite build")

	if !support.FileExists("dist") {
		return errors.New("Vue build failed.")
	}

	return nil
}
