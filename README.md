# RA CLI

The `ra` command-line tool, written in Go. It compiles to a single standalone
binary.

## Build

From this folder:

```bash
go run ./build
```

This builds this machine's binary into `dist/ra.exe` (Windows) or `dist/ra`, and
every release platform into `dist/release/`: `ra-<os>-<arch>[.exe]` for
windows, linux and darwin on amd64 and arm64, plus `checksums.txt` (sha256).

For a quick build of only this machine's binary:

```bash
go run ./build --native
```

Put `dist/` on your `PATH` (or point your existing `ra` shim at the binary).

## Releasing

1. Bump `Version` in `src/commands/command_version.go` and commit it.
2. Tag the commit `v<Version>` (e.g. `v1.2.2`) and push the tag:

   ```bash
   git tag v1.2.2
   git push origin v1.2.2
   ```

The `Release` workflow (`.github/workflows/release.yml`) then checks that the
tag matches `Version`, runs `go run ./build` and creates the GitHub release with
every file from `dist/release/`, `checksums.txt` included.

`ra update` reads the latest release, downloads the asset for its own OS and
architecture, checks it against `checksums.txt` and swaps it in for the running
binary. The old binary is kept as `ra.exe.old` / `ra.old` until the next run
(Windows can't delete a running exe), then removed.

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
| `update` | Updates `ra` to the latest GitHub release |
| `version` | Prints the CLI version |

## Publishing a Tauri app

With `PUBLISHER=tauri`, `ra publish` (run from the Tauri project's root) uploads
the current version's release builds over `scp`: every
`target/release/bundle/*/{productName}_{version}_*` file, i.e. whatever this
machine built (NSIS installer + portable zip on Windows, AppImage + deb on Linux),
with their updater `.sig` files. The name and version come from
`src-tauri/tauri.release.conf.json`, or `src-tauri/tauri.conf.json` without one.

`scp` comes with Windows 10/11 (the OpenSSH Client feature), Linux and macOS.
All of these are required in `.ra`:

```
PUBLISHER=tauri
PUBLISHER_SSH_USER=root
PUBLISHER_SSH_HOST=example.com
PUBLISHER_SSH_PORT=22
PUBLISHER_SSH_KEY=~/.ssh/id_ed25519
PUBLISHER_REMOTE_DIR=/var/www/back/public/desktop
```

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
- `src/publishers/`: publish targets (electron, tauri)
- `src/crud/`: CRUD scaffolding generator and embedded templates
- `src/console/`: colored output
- `src/support/`: filesystem, string and shell helpers
- `src/config/`: bundle config
