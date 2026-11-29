# World formats

[Format catalog](data-formats.md) · [Server map formats](format-server.md)

![A loose WLD rendered in GX Studio with terrain, trees, a lake and sky](https://raw.githubusercontent.com/Spelunkern/GX-Studio/df7d0c3d45fae3a0a299f3fbd2fa2de683485955/gallery/studio-live-map.png)

*GX Studio Live Map. This outdoor scene shows how a WLD placement and environment file combines independently loaded terrain textures, vegetation, sky and water.*

Native world readers consume little-endian integers and IEEE-754 floats. The
shared reader distinguishes fixed NUL-padded names from signed 32-bit length
prefixed strings. A position is three floats in X/Y/Z order. The source links
below give the exact read order and record sizes. [World primitives](../../internal/data/world/reader.go)

## WLD

A four-byte kind field selects `FLD` (outdoor field) or `DUN` (dungeon).
A field starts with a uint32 map side, then `(side/2+1)²` uint16 heights,
the same number of byte texture assignments and terrain layers. Each layer
stores a 256-byte texture name, float32 tile size and 256-byte walk-sound name.
GX renders a four-triangle terrain fan per eight-unit square.

The shared part names the layout and groups building, shape, tree, grass,
VANI, placed dungeon and other resources. A placement stores an asset index
and orientation basis with position. Later sections contain animated-object
placements, EFT sequence IDs, music boxes, sound boxes and point emitters,
blockers, portal bounds, named regions and NPC placement/patrol metadata.
Portal contact uses the WLD boxes, while destinations and access checks come
from the server. Mode-zero named regions use the record index in
`world/<id>.txt`. Mode-two records can reference a title PNG.

FLD stores three 256-byte names for sky and clouds before its fog fields.
DUN uses a named dungeon layout, its own fog settings and optionally the GX
`GXSK` footer. That footer is four signature bytes and three 256-byte
NUL-padded filenames in Sky, Cloud A, Cloud B order. [WLD reader](../../internal/data/world/wld.go) · [Dungeon environment](../../internal/data/world/dungeon_environment.go)

## DG

DG starts with bounds, texture names, a lightmap count and a root presence
flag. Each octree node supplies view/collision bounds, groups keyed by
texture index, an optional collision mesh and eight child slots. Mesh records
supply a lightmap index, 44-byte vertices with position, normal and two UV
pairs, and indexed triangle faces. GX loads the DG referenced by a DUN and also supports full DG
assets placed in a FLD. In a field, the placement basis transforms the geometry
and collision while the field keeps its own environment. [DG reader](../../internal/data/world/dg.go) · [Collision readers](../../internal/data/world/collision.go)

![GX rendering a dungeon interior with lit floors, walls and columns](media/dungeon-render.png)

*Dungeon interior rendered in GX. The DG supplies the room geometry, material
references and lightmap UVs. The torch visuals use the effect path.*

## SMOD and 3DO

| Format | Payload | GX use |
|---|---|---|
| `.smod` | Bounds, mesh records with textures, vertex attributes and indexed faces, plus collision data in supported records | Static field geometry and its collision. Tree collision has a dedicated reader for the native variant. |
| `.3do` | One texture name, counted vertices with position, normal and UV, then indexed triangles | A single textured static object for world placements. |

[SMOD reader](../../internal/data/world/smod.go) · [3DO reader](../../internal/data/world/o3d.go) · [Collision readers](../../internal/data/world/collision.go)

## VANI and MANI

| Format | Payload | GX use |
|---|---|---|
| `.vani` | Center, radius and bounds, mesh and frame counts, frame interval in milliseconds, textured indexed meshes with a full vertex pose per frame, and final bounds | Advances vertex animation for both WLD VANI groups. |
| `.mani` | Version 33 record with an enable flag, float32 rotation axis and angular speed in radians per 30 Hz tick | Rotates the referenced mesh through its WLD MANI placement. Other native fields are skipped by GX's rotation reader. |

[VANI reader](../../internal/data/world/vani.go) · [MANI reader](../../internal/data/world/mani.go)

## WTR and map textures

The WTR header stores float32 tile size, uint32 ARGB tint and int32 frame
interval in milliseconds. A counted array of 256-byte texture names follows.
GX uses the tile size to scale UVs and the interval to choose the animated
texture. The water surface and its placement are supplied by the map.
Field and dungeon lightmaps are sampled textures. GX Studio can paint and
save field lightmaps as RGB, and DG supplies its own lightmap references and UVs.
See the lake and ground in the Live Map capture above. [WTR reader](../../internal/data/world/wtr.go) · [DG reader](../../internal/data/world/dg.go) · [Texture formats](format-media.md)
