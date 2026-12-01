# Teleport runes

Set item **Special** to **47** and **ReqVg** (Variant/Vg) to the **TypeID
of a type 2 gatekeeper** in `NpcQuest.SData`. Set both fields in the
client's `Item.SData` and in `PS_GameDefs_Items` in SQLite.

GX World looks up the gatekeeper definition in `data/game/NpcQuest.SData`.
Destination 1 is for Light and destination 2 is for Fury. Destination 3 is
unused by runes. A missing or empty faction slot refuses travel and preserves
the rune. A gatekeeper used only by runes can remain unplaced in the world.
Several items can reference the same gatekeeper.

| Item ID | Rune | Gatekeeper TypeID | Light map | Fury map |
| --- | --- | ---: | ---: | ---: |
| 100131 | Capital Recall Rune | 62 | 35 | 36 |
| 100132 | Bootleggery Recall Rune | 63 | 42 | 42 |
| 100133 | Arena Recall Rune | 64 | 40 | 40 |
| 100138 | Guild House Teleport Stone | 65 | 51 | 52 |
| 100169 | Legacy transport rune | 66 | 200 | 200 |

Map 200 is absent from the standard GX installation. Rune 100169 refuses
travel until that map is available or its gatekeeper destinations change.

Travel takes five seconds. World checks map access and consumes the rune when
it saves the transfer. A guild house destination opens or reuses the member's
private instance when the guild has purchased and enabled its house.

## Editing and upgrading data

Edit destination slots in the server's `NpcQuest.SData` and restart World.
Keep the client copy synchronized if the gatekeeper also appears in the world.
Change an item's ReqVg to make the rune use a different gatekeeper.

`TeleportRunes.ini` is a legacy migration input. To migrate an existing
installation with custom destinations, stage new data with:

```sh
go run ./cmd/preparetransport \
  -npc /path/to/server/data/game/NpcQuest.SData \
  -runes /path/to/legacy/TeleportRunes.ini \
  -items /path/to/client/data/Item/Item.SData \
  -out /path/to/new-staging-directory
```

The tool appends one gatekeeper per legacy row and prints the assigned IDs.
It writes a new `NpcQuest.SData`, an optional `Item.SData`, and
`item-definitions.sql`. Run it against the client NPC file separately to
preserve its localized strings, and verify that both runs assign the same IDs.
With the client and World stopped and backups in place, apply the SQL to the
server's SQLite database and install the staged files. The conversion sets
the stack limit for consumables, lapis and lapisias to 255 in both item
catalogs. Existing inventory and purchase bundle quantities are preserved.
