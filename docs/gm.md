# GM commands

The maintained GM guide has moved to the
[GitHub Wiki — GM commands](https://github.com/Spelunkern/Shaiya-GX/wiki/GM-Commands).
It covers authority, syntax, examples, limits, transient spawns and protocol.

The editable documentation source is [docs/wiki/gm-commands.md](wiki/gm-commands.md).

A GM can preview rain with `/weather 1` or snow with `/weather 2`. The preview lasts ten minutes and applies only to their session. `/weather 0` cancels the preview and restores the map’s scheduled weather.

`/notice message` broadcasts custom text. `/notice index1` broadcasts notice 1 from the SQLite catalog.

`/cure` restores HP, MP and SP, clears active debuffs, and resets skill, consumable and mount cooldowns.

Clicking the map or minimap as a GM moves the character directly. The destination
map still loads when it changes. The click skips the portal effect and keeps the
current camera mode and orbit. If the landing is inside a portal, it activates
only when the character leaves and enters again. The client resolves a walkable
floor in the destination collision geometry, then the server uses that height as the
starting point for movement and fall damage. An unsupported destination
returns the character to the source.
