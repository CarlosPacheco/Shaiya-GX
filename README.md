# Shaiya GX

Shaiya GX is an open-source project for building MMORPGs inspired by Shaiya.
It provides a complete environment with a game client, **GX Server**, an
embedded **SQLite** database, and **GX Studio**, a dedicated visual editor for
game data and maps.

GX runs natively on **Linux and Windows**, with Linux as the primary
development platform. The client and server are written in **Go**, chosen for
its performance and straightforward code that contributors can learn,
modify, and maintain. The client renders with **OpenGL 4.5**.

[![A player exploring a village in Shaiya GX](gallery/2026-11-29-in-game.png)](gallery/2026-11-29-in-game.png)

[See the screenshot gallery](gallery/README.md) ·
[Download and play](#download-and-play) ·
[Explore GX Studio](https://github.com/Spelunkern/GX-Studio)

## Download and play

[Download the complete Windows and Linux portable package](https://drive.google.com/file/d/1KBX2HQCjUV8GTM46xoWTuYhKKjKIlvzN/view?usp=sharing).
It includes the client, server, game data, and a development database for
local testing.

Extract the package, run the GX Server console, and enter `start server`.
Then launch **Shaiya GX** from the Client folder. See the
[portable setup guide](docs/client-portable.md) for paths and requirements.

[First-run guide](docs/quickstart.md) ·
[Binary updates on GitHub](https://github.com/Spelunkern/Shaiya-GX/releases/latest)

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

## License

The project is released under the permissive [BSD 3-Clause License](LICENSE).
Keep the copyright and license notices when redistributing GX. Using the
copyright holder's or contributors' names to endorse or promote a derived
project requires prior written permission.
