# Building, testing and packaging GX

Run commands from the repository root unless noted. Client and server share the root `go.mod` / `go.sum`; `server/` has no separate Go module or Git repository. Go 1.27.4 is the tested toolchain. Confirm the version with `go version` and use the toolchain for your target architecture.

## Linux

Install Go, GCC, CMake, Ninja, `pkg-config`, OpenGL development headers, X11, Wayland/xkbcommon headers and ALSA development libraries. For Debian/Ubuntu:

```sh
sudo apt-get install build-essential cmake ninja-build pkg-config libvulkan1 mesa-vulkan-drivers libgl1-mesa-dev xorg-dev libwayland-dev libxkbcommon-dev libasound2-dev
./tools/build.sh
```

The script runs vet and unit tests. It builds `build/client/Shaiya GX`,
`build/shaiyacli`, `build/assets` and the three
GX Server programs in `server/build/`. On other distributions install the
equivalent packages. The client defaults to Vulkan. Use `./tools/build.sh --client` to build only the BGFX client, shaders and native library.
To build the terminal-only server programs with Go and CGO disabled, use
`./server/tools/build.sh`.

## Portable runtime requirements

GX Server's login, world and terminal console are built with CGO=0. Prebuilt
server programs require no desktop, OpenGL, C compiler or separate database
library. Run `build/gx_console[.exe]`, then enter `start server` or
`shutdown server`. Closing the console leaves the services running.

The client needs the platform graphics and audio libraries and a driver for its
[graphics API](#graphics-api). Extract the full client package to keep its
BGFX library and shaders beside the executable.

## Windows (native)

Install Go 1.27.4 amd64 and MSYS2 UCRT64. In the UCRT64 shell, install the
build tools:

```sh
pacman -S --needed git mingw-w64-ucrt-x86_64-gcc mingw-w64-ucrt-x86_64-cmake mingw-w64-ucrt-x86_64-ninja
```

Add Go and the UCRT64 `bin` directory to your PowerShell PATH, then run:

```powershell
powershell -NoProfile -ExecutionPolicy Bypass -File tools/build.ps1
```

Set `GX_MSYS2_ROOT` if MSYS2 was installed outside `C:\msys64`. The script
builds the BGFX client in `build/client`, utility executables in `build`, and
GX Server in `server/build`. The client defaults to Direct3D 11.

## macOS client bundle

On a Mac with Go 1.27.4, CMake, Ninja and the Xcode Command Line Tools, run
`./tools/build-macos.sh`. It creates an ad hoc signed
`build/macos-arm64/Shaiya GX.app` for Apple Silicon. The bundle targets
macOS 13 Ventura or later. Set `GX_MAC_ARCH=amd64`
to build the Intel bundle on an Intel Mac. The client defaults to Metal. Place your loose `data/` directory, including the
external font pack, beside the app in a writable folder.
`python3 tools/package_client.py --platform macos-arm64` (or `macos-amd64`)
packages the built bundle with the font pack and notices, like the other
client archives; releases publish both. `CONFIG.INI` and
client logs are also stored beside the app. The bundle connects to a GX Server
using the ordinary client settings.

## Graphics API

| Platform | Default BGFX API | Optional BGFX APIs |
|---|---|---|
| Linux | Vulkan | OpenGL |
| Windows | Direct3D 11 | Direct3D 12, Vulkan, OpenGL |
| macOS | Metal | |

For a different supported API, put `Renderer.INI` beside the executable
(beside `Shaiya GX.app` on macOS). Omit the file or set
`Backend=0` to use the platform default.

```ini
[Graphics]
Backend=0
```

Values are `1` Direct3D 11, `2` OpenGL, `3` Direct3D 12, `4` Vulkan and
`5` Metal. The client reports an error if the chosen API cannot initialize.
The older `[GX] API` setting in `CONFIG.INI` is ignored.

The OpenGL 3.3 Core reference build remains available for comparisons via
`tools/build.sh --opengl` on Linux or `tools/build.ps1 -OpenGL` on Windows.
Run `Shaiya GX -gl-check` to check graphics startup and shader loading
without game artwork. The BGFX build prints the active API.

## Tests and continuous integration

```sh
go vet ./...
go test ./...
go test -tags integration ./server/... -count=1
python3 -m unittest discover -s server/tools -p 'test_*.py'
python3 tools/check_publication.py --history
```

The publication check inspects staged source and, with `--history`, reachable history. Stage intended files first. It permits the explicitly distributed `server/data/` fixtures, the synthetic audio test tone, while rejecting client assets, local runtime copies, credentials and generated binaries.

`.github/workflows/ci.yml` builds the native client packages and checks
BGFX startup with Vulkan, Direct3D 11 and Metal. Linux also checks the
OpenGL reference renderer with Mesa under Xvfb. CI runs server integration
and portable startup checks. Client visual parity requires local game assets.

## Local assets and graphics checks

When reporting a client problem, include `logs/client.log`. The header records
the build, OS, CPU and physical RAM. The log records the API after successful
graphics initialization. Run with `-verbose` for detailed startup diagnostics.

Place the converted loose `data/` directory beside the Shaiya GX executable, or set `SHAIYA_DATA` / `-data` to that directory. The game no longer reads SAH/SAF. See [data formats and conversion](data-formats.md). The client loads external fonts from `data/fonts/`. Release packaging installs the versioned `resources/fonts/` pack, including its coverage manifest and licenses; no OS font installation is used.

```sh
SHAIYA_TEST_RENDER=1 SHAIYA_DATA=/path/to/ShaiyaGX/data \
SHAIYA_TEST_ARTIFACTS=/path/to/private/captures \
  go test -tags integration ./internal/app \
  -run 'TestHUDPolishOriginalAssetsGL|TestNativeChatAndLoginLogoGL' -count=1 -v
```

The internal N2 probe exercises end-to-end client/server behavior on Linux with a disposable SQLite database and isolated ports. Public integration tests live in `internal/app` and `server/`.

## Package a portable server

```sh
python3 server/tools/package.py --output out/portable
```

This requires Go and Python 3; the server needs no C compiler or GUI libraries. It emits `gx-server-linux-amd64.tar.gz`, `gx-server-windows-amd64.tar.gz` and `SHA256SUMS.txt`. Every package includes the terminal console, login/world, seed, server data, license notices and optional account/backup tools. The packager validates seed hashes, table counts and integrity before shipping and starts the native target in a disposable relocated directory.

Rebuilding does not take a new snapshot from a personal runtime. Refresh deliberately using [server storage instructions](../server/docs/sqlite.md), then build. Release binaries are attached to the GX repository's releases rather than committed into source history.

## Prepare a private client folder (Linux)

`python3 tools/package.py --source /path/to/converted/data --output /path/to/play-folder` builds a private BGFX runtime with the executable, native library, shaders and adjacent `data/` directory. It installs the versioned external fonts into `data/fonts/`; no launcher or development tools are needed. `--update` updates the BGFX runtime and preserves the installed game data and refreshes the external font resources. Start GX Server separately, then run the client directly. Windows uses the same converted data directory and its own `Shaiya GX.exe`; the Linux binary does not run on Windows. Keep source documentation/licenses in the repository and game archives out of Git.

## External typography and UTF-8

The bundled regular face is unmodified Wine Tahoma in `data/fonts/ui.ttf`, with 217 lazy
Noto Unicode/colour-emoji fallback faces indexed by `fonts.json`. The complete
redistributable pack is versioned under `resources/fonts/` and included in both
native client release archives. Preserve its LGPL/OFL license notices and per-font
copyrights. No game fonts are embedded and no OS font installation is required.
Place your local Arial regular and bold files at `data/fonts/arial.ttf` and
`data/fonts/arialbd.ttf`. `SHAIYA_FONT` and `SHAIYA_FONT_BOLD` override these paths. `python3 tools/font_pack.py`
verifies the pack inventory and hashes; `tools/prepare_fonts.py` is an optional
maintainer import step requiring fontTools, not a runtime/build dependency.

The gx-v0.1.4 client/server changes use UTF-8, retaining legacy ANSI decoding
for older resources. Update both GX endpoints together. Original packet sizes
remain fixed: character creation names have 18 bytes, UI account names 18 bytes,
the legacy short-password field 16 bytes and chat payloads at most 127 bytes.
The coordinated GX authentication extension supports passwords up to 128 UTF-8
bytes; account administration and both endpoints must be updated together.
These are byte budgets,
not character counts. Truncation and backspace preserve whole grapheme clusters.
SQLite stores the resulting text without an encoding migration.

The current Drive bundle includes gx-v0.1.26 client/server binaries and complete
client data. For later binary-only updates, update both endpoints from the
matching GitHub release. Tagged releases use the reviewed
notes in `docs/releases/<tag>.md`. Local work does not trigger publication automatically.
