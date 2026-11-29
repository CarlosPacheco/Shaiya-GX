# Client tables, text and configuration

[Format catalog](data-formats.md) · [Server formats](format-server.md)

![Item and equipment records in GX Studio](https://raw.githubusercontent.com/Spelunkern/GX-Studio/df7d0c3d45fae3a0a299f3fbd2fa2de683485955/gallery/studio-equipment.png)

*An equipment record and its resolved model. The table supplies identity and presentation fields. The linked mesh and texture supply the geometry and pixels.*

## SData binary tables

`.SData` is a family of schemas. The selected reader determines group
boundaries, record widths, string encoding and IDs. Use the parser for that
table and episode when editing or importing. [SData readers](../../internal/data/sdata)

| Client file | Contents and use |
|---|---|
| `Item/Item.SData` | Item categories and records keyed by type and type ID. GX loads names, descriptions, icon/model selectors and item attributes for presentation. The server resolves its own definitions and validates inventory changes. [Item reader](../../internal/data/sdata/item.go) |
| `Character/Skill.SData` | EP5 skill groups with nine rank slots. Supplies linked icons, animations, tooltips, costs, targeting and effect metadata. [Skill reader](../../internal/data/sdata/skill.go) |
| `Monster/NpcSkill.SData` | Same nine-slot record family with its own one-based skill IDs. Wire level 100 selects rank one here. [Skill reader](../../internal/data/sdata/skill.go) |
| `Monster/Monster.SData` | Monster definition rows supplying client display and related metadata. MON separately links the model, animation and sound. [Monster reader](../../internal/data/sdata/monster.go) |
| `Npc/NpcQuest.SData` | NPC definitions and service metadata, quest definitions, rewards and item-to-quest relationships. The client uses its local copy to draw NPC and quest UI. [NPC reader](../../internal/data/sdata/npc.go) · [Quest reader](../../internal/data/sdata/quest.go) |
| `Item/Cash.SData` | Native shop product index, categories, icons, prices and bundled item entries. GX accepts the old root path as a fallback. GX Server handles purchases using its server product data. [Cash reader](../../internal/data/sdata/cash.go) · [Item Mall](item-mall.md) |

![Player skill records opened in GX Studio](https://raw.githubusercontent.com/Spelunkern/GX-Studio/df7d0c3d45fae3a0a299f3fbd2fa2de683485955/gallery/studio-player-skills.png)

*Player skill SData in Studio. Fields belong to one skill rank in its group.*

## INI, CFG and text

| File | Structure and use |
|---|---|
| `WorldMap.INI` | One section per region with `Country`, `Map`, `Click` and `Image`. Click bounds are in the original 512×512 content space. Migrated from the legacy WorldMap CFG. [Reader](../../internal/data/world/worldmap.go) |
| `DungeonMiniMaps.INI` | Map-specific X/Z information used to project coordinates onto dungeon minimaps. [Reader](../../internal/data/world/dungeon_minimap.go) |
| `MapScreens.INI` | Map ID to interface image assignments for loading screens. |
| `Tip.INI` | UTF-8 `[Tips]` key-value entries selected at random during loading. |
| `Filter.INI`, `Vehicle/bones.ini` | Chat filter and vehicle bone configuration, each with its own schema. |
| `sysmsg-uni.txt` | UTF-16 resource strings keyed by numeric message ID. Map names use `11001 + MapID` for IDs 0–199. |
| `world/<id>.txt` | UTF-16 area captions keyed by the original WLD named-area record position. Leave gaps for records using bitmap captions. |

[Runtime data guide](../../docs/data-formats.md) · [World formats](format-world.md)

## JSON and local state

`interface/MiniMap/map-sizes.json` provides optional minimap scale metadata.
`fonts/fonts.json` maps fallback faces to coverage ranges. Local settings
such as video and sound, UI layout, revolver assignments, quick potions and
local actions use separate JSON files in GX's writable config directory.
They travel independently from the loose asset pack. [Minimap projection](../../internal/app/minimap_projection.go) · [User options](user-options.md) · [Native typography](native-typography.md)
