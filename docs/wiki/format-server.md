# Server data formats

[Format catalog](data-formats.md) · [Client world formats](format-world.md) · [Server storage](server-storage.md)

## SVMAP

GX World loads `data/maps/<numeric-map-id>.svmap` at startup and reads it
again when constructing an instance. The file defines the walkability mask,
monster placement, NPC routes, portal destinations and rebirth volumes.
The client uses the WLD and associated assets for the same world ID.

![Top-down visualization of mask, monster areas, NPCs, portals and rebirth boxes parsed from map 1](media/svmap-map-1.png)

*Projection of the real [map 1 file](../../server/data/maps/1.svmap).
Areas and points are projected onto X/Z. NPC route segments connect stored
waypoints. Markers indicate server positions and areas, independent of the
client minimap art.*

All scalar values are little-endian. `vec3` is three float32 values in X/Y/Z
order. A box is two vectors. Top-level record counts are signed int32.

| Block, in read order | Layout | How GX uses it |
|---|---|---|
| Map size and mask | int32 side, then `side²/8` packed bytes | Index `floor(z) * side + floor(x)`, least-significant bit first in each byte. Zero means walkable. Used by mask navigation and spawn placement. |
| Cell size | int32 | Native cell-size metadata retained by the loader. |
| Ladder records | Count then 12 bytes per record | The SVMAP reader advances past these records. GX ladder geometry is supplied by the geometry catalog. |
| Monster areas | Count then, per area, lower/upper vec3, record count and pairs of uint32 mob ID and quantity | Places mobs from definitions inside area bounds, prefers walkable mask cells and tracks respawn groups. |
| NPCs | Count then int32 type, int32 definition ID, point count and points of vec3 plus float32 yaw | Builds authoritative NPC placement and patrol. GX converts yaw in radians to its game angle. |
| Portals | Count then vec3 origin, int32 faction or portal ID, uint16 min and max level, uint32 target map, vec3 destination | Validates and routes transitions. The row order determines the portal index. Optional portal bounds supply server contact volumes. |
| Rebirth areas | Group count. Each group has int32 box count, faction and unused word, then that many boxes | Supplies faction-specific bind/rebirth areas. |
| Named areas | Count then 32 bytes per record | The SVMAP reader advances past the records. Client labels use the WLD. |

[SVMAP loader](../../server/internal/world/svmap.go) · [Walk-mask rule](../../server/internal/world/entities.go) · [Portal bounds](../../server/internal/world/portal_bounds.go)

## Isolated examples

<details><summary>JSON — Version and map fields from a generated geometry manifest</summary>

![JSON: Version and map fields from a generated geometry manifest](media/samples/json.png)

</details>

## Baked geometry and navigation

`gx_mapbuild` builds the derived geometry catalog from matching client data
and map inputs. Keep each map's files together when deploying them.

| File | Contents and use |
|---|---|
| `<id>.gxcol` | Gzip-compressed Go gob with format version, map ID, collision triangles, dynamic meshes and terrain heights. Used by authoritative physics and collision paths. |
| `<id>.gxphysics` | Gzip and gob player-physics resource with its own version, map ID, embedded collision record and water flag. |
| `<id>.gxnav` | Binary navigation mesh produced by the Recast baker. Used by the geometry navigation path. The normal SVMAP mask navigation is described above. |
| `<id>.manifest.json` and `catalog.json` | Versioning, source and output digests and map list. The loader checks compatibility with the reader and rules versions. |
| `data/game/PortalBounds.json` | Optional map/portal contact volume catalog. Augments the SVMAP portal origin and routing data. |

[Bake and artifact layout](../../internal/mapnav/bake.go) · [Catalog validation](../../internal/mapnav/catalog.go) · [Map builder](../../server/cmd/gx_mapbuild)

### Derived record layouts

- **GXCOL** stores gzip-compressed Go gob record
  `{Version int, MapID uint16, Triangles []Triangle, Dynamic []Dynamic, MapSize uint32, Heights []uint16}`.
  A triangle is three `[3]float64` vectors.
- **GXPHYSICS** stores gzip-compressed gob record
  `{Version int, MapID uint16, Physics physicsFile, Water bool}`. The
  embedded `physicsFile` has the GXCOL schema. The player resource and
  embedded collision resource validate their versions independently.
- **GXNAV** is a Detour tile set. Its 40-byte little-endian header is
  `i32 magic=0x4d534554, i32 version=1, i32 tileCount, f32[3] origin,
  f32 tileWidth, f32 tileHeight, u32 maxTiles, u32 maxPolys`. Each tile
  starts with `u32 tileRef, i32 size` followed by that many Detour tile
  bytes. [Detour decoder](https://github.com/arl/go-detour/blob/v0.1.3/detour/mesh.go)
- **PortalBounds.json** keys the outer object by map ID and each inner
  object by portal index. Each value has uint16 `target`, float32
  triples `min` and `max`, and optional float32 `arrival_y`.

[Collision schema](../../internal/mapnav/bake.go) · [Player physics schema](../../internal/mapnav/player_resources.go)

<details><summary>GXNAV — polygons decoded from the first tile of map 1</summary>

![Decoded tile polygons](media/samples/gxnav.png)

</details>

<details><summary>GXCOL — sampled collision triangles from map 1</summary>

![Collision geometry in X/Z](media/samples/gxcol.png)

</details>

<details><summary>GXPHYSICS — heightfield decoded from the player physics artifact</summary>

![Map 1 player physics heightfield](media/samples/gxphysics.png)

</details>

## Gameplay catalogs, scripts and storage

| Format | Contents and use |
|---|---|
| `data/game/*.ini` | Sectioned gameplay catalogs. `Map.ini` controls map rules and starts. `SafeZones.INI` supplies protected areas. `WorldDrops.ini`, `ItemBoxes.ini` and `ItemEnchant.ini` supply economy rules. `GuildHouse.ini`, `TeleportRunes.ini`, `Obelisk.ini` and `KillStatus.ini` supply their feature rules. `Notices.ini` and `MobAIMessages.ini` supply text and related settings. |
| `data/game/NpcQuest.SData` | Authoritative NPC and quest definition catalog loaded by GX World. Keep its IDs aligned with the client presentation catalog and map NPC records. |
| `.lua` | GX mob AI definitions, behavior modules and catalog. The server supplies the host API and execution limits. |
| `rapture.sqlite` | Authoritative SQLite database for accounts, characters, items, quests, guilds and world state. Templates and other managed definitions also use SQLite tables. The portable seed manifest validates the distributed database. |
| `.local/runtime.env` | Optional local KEY=VALUE configuration read by server executables. Scope and accepted keys are documented in the operations guide. |

[World catalog loading](../../server/internal/world/gameini.go) · [Distributed gameplay catalogs](../../server/data/game) · [Lua AI](../../server/ai/README.md) · [SQLite storage](server-storage.md) · [Server operations](server-operations.md)

<details><summary>SQLite — schema from the distributed seed</summary>

![Column names and types from the product table](media/samples/sqlite.png)

</details>

<details><summary>Lua — excerpt of the authoritative AI catalog</summary>

![GX Server AI catalog excerpt](media/samples/lua.png)

</details>

![GX Studio NPC dialog editor showing the NPC and quest data layer](https://raw.githubusercontent.com/Spelunkern/GX-Studio/df7d0c3d45fae3a0a299f3fbd2fa2de683485955/gallery/studio-npc-dialogue.png)

*Studio displays the shared NPC and quest record family. The server's deployed copy governs quest rules.*
