# RA CLI

The `ra` command-line tool, written in Go. It compiles to a single standalone
binary.

## Build

From this folder:

```bash
go run ./build
```

This builds for the OS you're on (`dist/ra.exe` on Windows, `dist/ra` elsewhere).
To cross-compile, pass the target OS (`windows`, `linux` or `darwin`):

```bash
go run ./build linux
```

Put `dist/` on your `PATH` (or point your existing `ra` shim at the binary).

## Commands

Run `ra help` for the full list with flags. Commands other than `boilerplate`
and `publish-sources` require a `.ra` env file in the current directory.

| Command | What it does |
|---|---|
| `build` | Builds the project with the builder named by `BUILDER` in `.ra` (vue, vuetralino, electron, neutralino) |
| `publish` | Publishes the build (release or upload). Runs automatically after `build` |
| `sass` | Generates `app/Sass/app.scss` |
| `sprite` | Generates `public/sprites.svg` (and `public/images/sprite.png`) from `sprites/` |
| `lang` | Collects translatable text from `app/` into `public/lang/{lang}.json` (`--translate` uses DeepL) |
| `crud` | Scaffolds CRUD files |
| `boilerplate` | Copies an RA boilerplate into the current folder |
| `publish-sources` | Publishes each boilerplate in `../sources` to its own versioned git branch |
| `version` | Prints the CLI version |

## Front-end assets

In vue/vuetralino projects, `public/` is the source of truth for static assets
(fonts, images, lang files, sprites) and is committed. Vite serves it in dev and
copies it into `dist/` on build.

Before `vite build`, the builders remove the symlinks under `public/` (such as
`public/uploads` pointing at the backend's uploads), so Vite doesn't copy their
targets into the build. They're restored in `public/` afterwards and recreated
in `dist/` as symlinks.

## Layout

- `main.go`: entrypoint
- `build/`: the build script (`go run ./build`)
- `src/cli/`: argument parsing and command dispatch
- `src/commands/`: the commands (plus the `Options` type)
- `src/builders/`: build targets (vue, vuetralino, electron, neutralino)
- `src/publishers/`: publish targets (electron)
- `src/crud/`: CRUD scaffolding generator and embedded templates
- `src/console/`: colored output
- `src/support/`: filesystem, string and shell helpers
- `src/config/`: bundle config
