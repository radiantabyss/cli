# RA CLI

The `ra` command-line tool, written in Go. It compiles to a single standalone
binary.

## Build

From this folder:

```bash
go run ./build
```

This builds this machine's binary into `dist/ra.exe` (Windows) or `dist/ra`.
Put `dist/` on your `PATH` (or point your existing `ra` shim at the binary).

To build a release platform instead, name it: `windows`, `linux` or `macos`.

```bash
go run ./build linux
```

That builds the platform's amd64 and arm64 binaries into `dist/release/`, named
`ra-<os>-<arch>[.exe]` (`darwin` for macos) as `ra update` downloads them.

## Releasing

```bash
go run ./release
```

This bumps the patch version (past the highest `v*` tag on origin), sets it as
`Version` in `src/commands/command_version.go`, commits it as `v<version>`, tags
that commit and pushes the branch and the tag together. `go run ./release 1.4.0`
releases that version instead. It stops when there are uncommitted changes, or
when the tag already exists.

The pushed tag starts the `Release` workflow (`.github/workflows/release.yml`):
it checks that the tag matches `Version`, builds windows, linux and macos,
writes `checksums.txt` (sha256) and creates the GitHub release with every file
from `dist/release/`.

`ra update` reads the latest release, downloads the asset for its own OS and
architecture, checks it against `checksums.txt` and swaps it in for the running
binary. The old binary is kept as `ra.exe.old` / `ra.old` until the next run
(Windows can't delete a running exe), then removed.

## Commands

Run `ra help` for the full list with flags. Run commands from the project's root
folder: the project type is told from its files (see below).

| Command | What it does |
|---|---|
| `build` | Builds a vue project (see "Building a vue front"), or a Tauri, desktop or capacitor dev build |
| `serve` | Runs a capacitor app on a phone or emulator, again on every change (see "Capacitor projects") |
| `release` | Sets the version, tags it and pushes it, then builds the Tauri, desktop or capacitor release files into `release/` (see "Releasing a project") |
| `publish` | Sends `release/`'s files of the current version to the server and the stores (Tauri, desktop and capacitor projects) |
| `sass` | Generates `app/Sass/app.scss` |
| `sprite` | Generates `public/sprites.svg` (and `public/images/sprite.png`) from `sprites/` |
| `lang` | Collects translatable text from `app/` into `public/lang/{lang}.json` (`--translate` uses DeepL) |
| `crud` | Scaffolds CRUD files (laravel and vue projects) |
| `boilerplate` | Copies an RA boilerplate into the current folder |
| `publish-sources` | Publishes each boilerplate in `../sources` to its own git branch, tagged `{branch}/vX.Y.Z` with one shared version per run |
| `settings` | Opens the user-level `.ra` in the text editor, creating it first |
| `update` | Updates `ra` to the latest GitHub release |
| `version` | Prints the CLI version |

## Project type

The project type comes from the files in the current folder, first match wins:

| File | Type |
|---|---|
| `env.php` | laravel |
| `capacitor.config.json` | capacitor |
| `vite.config.js` / `.mjs` / `.ts` | vue |
| `src-tauri/tauri.conf.json` | tauri |
| `Cargo.toml` | desktop (a Rust app) |

`ra publish` doesn't go by the type: it publishes a Tauri app wherever there's a
`src-tauri/tauri.conf.json`, so a vue front with the Tauri app inside it works too.

## The .ra files

`.ra` files hold keys and machine-specific settings, as `KEY=value` lines. They
are optional and never committed: gitignore `.ra` and commit a `.ra.example`
with the keys and no values. An empty value counts as unset, so it doesn't hide
the same variable set in the environment (a CI server's signing key, say).

- The user-level `.ra` holds what serves every project, like `DEEPL_KEY` for
  `ra lang --translate`. `ra settings` opens it in the text editor (on Windows,
  whichever opens `.txt` files), creating it first. It lives in the user config folder:
  `%AppData%\ra\.ra` on Windows, `~/Library/Application Support/ra/.ra` on macOS,
  `~/.config/ra/.ra` on Linux.
- The project's `.ra` (in its root) holds that project's settings, such as what
  a Tauri app's release builds and signs, and where it's published. Its keys
  override the user-level ones.

## Building a vue front

A plain `ra build` makes the web release: the build goes to a versioned
`release/<n>/` folder, then `release/index.html` is overwritten last to switch
over. The current and the previous version are kept, so open pages still find
their lazy-loaded chunks.

Inside an app's build, `ra build` only builds `dist/`, which the app bundles as
it is. ra sets `RA_PLAIN_BUILD=1` when it builds the front of a capacitor app,
and other app build scripts can too. A Tauri shell doesn't go through `ra build`: its `build:front`
and `release:front` run the front's own `build-desktop` script, which builds with
the front's `vite-desktop.config.js`. So one front can be a web app and the front
of a desktop or mobile app.

## Releasing a project

`ra release` (vue, tauri, capacitor and desktop projects) sets the new version,
commits it as `v{version}`, tags that commit `v{version}` and pushes the branch
and the tag together. `ra release 1.3.0` sets that version; plain `ra release`
bumps the patch of the latest version, the highest of the project's own and
origin's `v*` tags.

- vue, tauri and capacitor keep the version in `package.json` (and
  `package-lock.json`). A Tauri app's `src-tauri/tauri.conf.json` takes it from
  there with `"version": "../package.json"`.
- capacitor also gets it written into its native projects, in the same commit:
  `android/app/build.gradle`'s `versionName` and `versionCode`, and the iOS
  project's `MARKETING_VERSION` and `CURRENT_PROJECT_VERSION` (in the
  `.pbxproj`, or an `ios/*.xcconfig` that sets them). The build number the
  stores want is made from the version: 1.2.3 is 10203, so minor and patch stay
  under 100.
- desktop (Rust) apps keep it in `Cargo.toml`'s `[package]` `version` (and the
  app's own `Cargo.lock` entry). The code reads it with `env!("CARGO_PKG_VERSION")`.

An app has one version line for every platform. A fix for one platform is
released as the next version and only that platform is built and published;
the others skip that version.

It stops when there are uncommitted changes, or when the tag already exists.
When HEAD already carries the tag of the version in the file, a Tauri, desktop
or capacitor project doesn't tag again and only builds the release files: the same version on
another platform, or again after a failed build. Other projects stop there, as
there's nothing new to release.

A vue project's `ra release` only versions and tags: `ra build` (on the server)
still makes the web release.

### Tauri release files

After tagging, `ra release` in a Tauri project builds this platform's release
files with `src-tauri/tauri.release.conf.json` and copies them into `release/`,
which `ra publish` uploads.
The project's `.ra` says which, and how they're signed (the boilerplate's
`.ra.example` has every key):

| Platform | `RELEASE_INSTALLER` | `RELEASE_PORTABLE` | Signing |
|---|---|---|---|
| Windows | NSIS installer | the exe, zipped (`{name}_{version}_x64-portable.zip`) | `WINDOWS_SIGN_COMMAND`, `%1` standing for the file |
| macOS | dmg | the `.app`, zipped (`{name}_{version}_universal-portable.zip`) | `APPLE_SIGNING_IDENTITY`, notarized with `APPLE_API_KEY`/`_ISSUER`/`_KEY_PATH` or `APPLE_ID`/`APPLE_PASSWORD`/`APPLE_TEAM_ID` |
| Linux | deb | a thin AppImage | none |

- With `createUpdaterArtifacts`, the bundles get updater `.sig` files signed with
  `TAURI_SIGNING_PRIVATE_KEY` (its path or contents). On macOS the updater
  archive is renamed `{name}_{version}_universal.app.tar.gz`, like every other bundle.
- macOS builds one universal app (Apple silicon and Intel), which needs both
  rust targets: `rustup target add aarch64-apple-darwin x86_64-apple-darwin`.
- The thin AppImage keeps only the app itself and uses the system's WebKitGTK
  and GTK, as the deb does (about 3 MB instead of 80). It needs `appimagetool`
  (or its path in `APPIMAGETOOL`) and the launcher `src-tauri/appimage/AppRun`,
  and it's re-signed after.
- An empty `WINDOWS_SIGN_COMMAND` or `APPLE_SIGNING_IDENTITY` builds unsigned, with a warning.

`ra build` in a Tauri project is the dev build: `tauri.conf.json` with cargo's
`dev-release` profile, unsigned and without updater files.

### Desktop release files

A desktop project is a plain Rust app (egui and the like) with no framework to
package it, so ra does it all: after tagging, `ra release` builds the app with
cargo's `release` profile and packages this platform's release files into
`release/`. The project's `.ra` says which, and how they're signed:

| Platform | `RELEASE_INSTALLER` | `RELEASE_PORTABLE` | `RELEASE_STORE` | Signing |
|---|---|---|---|---|
| Windows | one-click installer (`{name}_{version}_x64-setup.exe`) | the exe, zipped | | `WINDOWS_SIGN_COMMAND`: the exe, the uninstaller, the installer |
| macOS | dmg (universal) | the `.app`, zipped | Mac App Store pkg | `APPLE_SIGNING_IDENTITY`, notarized with `APPLE_API_*` or the keychain profile `NOTARY_PROFILE`; `MAS_*` for the pkg |
| Linux | deb | a thin AppImage | | none |

- The app's name and id are `.env`'s `APP_NAME` and `APP_ID` (build.rs compiles
  them in), the rest `Cargo.toml`'s: `version`, `description`, `homepage`,
  `authors` (the publisher) and `[package.metadata.installer]`: `copyright`,
  `category`, `long_description`, `deb_depends`, `macos_minimum` (11.0) and
  `app_store_minimum`.
- `ra release` builds with `.env.release` over `.env` when the app has one (its
  production urls, say), so `.env` stays the dev setup. An environment variable
  already set still wins over both.
- Its `assets/`: `icon.ico` (Windows), `icon.png` (Linux), `icon.icns` and
  `macos/Info.plist` (`__NAME__`, `__ID__`, `__VERSION__`, `__MIN_OS__`),
  `macos/AppStore.entitlements` (`__TEAM__`, `__ID__`), `linux/AppRun` (the
  AppImage's launcher, `__NAME__`), and optionally
  `windows/installer-splash.bmp` and `windows/installer-hooks.nsh`.
- The Windows installer is ra's own NSIS script (`src/desktop/installer.nsi`),
  one-click like electron-builder's: a progress bar, then the app starts. It
  installs per user into `%LOCALAPPDATA%\Programs\{name}`, and takes the updater's
  `/P /UPDATE /R /ARGS`. `makensis` is `.ra`'s `MAKENSIS`, else on `PATH`, else
  (on Windows) fetched once into the user's cache folder, checksummed.
- When the app checks for updates (`.env`'s `UPDATE_URL` and `UPDATE_PUBKEY`),
  the setup.exe, deb and AppImage get updater `.sig` files signed with
  `TAURI_SIGNING_PRIVATE_KEY`, Tauri's key format. A key with a password asks
  for it in the terminal unless `TAURI_SIGNING_PRIVATE_KEY_PASSWORD` is set.
- The .deb is written by ra itself, so it builds anywhere. The AppImage needs
  `appimagetool` (or `APPIMAGETOOL`). macOS needs Xcode's command line tools and
  both rust targets (ra adds them with rustup).

`ra build` in a desktop project is the dev build: cargo's `dev-release` profile,
unsigned, with updates off (`UPDATE_URL` emptied), packaged into the target
folder's `dev-release/bundle/`: the setup.exe on Windows, the deb on Linux, and
on macOS the `.app` for this Mac, signed ad hoc.

### Capacitor release files

After tagging, `ra release` in a capacitor project fills `www/` with the release
front (see "Capacitor projects"), runs `cap sync`, then builds into `release/`
what `.ra` asks for:

| | `RELEASE_STORE` | `RELEASE_PORTABLE` |
|---|---|---|
| `RELEASE_ANDROID` | `{appName}_{version}.aab`, for Play | `{appName}_{version}_android.apk`, to download |
| `RELEASE_IOS` (on a Mac) | `{appName}_{version}.ipa`, for the App Store | |

- The front is built with its `.env.release` over `.env`. Without one, `ra release`
  warns and builds with `.env`.
- Java is `.ra`'s `ANDROID_JAVA_HOME` (a JDK's folder), else Android Studio's own
  JDK in its default folder, else `JAVA_HOME`'s, else the one on `PATH`. With none,
  the release stops before building.
- Android is built with the project's gradle wrapper (run with java directly)
  and signed with the Play upload
  key, `ANDROID_KEYSTORE`, through the Android Gradle plugin's injected signing:
  `build.gradle` needs no signing config. The keystore's password is asked for
  in the terminal unless `ANDROID_KEYSTORE_PASSWORD` is set.
- iOS is archived unsigned and exported for App Store Connect, signed
  automatically by Xcode for the team in the Xcode project, through the Apple
  ID in Xcode's settings or the `APPLE_API_*` key.

### Capacitor projects

`ra build` in a capacitor project is the dev build: it fills `www/` and runs
`cap sync`, ready to run from Android Studio or Xcode. `--env=release` builds with
the front's `.env.release`, as `ra release` does. Filling `www/` is:

1. The front, `../front`, is built with its own npm script: `build-mobile` when it
   has one, else `build` (`build-mobile:release` and `build:release` with
   `--env=release`). Without one, `ra build` builds it.
2. Its `dist/` is copied into `www/`.
3. The app's `vite build` adds `capacitor-app.js` from `app/`, with the same
   `--mode`.
4. The front's script tag in `index.html` is swapped for `capacitor-app.js`, which
   loads the front itself once its IPC routes are registered.

`ra serve` runs the app on Android while it's worked on. It rebuilds
`capacitor-app.js` when `app/` changes, and whenever `www/` changes, runs the app
again (a gradle build, not a hot reload). For the front's changes to get there, its
own `npm run serve` must copy its build into `www/`; otherwise run `ra build`.
`ra serve <id>` picks the device (`npx cap run android --list`), else it's the
first phone connected, else the first emulator.

## Publishing release files

`ra publish` (run from a Tauri, desktop or capacitor project's root) sends the
current version's release files, whatever `ra release` built on this machine,
where each belongs:

- `release/{name}_{version}_*` (installers, portable builds, the apk, with
  their updater `.sig` files) to the server over `scp`;
- `{name}_{version}.ipa` and the Mac App Store's `{name}_{version}.pkg` to App
  Store Connect, with `xcrun altool` and the `APPLE_API_*` key, on a Mac. The key
  file keeps the name App Store Connect gives it, `AuthKey_{APPLE_API_KEY}.p8`.
  Elsewhere, upload them with Apple's Transporter app;
- `{name}_{version}.aab` isn't uploaded yet: upload it in Play Console.

When there are store files, a server that isn't set up is skipped with a note.
`scp` comes with Windows 10/11 (the OpenSSH Client feature), Linux and macOS.
All of these are required in the project's `.ra`:

```
PUBLISHER_SSH_USER=root
PUBLISHER_SSH_HOST=example.com
PUBLISHER_SSH_PORT=22
PUBLISHER_SSH_KEY=~/.ssh/id_ed25519
PUBLISHER_REMOTE_DIR=/var/www/back/public/desktop
```

## Front-end assets

In vue projects, `public/` is the source of truth for static assets
(fonts, images, lang files, sprites) and is committed. Vite serves it in dev and
copies it into `dist/` on build.

Before `vite build`, the builder removes the symlinks under `public/` (such as
`public/uploads` pointing at the backend's uploads), so Vite doesn't copy their
targets into the build. They're restored in `public/` afterwards and recreated
in `dist/` as symlinks.

## Layout

- `main.go`: entrypoint
- `build/`: the build script (`go run ./build`)
- `src/cli/`: argument parsing and command dispatch
- `src/commands/`: the commands (plus the `Options` type)
- `src/builders/`: build targets (vue, tauri, desktop, capacitor)
- `src/releasers/`: release builds, after `ra release` tags (tauri, desktop, capacitor)
- `src/publishers/`: publishing release files (the server over scp, App Store Connect)
- `src/tauri/`: a Tauri project's config and CLI, for the three above
- `src/desktop/`: a desktop app's packages: the NSIS installer (`installer.nsi`), deb, AppImage, macOS app, dmg, App Store pkg
- `src/capacitor/`: a Capacitor app's Android (gradle) and iOS (xcodebuild) builds, its `www/` and `ra serve`
- `src/bundle/`: what the releasers share: updater signatures, Windows signing, zips, `release/`
- `src/crud/`: CRUD scaffolding generator and embedded templates
- `src/console/`: colored output
- `src/support/`: filesystem, string and shell helpers
- `src/config/`: bundle config
