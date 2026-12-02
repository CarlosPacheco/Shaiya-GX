# Shaiya GX portable client and server

## [Download the complete portable — Client + Server + Data](https://drive.google.com/file/d/13WCaePY_u8RnW8_WalPb2gEyTnqxDhBJ/view?usp=sharing)

**gx-v0.1.26 for Windows, Linux and macOS (Apple Silicon and Intel).** This
Google Drive package includes the clients, GX Server, GX Studio, client game
data, fonts and the development database.
**Everything is included; no separate data download is needed.**
Extract the entire package into a writable folder:

```text
Shaiya GX Portable/
  Client/
    Shaiya GX                        Linux
    Shaiya GX.exe                    Windows
    Shaiya GX (Apple Silicon).app    macOS
    Shaiya GX (Intel).app            macOS
    data/                            shared by every client
  Server/
    build/                           Linux and Windows
    build/macos-arm64/  build/macos-amd64/
    data/
    Start GX Server.sh / .bat / .command
  GX Studio/
  Start GX Studio.sh / .bat / .command
```

Start the server with `Server/Start GX Server.bat` on Windows,
`Server/Start GX Server.sh` on Linux or `Server/Start GX Server.command` on macOS,
then enter `start server` in the console. Open the client for your system in `Client/`.
Keep `Client/data/` beside the clients. The macOS apps are ad hoc signed, not
notarized: if macOS blocks the first launch, allow it in System Settings →
Privacy & Security.

**Latest binary update: [GitHub Releases](https://github.com/Spelunkern/Shaiya-GX/releases/latest).**
The Drive portable includes [GX Studio](https://github.com/Spelunkern/GX-Studio/releases) for every platform in `GX Studio/`.

Client packages now include `data/Vehicle/bones.ini` alongside fonts; merge both.
Starting with gx-v0.1.25, GX Server packages omit the former movement and
dungeon geometry catalogs. Player collision and floor detection run in the
client. Server packages still include the distributable SVMAP files, the
development seed and the offline mount-definition migration tool.

The [GitHub combined binary portable](https://github.com/Spelunkern/Shaiya-GX/releases/latest/download/gx-portable-linux-windows.tar.gz)
has the same `Client/` and `Server/` layout, with fonts, server maps and the development seed.
Supply loose client data matching the binary release. Original client
resources are not included in the source repository or GitHub binary archives.

[GitHub releases](https://github.com/Spelunkern/Shaiya-GX/releases/latest) provide updated packages with external fonts for each OS, including Apple Silicon and Intel Macs since gx-v0.1.26, with `SHA256SUMS.txt`. On macOS, keep `data/` beside `Shaiya GX.app`. To update, close the client, extract the appropriate package and replace that OS's executable and its packaged graphics files, or replace the app bundle on macOS. Merge the included `data/fonts/` into your existing `data/`. Retain the accompanying notices and licenses. The GitHub client packages include fonts, authored mount bindings and licenses, but no original game artwork/audio/maps or server database; GX Server is already included in the complete Drive package.

Both executables can share the same folder and `data/` directory. Keep the included licenses and notices when redistributing. Start GX Server separately, then open the executable for your OS. The client defaults to login address 127.0.0.1:31000; use `-login IP:PORT` and `-world-port PORT` for another server. Fonts are external resources in `data/fonts/`, including lazy Unicode and colour-emoji fallbacks. Preserve that directory and its license files with the data pack. Vorbis decoding is built in. No launcher, Go installation or media tools are needed.

Current BGFX builds use Vulkan on Linux, Direct3D 11 on Windows and Metal on macOS 13 or later by default. Keep the packaged native library and shaders with the client when updating. Linux also needs ALSA and X11/Wayland runtime libraries. The published Linux build targets Ubuntu 24.04 (glibc 2.39); a local build may have different requirements. If extraction loses execute permissions, run `chmod +x 'Shaiya GX'`. The gx-v0.1.26 complete portable uses OpenGL 3.3 Core.

The executable discovers adjacent data independently of the working directory. For development, `-data PATH` or `SHAIYA_DATA` overrides it. Compatible data uses PNG interface images and cursors, Ogg Vorbis audio, and an EP5 `Character/Skill.SData`. Legacy SAH/SAF archives do not load directly.

Source, build instructions and third-party font sources: https://github.com/Spelunkern/Shaiya-GX

## Updating existing client data

Update GX Server and the client together and preserve the existing server runtime database.
See the [gx-v0.1.24 upgrade guide](releases/gx-v0.1.24-upgrade.md).

To update an older installation with the GitHub binaries, close the client and
run the following commands from a source checkout. Set `ORIGINAL_CLIENT` to the
original archive directory and `SHAIYA_DATA` to your active loose-data directory.

```sh
go run ./cmd/assets -data "$ORIGINAL_CLIENT" png cl.tga "$SHAIYA_DATA/interface/cl.png"
go run ./cmd/skillpatch -spear-wind-spin-only -input "$SHAIYA_DATA/Character/Skill.SData" -output "$SHAIYA_DATA/Character/Skill.v18.SData"
```

Back up `Character/Skill.SData`, then replace it with the generated
`Skill.v18.SData` under the original filename. The light uses `interface/cl.png`
and the skill catalog enables spears for Enhance Wind Spin.

## Optional maintainer packaging

The complete Drive download above needs no assembly. Maintainers who want a
binary-only folder from GitHub release archives can run:

```sh
python3 tools/package_bundle.py --archives /path/to/archives --without-data --output /path/to/new-folder
```

The resulting `Client/` and `Server/` directories contain both operating
systems. Add updated game resources to `Client/data/` separately, retaining the
packaged external fonts. The server includes its distributable maps and seed;
keep an existing personal runtime separate during upgrades.

## Startup diagnostics

Missing or damaged interface images use placeholders instead of aborting startup.
See `logs/client.log` beside the executable (and `client.previous.log` for the
preceding session). The log starts with the system specifications and records
failures. Use `-verbose` for detailed graphics and resource diagnostics.
Read-only installations fall back to the user cache or
temporary directory. Blocking errors display the diagnostic location; see
[troubleshooting](wiki/troubleshooting.md#startup-and-incomplete-interface-resources).
