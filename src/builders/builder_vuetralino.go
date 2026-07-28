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
	_ = commands.SassCommand(commands.NewOptions())

	if !options.Has("skip-sprites") {
		_ = commands.SpriteCommand(commands.NewOptions())
	}

	if err := vuetralinoBuild(options); err != nil {
		return err
	}

	_ = support.CopyRecursive("static", "dist")

	return nil
}

func vuetralinoBuild(options *commands.Options) error {
	//copy static for npx vite build, skipping symlinks so vite doesn't
	//dereference symlinked asset dirs into real folders. empty public first so
	//no symlinks staged by StaticCommand/SpriteCommand survive into the build;
	//symlinks are recreated into dist by the static->dist copy afterwards.
	support.EmptyDirRecursive("public")
	_ = support.CopyRecursiveSkipSymlinks("static", "public")

	if options.Has("full") {
		support.ShellExec("npm install")
	}

	support.ShellExec("npx vite build")

	if !support.FileExists("dist") {
		return errors.New("Vue build failed.")
	}

	return nil
}
