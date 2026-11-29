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

## Isolated examples

<details><summary>3DC — demf_Christmas_Mask.3DC with its material</summary>

![3DC: demf_Christmas_Mask.3DC with its material](media/samples/3dc.png)

</details>

<details><summary>ANI — demf_002_run.ANI displayed as a skeleton</summary>

![ANI: demf_002_run.ANI displayed as a skeleton](media/samples/ani.png)

</details>

<details><summary>MLT — humf_upper.MLT record 6 resolved to mesh and texture</summary>

![MLT: humf_upper.MLT record 6 resolved to mesh and texture](media/samples/mlt.png)

</details>

<details><summary>ALT — demf_action.alt entry 4 with its linked clip</summary>

![ALT: demf_action.alt entry 4 with its linked clip](media/samples/alt.png)

</details>

<details><summary>MON — Mob_Spdr_01 entry from monster.MON</summary>

![MON: Mob_Spdr_01 entry from monster.MON](media/samples/mon.png)

</details>

<details><summary>ITM — 01.ITM record 5 with its linked weapon mesh</summary>

![ITM: 01.ITM record 5 with its linked weapon mesh](media/samples/itm.png)

</details>

<details><summary>PC — 1_demf.pc cloak configuration 0</summary>

![PC: 1_demf.pc cloak configuration 0](media/samples/pc.png)

</details>

<details><summary>CTL — Texture references selected from CLOTH_TEXTHRE_DE.CTL</summary>

![CTL: Texture references selected from CLOTH_TEXTHRE_DE.CTL](media/samples/ctl.png)

</details>

<details><summary>Cloak DAT — Texture references selected from EmblemList.dat</summary>

![Cloak DAT: Texture references selected from EmblemList.dat](media/samples/dat.png)

</details>

<details><summary>EFT — DA_target_hellfire.EFT sequence 1</summary>

![EFT: DA_target_hellfire.EFT sequence 1](media/samples/eft.png)

</details>

<details><summary>3DE — 001.3de effect mesh</summary>

![3DE: 001.3de effect mesh](media/samples/3de.png)

</details>

<details><summary>SEFF — Weapon.Seff recipe 29 at 1.25 seconds</summary>

![SEFF: Weapon.Seff recipe 29 at 1.25 seconds](media/samples/seff.png)

</details>

## Model binary layouts

Fields are little-endian and packed. `list(T)` means `i32 count` followed
by that many records. `str` is an `i32` byte length followed by the
string bytes. `vec2` and `vec3` are 2 and 3 float32 values. `mat` is
16 float32 values in row-major order. Triangle indices are three uint16s.

| Format | Records in physical order |
|---|---|
| 3DC | `i32 version, list(mat inverseBind), list(vertex), list(u16[3] triangle)`. The 40-byte vertex is `vec3 pos, f32 weight, u8[3] boneIDs, u8 skipped, vec3 normal, vec2 uv`. Cloth 3DC starts with a single uint32 zero in place of the version and matrix list. Its vertex skips 8 bytes after position. |
| ANI | `u32 start, u32 end, u16 boneCount`, then one record per bone: `i32 parent, mat rest, list(u32 frame, f32[4] quaternion), list(u32 frame, vec3 translation)`. Playback uses 30 frames/s. |
| MLT | Three signature bytes (`MLT` or `ML2`), `list(str mesh), list(str texture), list(i32 meshIndex, i32 textureIndex, i32 alpha)`. |
| ALT | Three signature bytes (`AL3`), `list(str name, [u32 mode, u32 next, f32[4] metadata if name is nonempty])`. |
| MON | Three signature bytes (`MO2` or `MO4`), then `list(creature)`. Each creature is `str name, u8 unknown, str[9] animations, str[4] sounds, str[4 or 5] effects, list(str mesh, str texture), f32 height, list(i32 bone, i32 emitter)`. MO4 has five effect names. |
| ITM | Three signature bytes (`ITM` or `IT2`), `list(str mesh), list(str texture), list(model)`. Base model is `i32 mesh, texture, glow, unknown1, format, unknown2`. Format 1 adds `u32 color, f32 rotation, f32 scale, i32 unknown3`. IT2 then adds 16 pairs of `i32 bone, vec3 position, f32[4] rotation`. |
| PC | `list(u32 index, byte[128] bodyName), list(configuration), list(u32 index, byte[128] shoulderName)`. Each 524-byte configuration is `u32 body, texture, mode, shoulder, columnsMinus1, rowsMinus1, u32[4] emblem, u32 skipped, pin[20]`. A 24-byte pin is `u32 active, vertex, bone, vec3 offset`. |
| CTL | `list(byte[256] textureName)`. |
| Cloak DAT | `list(byte[260] textureName)`. |

## Effect binary layouts

EFT strings carry an i32 byte length and trailing NULs are stripped.
EFT counts are i32. A sequence record references the table of emitters
in the same file.

```text
EFT = byte[3] signature, list(str mesh), list(str texture),
      list(emitter), list(str name, list(i32 emitterIndex, f32 startTime))
emitter =
      str name
      i32 unknown01, unknown02, unknown03, loop, srcBlend,
          unknown06, dstBlend, unknown08, mesh, unknown10
      f32 frameDelay, unknown12, unknown13, unknown14, initialDelay,
          unknown16, unknown17, unknown18
      vec3 offsetFrame, trembling, position, spread1, spread2
      i32 baseAxis, unknown20, unknown21
      vec3 unknownVector
      f32 rotationMin, i32 rotationRandom, i32 rotationEnabled,
      f32 rotationMax, i32 rotationAxis
      [f32[2] unknown if signature == EF3]
      list(f32[4] RGBA, f32 time)
      list(f32 opacity, f32 time)
      list(f32 unknown1, f32 unknown2, f32 time)
      i32[4] unknown, list(i32 textureIndex)

3DE = str texture, list(vec3 position, i32 bone, vec2 uv),
      list(u16[3] triangle), i32 maxKeyframe, i32 frameCount,
      frameCount × (i32 key, vertexCount × (vec3 position, vec2 uv)),
      any trailing bytes outside the first object

SEFF = i32 version, u16[6] timestamp, list(i32 recipeID, list(layer))
layer =
      u32 rate, f32 speed, u32 blend, u32 shape, u32 lifetimeMs, f32 alpha
      i32 nameUnits, u16[nameUnits] UTF-16LE textureName
      u8[3] RGB, vec3 origin, f32 extent, f32 halfSize, u8 local
      f32 orbitSpeed, f32 sizeRandomness, f32 verticalSpeed
      [i32 reserved if version > 5]
```

The effect readers handle `EFT`, `EF2`, `EF3` and SEFF versions 5–7.
Unknown fields are shown at their read positions, including the two
EF3-only floats and SEFF's version-dependent final word.
