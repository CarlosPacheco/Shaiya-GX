# Shaiya GX

Shaiya GX is an open-source project for building MMORPGs inspired by Shaiya.
It provides a complete environment with a game client, **GX Server**, an
embedded **SQLite** database, and **GX Studio**, a dedicated visual editor for
game data and maps.

The Shaiya GX client uses **BGFX**, with **Vulkan on Linux**, **Direct3D 11 on Windows**
and **Metal on macOS** by default. Linux is the primary development platform.
Run `tools/build.sh --client`
to build the Linux BGFX client in `build/client` with its native library and
shaders. The OpenGL 3.3 Core reference build is available through
`tools/build.sh --opengl`.
The client and server are written in **Go**. See the
[build guide](docs/building.md) for platform requirements and macOS bundles.

[![A player exploring a village in Shaiya GX](gallery/2026-11-29-in-game.png)](gallery/2026-11-29-in-game.png)

[See the screenshot gallery](gallery/README.md) ·
[Download and play](#download-and-play) ·
[Explore GX Studio](https://github.com/Spelunkern/GX-Studio)

## Download and play

The [gx-v0.1.26 complete portable build](https://drive.google.com/file/d/13WCaePY_u8RnW8_WalPb2gEyTnqxDhBJ/view?usp=sharing)
bundles the Windows, Linux and macOS clients, GX Server, game data, a development
database for local play, and tools including GX Studio. Everything is ready
to use after extraction. You can get started without building from source
or setting up a separate database. This archived build uses OpenGL 3.3 Core.

1. Extract the entire package to a writable folder. Keep `Client/` and
   `Server/` intact.
2. Open the GX Server console in a terminal. Run `Server/build/gx_console`
   on Linux or `Server/build/gx_console.exe` on Windows. At the console
   prompt, enter `start server`.
3. Launch **Shaiya GX** from the `Client/` folder. When you're done, enter
   `shutdown server` in the server console to stop it cleanly.

GX changes frequently, so we recommend keeping your build up to date.
[GitHub Releases](https://github.com/Spelunkern/Shaiya-GX/releases/latest)
provides binary updates for an existing installation. Follow the
[portable setup and upgrade guide](docs/client-portable.md) to apply
updates while preserving your game data and server database.

[First-run guide](docs/quickstart.md)

## Community

GX is in active, advanced development with a small group of testers and
contributors. Testing, bug reports, documentation, and code contributions
are welcome. [Join the development Discord](https://discord.gg/RnMrMPdBbY) ·
[Read the contributor guide](CONTRIBUTING.md)

GX is developed for recreation and research. You are responsible for how you
choose to use it.

## Documentation

- [Build and test GX](docs/building.md)
- [Run and maintain GX Server](docs/server.md)
- [Explore the project wiki](https://github.com/Spelunkern/Shaiya-GX/wiki)
- [Look up game packets and wire formats](https://github.com/Spelunkern/Shaiya-GX/wiki/Game-Packets)

## License

The project is released under the permissive [BSD 3-Clause License](LICENSE).
Keep the copyright and license notices when redistributing GX. Using the
copyright holder's or contributors' names to endorse or promote a derived
project requires prior written permission.
