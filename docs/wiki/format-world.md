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

![Two isolated poses from eagle.VANI](media/samples/vani.png)

*eagle.VANI, frames 0 and 18. Each panel is framed around its decoded pose.*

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

## Isolated examples

<details><summary>WLD — Terrain height samples from 1.wld</summary>

![WLD: Terrain height samples from 1.wld](media/samples/wld.png)

</details>

<details><summary>DG — A4_PVP.dg arena geometry</summary>

![DG: A4_PVP.dg arena geometry](media/samples/dg.png)

</details>

<details><summary>SMOD — A2_BlacksmithShop_01.SMOD</summary>

![SMOD: A2_BlacksmithShop_01.SMOD](media/samples/smod.png)

</details>

<details><summary>3DO — 01031.3DO static sword mesh</summary>

![3DO: 01031.3DO static sword mesh](media/samples/3do.png)

</details>

<details><summary>MANI — WaterMill_Wing.SMOD.mani applied to L_H2_WaterMill_Wing.SMOD</summary>

![MANI: WaterMill_Wing.SMOD.mani applied to L_H2_WaterMill_Wing.SMOD](media/samples/mani.png)

</details>

<details><summary>WTR — A2.wtr on an isolated test surface</summary>

![WTR: A2.wtr on an isolated test surface](media/samples/wtr.png)

</details>

## Binary layouts

The entries below are in disk order, with no implicit alignment. `list(T)`
starts with an `i32` element count. `str` is an `i32` byte count followed
by that many bytes, including the terminator if present. `name256` consumes
256 bytes and stops interpreting text at the first NUL. Types `u16`,
`i32`, `u32` and `f32` consume 2, 4, 4 and 4 bytes respectively.

```text
vec2       = f32[2]
vec3       = f32[3]
box        = vec3 min, vec3 max
basis      = vec3 position, vec3 forward, vec3 up
face       = u16[3]
vertex32   = vec3 position, vec3 normal, vec2 uv
vertex36   = vec3 position, vec3 normal, i32 bone, vec2 uv
vertex44   = vertex36, vec2 lightmapUV
collider   = list(vec3), list(face)

3DO        = str texture, list(vertex32), list(face)
SMOD       = vec3 center, f32 radius, box viewBounds,
             list(str texture, list(vertex36), list(face)),
             box collisionBounds, list(collider)
VANI       = vec3 center, f32 radius, box bounds,
             i32 meshCount, i32 frameCount, i32 frameMilliseconds,
             meshCount × (str texture, list(face), i32 vertexCount,
                          frameCount × vertexCount × vertex36),
             box finalBounds, i32 unknown
MANI       = i32 version=33, byte[56] skipped, i32 enable,
             vec3 axis, f32 radiansPerTick, byte[28] skipped
WTR        = f32 tileSize, u32 ARGB, i32 frameMilliseconds, list(name256)
DG         = box bounds, list(name256) textures, i32 lightmapCount,
             i32 rootPresent, [node if rootPresent > 0]
node       = vec3 center, box viewBounds, box collisionBounds, list(group),
             i32 colliderPresent, [collider if colliderPresent == 1],
             8 × (i32 childPresent, [node if childPresent > 0])
group      = i32 textureIndex,
             list(i32 lightmapIndex, list(vertex44), list(face))
```

In VANI a frame includes every vertex even when a vertex stays still. The
face array comes **before** the vertex count, and the vertices are
frame-major. At offset 40 the header stores mesh count, at 44 frame count
and at 48 frame duration. MANI's enable flag is at offset 60, its axis at
64 and its rate at 76. The WLD placement transform is stored separately.

### WLD record order

| Order | Record sequence |
|---|---|
| 1 | 4-byte kind. For FLD only, `u32 side`, `u16 heights[(side/2+1)²]`, `u8 textures[(side/2+1)²]`, `list(name256 texture, f32 tileSize, name256 walkSound)`. |
| 2 | `name256 layout`, then seven placement groups in order Buildings, Shapes, Trees, Grass, VANI A, VANI B, Dungeons. Each group is `list(name256 assets), list(i32 asset, basis)`. |
| 3 | `list(name256 MANI assets)`, `list(i32 building, i32 animation, basis)`, `name256 EFT library`, `list(basis, i32 sequence)`, 12 skipped bytes, Objects placement group. |
| 4 | `list(name256 music)`, `list(box, f32 radius, i32 asset, i32 unknown)`, `list(name256 sound)`, `list(box, list(i32 soundIndex))`, `list(i32 asset, vec3 center, f32 radius)`. |
| 5 | `list(box, f32 yaw)` blockers, then portals with 556 bytes per entry. Each portal stores `box, i32 parameter, name256 name, name256 comment, u8 flag, i16 parameter, u8 flag, vec3 target`. GX reads the box and advances over the remaining fields. |
| 6 | Spawn records, 40 bytes each. Studio preserves `i32, box, i32[3]`. Then `list(box, f32 radius, name256 text, name256 comment, i32 mode, i32 unknown)` named regions, 548 bytes each. |
| 7 | `i32 totalNPCsPlusWaypoints`, followed by `i32 type, i32 typeID, vec3 position, f32 orientation, list(vec3 patrolPoints)` per NPC until the total is exhausted. |
| 8 | FLD only, `name256 sky, name256 cloudA, name256 cloudB`. Both kinds then store 24 unused bytes followed by `f32 red, f32 green, f32 blue, f32 start, f32 end`. DUN can end with the optional 772-byte GXSK extension. |

All lists in the table have their own count, including nested lists.
Portal rows are 556 bytes and named regions 548 bytes. [WLD reader](../../internal/data/world/wld.go)
