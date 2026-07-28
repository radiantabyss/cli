# RA CLI (Go)

The `ra` command-line tool, ported from PHP to Go. See [PORTING.md](PORTING.md)
for how this relates to the PHP source in `../cli-php` and how to keep them in
sync.

## Build

```bash
go build -ldflags "-s -w" -o dist/ra.exe .
```

or run `build.bat`. Put `dist/` on your `PATH` (or point your existing `ra`
shim at `dist/ra.exe`) and the binary works standalone — no PHP runtime, no
`vendor/`.

## Commands

Run `ra help` for the full list. Commands other than `build-cli`,
`boilerplate`, `bundle` and `publish-sources` require a `.ra` env file in the
current directory.

## Layout

- `main.go` — entrypoint
- `src/cli/` — arg parsing + command dispatch (Artisan equivalent)
- `src/commands/` — the commands (+ `Options` type)
- `src/builders/` — build targets (vue, electron, neutralino, vuetralino)
- `src/publishers/` — publish targets (electron)
- `src/crud/` — CRUD scaffolding generator + embedded templates
- `src/console/` — colored output
- `src/support/` — filesystem/string/shell helpers
- `src/config/` — static bundle config


build for linux on windows:
set GOOS=linux
set GOARCH=amd64
go build -ldflags "-s -w" -o dist/ra .