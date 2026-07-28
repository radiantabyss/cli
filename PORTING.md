# Porting notes — PHP → Go

This CLI was ported from PHP to Go. The canonical PHP version now lives in the
sibling repo **`../cli-php`** (branch/commit noted below); you edit PHP there,
and those changes get ported here.

## Sync base

- **Ported from:** `../cli-php` at commit **`8b731b2`** ("src")
- **Ported on:** 2026-07-23

When new PHP changes land in `cli-php`, sync them into this repo:

```bash
git -C ../cli-php diff 8b731b2..HEAD
```

Read each hunk, map it through the table below to the Go equivalent, port the
behavior (not a line-by-line transliteration), rebuild, run the parity checks,
then bump the "Ported from" commit above to the new `cli-php` HEAD.

If a PHP change is a large structural refactor, the diff becomes noise — it's
faster to re-read the affected PHP file(s) whole and reconcile against the Go
version than to follow the diff.

## File mapping

The Go tree mirrors the PHP folder layout: `src/` with `builders/`, `commands/`,
`crud/`, `publishers/` subfolders, plus `console/`, `support/`, `config/` (leaf
packages) and `cli/` for the Artisan-equivalent dispatch.

| PHP (`cli-php/`)            | Go (`cli/`)                                   |
| -------------------------- | --------------------------------------------- |
| `artisan`, `a`             | `main.go`                                       |
| `src/Artisan.php`          | `src/cli/artisan.go`                            |
| `src/Console.php`          | `src/console/console.go`                        |
| `src/Config.php`           | `src/config/config.go`                          |
| `src/helpers.php`          | `src/support/support.go` (+ `orderedmap.go`)    |
| `src/Commands/*.php`       | `src/commands/command_*.go` (+ `options.go`, `helpers.go`) |
| `src/Builders/*.php`       | `src/builders/builder_*.go`                     |
| `src/Publishers/*.php`     | `src/publishers/publisher_*.go`                 |
| `src/Crud/{Laravel,Vue,Electron,Neutralino}.php` | `src/crud/crud.go` + `src/crud/templates/**` |

### Crud templates

The Crud generators are the one place that is **not** hand-translated logic:
the PHP heredoc bodies were extracted verbatim into
`crud/templates/<platform>/...` and are embedded via `go:embed`.
Per-domain values are substituted with these tokens:

- `__NAMESPACE__`, `__MODEL_NAME__`, `__MODEL_NAME_SNAKE__`
- `__ITEM_NAME__`, `__ITEM_NAME_PLURAL__`, `__URL__`

If a Crud stub changes in PHP, re-extract that template file rather than
editing Go strings. The parity script below regenerates a domain with both the
PHP and Go binaries and diffs the output — the source of truth for "did I get
it right".

## Deliberate divergences from the PHP

These are intentional; a future sync should not "fix" them back:

- **`build-cli`** compiles a standalone Go binary into `dist/` (`go build`)
  instead of packing a PHP `.phar`. `build.bat` calls it.
- **Builder/publisher dispatch uses a registry.** In Go a folder is a package,
  and `commands` <-> `builders` would be a mutual import (BuildCommand calls a
  builder; VueBuilder calls Static/Sass/Sprite commands) = a compile error. So
  `commands.BuilderRegistry` / `PublisherRegistry` are populated by the `cli`
  package at startup (`src/cli/artisan.go` `init()`). This mirrors PHP's own
  dynamic `\RA\CLI\Builders\...` string-based class resolution — the PHP had no
  compile-time dependency there either.
- **No `vendor/` or `composer.json`** — the Go module has no third-party deps
  (stdlib only).
- **`Console` `__callStatic` color magic** became explicit helper functions
  (`console.Green`, etc.) plus a generic `console.Colorize(name, str)`.
- **`Config::get`** returns `any` (nested `map[string]any` / `[]string`);
  callers type-assert. Nothing consumes it yet (the `bundle` command referenced
  in help isn't implemented in either version).
- **Ordered lang JSON**: PHP associative arrays preserve insertion order; Go
  maps don't, so `support/orderedmap.go` reproduces PHP's ordered
  output and `JSON_PRETTY_PRINT|JSON_UNESCAPED_UNICODE` formatting (4-space
  indent, escaped `/`, `[]` for empty).
- **`crud` neutralino** mirrors the PHP argument-order quirk in
  `CrudCommand::neutralino` (item_name passed as model_name, url as item_name).
- **Symlink handling through the build** (deliberate; the PHP dereferenced
  symlinked asset dirs into real folders and could not preserve them):
  - The vue/vuetralino builders stage `static/` into `public/` with
    `CopyRecursiveSkipSymlinks` (empty public first), so `vite build` never
    sees the symlinks and can't copy their targets into `dist/`. The symlinks
    are then recreated straight into `dist/` by the `static -> dist` copy, and
    `dist` becomes `release` via the rename — so `release/<link>` is a symlink.
  - `CopyRecursive`'s symlink branch also uses `os.RemoveAll` (not `os.Remove`)
    so a symlink can still replace a pre-existing real directory at the
    destination, as a defensive fallback. `RemoveAll` on a symlink removes only
    the link, never the target.
  - The PHP original used `@unlink($dest)`, which silently fails on a non-empty
    directory. Don't revert either behavior to match the PHP.
  - Covered by `src/support/support_test.go` (runs on Linux; skips where
    symlinks need privilege, e.g. Windows without Developer Mode).

## Parity check

To compare against the PHP reference, run it from `../cli-php` (needs
`composer install` there once) and diff its output against the Go binary built
here. Regenerate the same CRUD domain / run the same command in two scratch
dirs and compare file hashes. At port time, all crud platforms, `sass`, `lang`,
`help`, and `version` produced byte-identical output.
