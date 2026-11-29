# Model, animation and effect formats

[Format catalog](data-formats.md) · [Media formats](format-media.md)

![Monster model resolved and displayed in the GX Studio model viewer](https://raw.githubusercontent.com/Spelunkern/GX-Studio/df7d0c3d45fae3a0a299f3fbd2fa2de683485955/gallery/studio-monster-models.png)

*The Studio monster preview shows a rendered creature assembled from a MON entry and its mesh and texture references.*

## Character, creature and equipment formats

The native model readers use little-endian fields. GX supports the EP5
3DC and ANI layouts. The EP6 marker 444 in 3DC and `ANI_V2` in ANI are
identified and rejected by the corresponding readers.

| Format | Contents in the supported layout | How GX uses it |
|---|---|---|
| `.3dc` | Bind matrices, indexed triangles and skin vertices with position, weights, bone IDs, normal and UV | Mesh skinning for characters, equipment and creatures. Cloth 3DC uses a dedicated vertex reader. [Mesh and animation readers](../../internal/data/model/model.go) · [Cloth reader](../../internal/data/model/cloak.go) |
| `.ani` | uint32 start/end, uint16 bone count and bone tracks with parent index, rest matrix and timed quaternion/translation keys | Evaluates poses for actions such as idle, attacks, locomotion and death. [ANI reader](../../internal/data/model/model.go) |
| `.mlt` | MLT or ML2 signature, part mesh/texture name tables and records selecting meshes, textures and alpha behavior | Resolves a race/sex/equipment part into the model and material drawn by GX. [MLT reader](../../internal/data/model/model.go) |
| `.alt` | AL3 signature and indexed actions with a name, mode, next action and four metadata floats | Supplies action names and transition metadata used by character animation. [ALT reader](../../internal/data/model/alt.go) |
| `.mon` | MO2 or MO4 signature, creature names, nine animation references, four sound references, effect filenames, mesh/texture pairs, height and bone-to-effect pairs | Defines the presentation for mobs, NPCs and vehicles. Bone attachment indices address emitters in the monster EFT. [MON reader](../../internal/data/model/mon.go) |
| `.itm` | ITM or IT2 signature, indexed mesh and texture choices, glow and material fields, and bone transforms in IT2 | Resolves a weapon, shield or held item definition to the model and material. [ITM reader](../../internal/data/model/itm.go) |
| `.pc` | Cloak body names, model records, mode and pinned vertex/bone information | A chest fit selects the table and the cloak model selects its record. Those pins attach the cloth mesh to the character. [Cloak reader](../../internal/data/model/cloak.go) · [Cape physics](cape-physics.md) |
| `.ctl` | Cloak texture name table with fixed-size entries | Resolves the appearance for the selected cloak model. [Cloth texture reader](../../internal/data/model/cloak.go) |
| Cloak `.dat` | Filename lists in `EmblemList.dat`, `EmblemBack.dat` and `EmblemFront.dat` | Loads the emblem and its coloured background layers by one-based index. [Cloak emblem loader](../../internal/scene/cloak_emblem.go) |

![Equipment model and linked resources shown in GX Studio](https://raw.githubusercontent.com/Spelunkern/GX-Studio/df7d0c3d45fae3a0a299f3fbd2fa2de683485955/gallery/studio-equipment.png)

*Equipment preview in GX Studio. The visible model is the resolved result of the equipment record, mesh and texture.*

## Effects

| Format | Contents in file order or by block | How GX uses it |
|---|---|---|
| `.eft` | Three-byte EFT, EF2 or EF3 signature, mesh names, texture names, emitter records, then named sequences. Emitters contain blend and timing values, motion/orientation parameters, colour and opacity keys and texture indices. Sequence records reference emitters and time offsets. | Plays placed and combat effects. WLD placement IDs index sequences in the WLD-named library. MON attachments refer to emitters. Unknown fields retain source names. [EFT reader](../../internal/data/effect/eft.go) |
| `.3de` | Effect mesh data with vertices and UVs, indexed triangles and optional animated vertex frames in the supported layouts | Supplies a shape or moving mesh for an EFT emitter. [3DE reader](../../internal/data/effect/mesh.go) |
| `.seff` | Version 5–7, timestamp and indexed emitter lists with rate, blend, shape, lifetime, UTF-16 texture names and motion parameters | Supplies the enchant visual on eligible equipment. [SEFF reader](../../internal/data/effect/seff.go) · [Weapon effects](weapon-effects.md) |

![Shaiya GX login scene rendered with a floating island and atmospheric layers](media/login-world-effects.png)

*The login field in GX with visible effect layers around the island.*

```mermaid
flowchart LR
  W[WLD placement] --> S[EFT sequence]
  S --> E[EFT emitter and start offset]
  E --> M[3DE effect mesh and vertex frames]
  E --> T[Texture frames]
  A[MON bone attachment] --> E
```
