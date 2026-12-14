# Shaiya GX

Shaiya GX is a high-performance, open-source suite of client, server, and
development tools inspired by Shaiya 5.4. It provides a foundation for
building MMORPGs.

GX is written in Go for its readable syntax and straightforward development
workflow. The client renders with Vulkan 1.3 on Linux and Windows. The server uses SQLite as its embedded
database.

See the [build guide](docs/wiki/building-and-testing.md) to get started. GX Studio is the
companion editor for game data and maps.

![A player exploring a village in Shaiya GX](screenshot.png)

[Download and play](#download-and-play) ·
[Explore GX Studio](https://github.com/Spelunkern/GX-Studio)

## Download and play

The [gx-v0.1.34 complete portable build](https://drive.google.com/file/d/1iW2Ty1ZTCvmsFz_raNfCp1-YxHcRV4DP/view?usp=sharing)
bundles the Windows and Linux clients, GX Server, game data, a development
database for local play, and tools including GX Studio. Everything is ready
to use after extraction. You can get started without building from source
or setting up a separate database. The latest GitHub packages include the current client binaries and the
distributable GX Server, development database and server maps.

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
[portable setup and upgrade guide](docs/wiki/client-portable.md) to apply
updates while preserving your game data and server database.

[First-run guide](docs/wiki/quickstart.md) · [Minimum hardware](#minimum-hardware)

## Community

GX is in active, advanced development with a small group of testers and
contributors. Testing, bug reports, documentation, and code contributions
are welcome. [Join the development Discord](https://discord.gg/RnMrMPdBbY) ·
[Read the contributor guide](CONTRIBUTING.md)

GX is developed for recreation and research. You are responsible for how you
choose to use it.

## Documentation

- [Build and test GX](docs/wiki/building-and-testing.md)
- [Run and maintain GX Server](docs/wiki/server-operations.md)
- [Explore the project wiki](https://github.com/Spelunkern/Shaiya-GX/wiki)
- [Look up game packets and wire formats](https://github.com/Spelunkern/Shaiya-GX/wiki/Game-Packets)

## License

Shaiya GX is distributed under the [BSD 3-Clause License](LICENSE). See the
[third-party licenses and notices](THIRD_PARTY_LICENSES.md) for bundled dependencies.
Keep the copyright and license notices when redistributing GX. Do not use
the author's or contributors' names to brand, endorse, or promote projects
built with this code.


## Minimum hardware

| Platform | Processor and system | Graphics requirement |
| --- | --- | --- |
| Windows | x86-64 processor, Windows 10 or later | Hardware Vulkan 1.3 with dynamic rendering and synchronization2 |
| Linux | x86-64 processor, desktop Linux with X11 or Wayland and ALSA. The published portable build targets Ubuntu 24.04 (glibc 2.39) | Hardware Vulkan 1.3 with dynamic rendering and synchronization2 |

### Minimum GPU families

These are the oldest families whose drivers offer the required API. Newer GPUs
qualify when their driver exposes the features above. Meeting the API
requirement does not guarantee a playable frame rate.

| Renderer | AMD | NVIDIA | Intel |
| --- | --- | --- | --- |
| Windows · Vulkan | Radeon RX 400 series (Polaris, GCN 4) | GeForce GTX 750 Ti (Maxwell) | HD Graphics 520/530 ([6th generation Core](https://www.intel.com/content/www/us/en/support/articles/000005524/graphics-drivers.html)) |
| Linux · Vulkan | Radeon HD 7000 series with GCN ([Mesa RADV](https://docs.mesa3d.org/drivers/radv.html) on the `amdgpu` kernel driver) | GeForce GTX 750 Ti (Maxwell), with the NVIDIA driver or [Mesa NVK](https://www.collabora.com/news-and-blog/news-and-events/nvk-enabled-for-maxwell,-pascal,-and-volta-gpus.html) 25.1 or later | HD Graphics 520/530 (6th generation Core) with Mesa ANV |

Windows drivers for AMD GCN 1 to 3 cards stop short of Vulkan 1.3, so those
cards are not supported on Windows.

GX has been tested on a GeForce RTX 3050 6 GB with Vulkan on Linux and with the
Windows build under Wine. The older families above come from driver support and
have not been tested with GX.

The client needs a writable install directory and space for the loose `data/`
folder. Allow about 2 GB for the client and standard game data. The complete
portable package also includes the server and tools and requires additional space.
Memory and frame rate vary with resolution, graphics settings and crowd size.

Vulkan is the default renderer. On Windows the client also includes a Direct3D 11
compatibility renderer: it starts automatically when Vulkan cannot initialize, and
can be chosen with `RENDERER=DX11` under `[GX]` in `CONFIG.INI` or with
`-renderer dx11`. Dynamic Shadows are Vulkan only. Releases gx-v0.1.33 to
gx-v0.1.34 were Vulkan only.
Their code remains in the history: revision `5852969` is the last one with all
three, for anyone who wants to continue them.

