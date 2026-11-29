# Client tables, text and configuration

[Format catalog](data-formats.md) · [Server formats](format-server.md)

![Item and equipment records in GX Studio](https://raw.githubusercontent.com/Spelunkern/GX-Studio/df7d0c3d45fae3a0a299f3fbd2fa2de683485955/gallery/studio-equipment.png)

*An equipment record and its resolved model. The table supplies identity and presentation fields. The linked mesh and texture supply the geometry and pixels.*

[SData](#sdata) · [INI](#ini) · [CFG](#cfg) · [TXT](#txt) · [JSON](#json)

## SData

![SDATA: One record decoded from Character/Skill.SData](media/samples/sdata.png)

*One record decoded from Character/Skill.SData.*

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

### SData binary layouts

All lengths and counts in the decoded payload are little-endian signed
32-bit integers. `str` is a byte length followed by that many bytes.
The supported SEED envelope has a 64-byte header. At offset 40 it stores
a checksum word, followed by the decoded length at 44, or at 48 if that
word is zero. Encrypted payload blocks start at 64 and are 16 bytes each.
Plain files start directly at the first count. [Envelope reader](../../internal/data/sdata/seed.go)

| Table | Layout after unpacking |
|---|---|
| Item | `list(list(item))`. Each item has two strings (name, description), then an 81-byte body: `u8 type, id, model, icon; u16 minLevel; u8 country, classes[6], growth, type2, type3; u16 requiredStats[6], reqVG; u8 reqOG, reqIG, range, attackTime, attribute, special, slots; u16 quality, attack, attackAdd, defense, resist, recoveryHP, recoverySP, recoveryMP, stats[6]; u8 speed, expAbsorb; u32 buy, sell; byte[4] grade/drop; u8 server, count`. |
| Skill and NPC skill | `i32 groupCount`, then nine entries per group. Each entry stores `str name, str description, byte[116] payload`. Offsets below are relative to that payload. |
| Monster | `list(str name, u16 model, u16 level, u8 AI, u32 HP, u8 scale, u8 size, u8 element, u32 normalTime, u8 normalStep, u32 chaseTime, u8 chaseStep, (u8 attackType, u8 attackAnimation)[3], u8 attackPlus3, u16 questItem)`. |
| Cash | `list(u32 index, u32 category, u32 icon, u32 cost, (u32 itemID, u8 count)[24], str name, str code, str description)`. There are 136 fixed bytes before the first string. |

### Skill payload offsets

| Offset | Fields |
|---|---|
| 0–16 | Level at 0 (`u8`), icon at 1 (`u16`), animation at 3 (`u8`), NPC visual at 4 (`u16`), player toggle at 5 (`u8`), sound at 6 (`u16`), required level at 8 (`u16`), faction at 10 and six class bytes at 11. |
| 18–39 | Points, show, attack and effect at 18–21. Detail at 22 (`u16`), weapon flags from 24, shield flag at 39. |
| 40–60 | SP at 40 and MP at 42 (`u16`), ready time at 44, reset time at 45 (`u16`), reach at 47, attribute at 49, prerequisite at 52 (`u16`), success type/value at 54–55, target at 56, apply range at 57, multiattack at 58, keep time at 59 (`u16`). |
| 67–95 | Damage type at 67, damage at 68, periodic damage type at 74, periodic damage at 75, extra damage at 81. Damage arrays are three `u16` values. Three ability entries at 87, 90 and 93 each contain `u8 type, i16 value`. |
| 96–115 | Heal at 96 and periodic heal at 102, each three `i16` values. HP limit at 110, fixed range flag at 111, change type at 112 and level at 114 (both `u16`). |

Unlisted bytes are left uninterpreted by this reader. The visual selector
and player toggle views overlap at byte 5. [Skill reader](../../internal/data/sdata/skill.go)

### NPC and quest catalog

The NPC block consists of 13 consecutive counted groups. Every row starts
with `u8 type, u16 typeID`. Group 1 then has `u8 merchantType`. Common
fields follow, `i32 model, i32 moveDistance, i32 moveSpeed, i32 faction,
str name, str welcome`. Group 1 adds counted `(u8 type, u8 id)` stock.
Group 2 adds three routes, each `u16 map, f32[3] destination,
str name, u32 cost`. Every row then has two counted arrays of uint16
quest IDs, first start then end. The item links and quest blocks follow. Item links have exactly
65,536 entries in (type, ID) order. Each entry contains counted uint16
arrays of start and end quest IDs. The quest block then begins with its
own int32 count.
[Exact NPC and route reader](../../internal/data/sdata/npc.go) · [Exact item-link and quest reader](../../internal/data/sdata/quest.go)

The quest record's physical field order is as follows. A quest item is
three bytes in type, ID, quantity order.

```text
u16 id, str name, str summary
u16 minLevel, u16 maxLevel
u8 faction, u8 reserved, u8 male, u8 female, u8[6] jobs
u16 HG, i16 VG, u8 CG, u8 OG, u8 IG, u16 previousQuest
u8 requireParty, u8[6] partyJobs
u32 minMinutes, maxMinutes, tickStart, tickKeep, tickReceive
u8 startType, u8 startNPCType, u16 startNPCID, u8 startItemType, u8 startItemID
questItem[3] startItems
u8 endType, u8 endNPCType, u16 endNPCID
questItem[3] farmItems
u8 pvpKills, (u16 id, u8 quantity)[2] mobObjectives
u8 resultType, u8 userSelect
result[3] rewardsAndConditions
str[3] completionMessages, str[4] descriptions

result = u16 needMobID, u8 needMobCount, u8 needItemID, u8 needItemCount,
         u32 needTime, u16 needHG, i16 needVG, u8 needOG,
         u32 experience, u32 money, u8 itemType, u8 itemID, u16 nextQuest
```

## INI

![INI: Map 1 entry from WorldMap.INI](media/samples/ini.png)

*Map 1 entry from WorldMap.INI.*

INI files use `[section]` headers and `key=value` assignments.

- `WorldMap.INI` One section per region with `Country`, `Map`, `Click` and `Image`. Click bounds are in the original 512×512 content space. Migrated from the legacy WorldMap CFG. [Reader](../../internal/data/world/worldmap.go)
- `DungeonMiniMaps.INI` Map-specific X/Z information used to project coordinates onto dungeon minimaps. [Reader](../../internal/data/world/dungeon_minimap.go)
- `MapScreens.INI` Map ID to interface image assignments for loading screens.
- `Tip.INI` UTF-8 `[Tips]` key-value entries selected at random during loading.
- `Filter.INI`, `Vehicle/bones.ini` Chat filter and vehicle bone configuration, each with its own schema.

## CFG

![The original WorldMap.cfg showing a single region record](media/samples/cfg.png)

*Region 0 from the legacy WorldMap.cfg.*

The original WorldMap CFG has a `[WorldMap]` count, then numbered
sections with `Country`, `MapNum`, four `Click_` bounds and the two
`ImgPos_` coordinates in the 512×512 world-map image space. The runtime
uses the converted [INI](#ini). [Runtime data guide](../../docs/data-formats.md)

## TXT

![IDs and names read from sysmsg-uni.txt](media/samples/txt.png)

*UTF-16LE SysMsg rows for map names.*

- `sysmsg-uni.txt` UTF-16 resource strings keyed by numeric message ID. Map names use `11001 + MapID` for IDs 0–199.
- `world/<id>.txt` UTF-16 area captions keyed by the original WLD named-area record position. Leave gaps for records using bitmap captions.

A SysMsg row contains a decimal ID, whitespace and text, optionally surrounded by quotes. GX skips the optional UTF-16LE BOM and decodes the literal `\n` as a line break. [SysMsg reader](../../internal/data/text/sysmsg.go)

## JSON

![Map ID keys and minimap extents in the client JSON file](media/samples/client-json.png)

*Excerpt from the client minimap scale table.*

`interface/MiniMap/map-sizes.json` provides optional minimap scale metadata.
`fonts/fonts.json` maps fallback faces to coverage ranges. Local settings
such as video and sound, UI layout, revolver assignments, quick potions and
local actions use separate JSON files in GX's writable config directory.
They travel independently from the loose asset pack. [Minimap projection](../../internal/app/minimap_projection.go) · [User options](user-options.md) · [Native typography](native-typography.md)

[Example of GX-generated JSON](format-server.md#json).
