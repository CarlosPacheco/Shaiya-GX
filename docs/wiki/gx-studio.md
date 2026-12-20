# GX Studio

[GX Studio](https://github.com/Spelunkern/GX-Studio) is the standalone desktop
data editor for Shaiya GX. It edits supported loose client files, gameplay
definitions in SQLite and the GX World NpcQuest file. It also includes model,
effect, texture and audio viewers.

GX Studio runs on Windows, Linux and macOS 14+ (one Universal 2 package for
Intel and Apple silicon, ad-hoc signed).

- [Download GX Studio beta](https://github.com/Spelunkern/GX-Studio/releases)
- [Setup, editing guides and supported formats](https://github.com/Spelunkern/GX-Studio#readme)
- [Report an editor issue](https://github.com/Spelunkern/GX-Studio/issues)

The game and server build independently of Studio. Older GX archives may
contain the retired Go editor. Use the standalone beta for current Studio
development.

## Chaotic Squares

**Server Data → ChaoticSquare.ini** edits one list of recipes: the Chaotic
Square that shows each one, product, success rate and material cells. The
client needs no copy. Restart GX World after saving; see
[Chaotic Square](chaotic-square.md).

## Item boxes

**Server Data → ItemBoxes.ini** edits what each box gives: its number (the box
item's `ReqVg`), whether it picks one reward by weight or rolls each one, and
the rewards, as items or item grades. The list shows the item that opens each
box. The client needs no copy. Restart GX World after saving.
