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

| PHP (`cli-php/`)            | Go (`cli/`)                              |
| -------------------------- | ---------------------------------------- |
| `artisan`, `a`             | `main.go`                                 |
| `src/Artisan.php`          | `cli/artisan.go`                          |
| `src/Console.php`          | `console/console.go`                      |
| `src/Config.php`           | `config/config.go`                        |
| `src/helpers.php`          | `support/support.go` (+ `orderedmap.go`)  |
| `src/Commands/*.php`       | `cli/command_*.go`                        |
| `src/Builders/*.php`       | `cli/builder_*.go`                        |
| `src/Publishers/*.php`     | `cli/publisher_*.go`                      |
| `src/Crud/{Laravel,Vue,Electron,Neutralino}.php` | `crud/crud.go` + `crud/templates/**` |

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

## Parity check

To compare against the PHP reference, run it from `../cli-php` (needs
`composer install` there once) and diff its output against the Go binary built
here. Regenerate the same CRUD domain / run the same command in two scratch
dirs and compare file hashes. At port time, all crud platforms, `sass`, `lang`,
`help`, and `version` produced byte-identical output.
