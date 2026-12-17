# Model, animation and effect formats

[Format catalog](data-formats.md) · [Media formats](format-media.md)

![Monster model resolved and displayed in the GX Studio model viewer](https://raw.githubusercontent.com/Spelunkern/GX-Studio/df7d0c3d45fae3a0a299f3fbd2fa2de683485955/gallery/studio-monster-models.png)

*The Studio monster preview shows a rendered creature assembled from a MON entry and its mesh and texture references.*

The native model readers use little-endian fields. GX supports the legacy
and version 444 skinned 3DC layouts and the EP5 ANI layout. An EP6 animation starts with the
`ANI_V2` signature followed by the EP5 layout, which GX reads unchanged.

Fields are little-endian and packed. `list(T)` means `i32 count` followed
by that many records. `str` is an `i32` byte length followed by the
string bytes. `vec2` and `vec3` are 2 and 3 float32 values. `mat` is
16 float32 values in row-major order. Triangle indices are three uint16s.

[3DC](#3dc) · [ANI](#ani) · [MLT](#mlt) · [ALT](#alt) · [MON](#mon) · [ITM](#itm) · [PC](#pc) · [CTL](#ctl) · [Cloak DAT](#cloak-dat) · [EFT](#eft) · [3DE](#3de) · [SEFF](#seff)

## 3DC

![3DC: demf_Christmas_Mask.3DC with its material](media/samples/3dc.png)

*demf_Christmas_Mask.3DC with its material.*

Mesh skinning for characters, equipment and creatures. Cloth 3DC uses a dedicated vertex reader. [Mesh and animation readers](../../internal/data/model/model.go) · [Cloth reader](../../internal/data/model/cloak.go)

`i32 version, list(mat inverseBind), list(vertex), list(u16[3] triangle)`. The 40-byte vertex is `vec3 pos, f32 weight, u8[3] boneIDs, u8 skipped, vec3 normal, vec2 uv`. Version 444 uses 48 bytes per vertex and replaces the single implicit blend with three explicit float32 weights before the bone IDs. Cloth 3DC starts with a single uint32 zero in place of the version and matrix list. Its vertex skips 8 bytes after position.

## ANI

![ANI: demf_002_run.ANI displayed as a skeleton](media/samples/ani.png)

*demf_002_run.ANI displayed as a skeleton.*

Evaluates poses for actions such as idle, attacks, locomotion and death. [ANI reader](../../internal/data/model/model.go)

`u32 start, u32 end, u16 boneCount`, then one record per bone: `i32 parent, mat rest, list(u32 frame, f32[4] quaternion), list(u32 frame, vec3 translation)`. Playback uses 30 frames/s.

## MLT

![MLT: humf_upper.MLT record 6 resolved to mesh and texture](media/samples/mlt.png)

*humf_upper.MLT record 6 resolved to mesh and texture.*

Resolves a race/sex/equipment part into the model and material drawn by GX. [MLT reader](../../internal/data/model/model.go)

Three signature bytes (`MLT` or `ML2`), `list(str mesh), list(str texture), list(i32 meshIndex, i32 textureIndex, i32 alpha)`.

## ALT

![ALT: demf_action.alt entry 4 with its linked clip](media/samples/alt.png)

*demf_action.alt entry 4 with its linked clip.*

Supplies action names and transition metadata used by character animation. [ALT reader](../../internal/data/model/alt.go)

Three signature bytes (`AL3`), `list(str name, [u32 mode, u32 next, f32[4] metadata if name is nonempty])`.

## MON

![MON: Mob_Spdr_01 entry from monster.MON](media/samples/mon.png)

*Mob_Spdr_01 entry from monster.MON.*

Defines the presentation for mobs, NPCs and vehicles. Bone attachment indices address emitters in the monster EFT. [MON reader](../../internal/data/model/mon.go)

Three signature bytes (`MO2` or `MO4`), then `list(creature)`. Each creature is `str name, u8 unknown, str[9] animations, str[4] sounds, str[4 or 5] effects, list(str mesh, str texture), f32 height, list(i32 bone, i32 emitter)`. MO4 has five effect names.

## ITM

![ITM: 01.ITM record 5 with its linked weapon mesh](media/samples/itm.png)

*01.ITM record 5 with its linked weapon mesh.*

Resolves a weapon, shield or held item definition to the model and material. [ITM reader](../../internal/data/model/itm.go)

Three signature bytes (`ITM` or `IT2`), `list(str mesh), list(str texture), list(model)`. Base model is `i32 mesh, texture, glow, unknown1, format, unknown2`. Format 1 adds `u32 color, f32 rotation, f32 scale, i32 unknown3`. IT2 then adds 16 pairs of `i32 bone, vec3 position, f32[4] rotation`.

## PC

![PC: 1_demf.pc cloak configuration 0](media/samples/pc.png)

*1_demf.pc cloak configuration 0.*

A chest fit selects the table and the cloak model selects its record. Those pins attach the cloth mesh to the character. [Cloak reader](../../internal/data/model/cloak.go) · [Cape physics](cape-physics.md)

`list(u32 index, byte[128] bodyName), list(configuration), list(u32 index, byte[128] shoulderName)`. Each 524-byte configuration is `u32 body, texture, mode, shoulder, columnsMinus1, rowsMinus1, u32[4] emblem, u32 skipped, pin[20]`. A 24-byte pin is `u32 active, vertex, bone, vec3 offset`.

## CTL

![CTL: Texture references selected from CLOTH_TEXTHRE_DE.CTL](media/samples/ctl.png)

*Texture references selected from CLOTH_TEXTHRE_DE.CTL.*

Resolves the appearance for the selected cloak model. [Cloth texture reader](../../internal/data/model/cloak.go)

`list(byte[256] textureName)`.

## Cloak DAT

![Cloak DAT: Texture references selected from EmblemList.dat](media/samples/dat.png)

*Texture references selected from EmblemList.dat.*

Loads the emblem and its coloured background layers by one-based index. [Cloak emblem loader](../../internal/scene/cloak_emblem.go)

`list(byte[260] textureName)`.

## EFT

![EFT: DA_target_hellfire.EFT sequence 1](media/samples/eft.png)

*DA_target_hellfire.EFT sequence 1.*

Plays placed and combat effects. WLD placement IDs index sequences in the WLD-named library. MON attachments refer to emitters. Unknown fields retain source names. [EFT reader](../../internal/data/effect/eft.go)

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
```

EFT strings carry an i32 byte length and trailing NULs are stripped.
EFT counts are i32. A sequence record references the table of emitters
in the same file.

## 3DE

![3DE: 001.3de effect mesh](media/samples/3de.png)

*001.3de effect mesh.*

Supplies a shape or moving mesh for an EFT emitter. [3DE reader](../../internal/data/effect/mesh.go)

```text
3DE = str texture, list(vec3 position, i32 bone, vec2 uv),
      list(u16[3] triangle), i32 maxKeyframe, i32 frameCount,
      frameCount × (i32 key, vertexCount × (vec3 position, vec2 uv)),
      any trailing bytes outside the first object
```

## SEFF

![SEFF: Weapon.Seff recipe 29 at 1.25 seconds](media/samples/seff.png)

*Weapon.Seff recipe 29 at 1.25 seconds.*

Supplies the enchant visual on eligible equipment. [SEFF reader](../../internal/data/effect/seff.go) · [Weapon effects](weapon-effects.md)

```text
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
