# Texture, audio, font and archive formats

[Format catalog](data-formats.md) · [Runtime data and import](../../docs/data-formats.md)

![GX gameplay with the minimap, interface icons and text shown over the 3D scene](../../gallery/2026-11-29-in-game.png)

*GX gameplay capture. The interface and minimap are PNG resources, text is rasterized from the font pack, and the world textures are loaded from their own materials.*

## Isolated examples

<details><summary>PNG — Map 1 interface minimap</summary>

![PNG: Map 1 interface minimap](media/samples/png.png)

</details>

<details><summary>DDS — Watermill wood material</summary>

![DDS: Watermill wood material](media/samples/dds.png)

</details>

<details><summary>TGA — WaterBumps1.tga</summary>

![TGA: WaterBumps1.tga](media/samples/tga.png)

</details>

<details><summary>BMP — R1_Trade_L0.bmp dungeon lightmap</summary>

![BMP: R1_Trade_L0.bmp dungeon lightmap](media/samples/bmp.png)

</details>

<details><summary>JPEG — Legacy interface/loading.jpg decoded on a test card</summary>

![JPEG: Legacy interface/loading.jpg decoded on a test card](media/samples/jpg.png)

</details>

<details><summary>CUR — Original Cursor/01.cur magnified</summary>

![CUR: Original Cursor/01.cur magnified](media/samples/cur.png)

</details>

<details><summary>Ogg Vorbis — Waveform of GargatelBasic_Att1.ogg</summary>

![Ogg Vorbis: Waveform of GargatelBasic_Att1.ogg](media/samples/ogg.png)

</details>

<details><summary>WAV — Waveform of the original ch_levup001.wav</summary>

![WAV: Waveform of the original ch_levup001.wav](media/samples/wav.png)

</details>

<details><summary>TTF — Glyphs rasterized from the UI font</summary>

![TTF: Glyphs rasterized from the UI font](media/samples/ttf.png)

</details>

<details><summary>OTF — Glyphs rasterized from a fallback font</summary>

![OTF: Glyphs rasterized from a fallback font](media/samples/otf.png)

</details>

<details><summary>SAH — Index reference for two entries from the original archive</summary>

![SAH: Index reference for two entries from the original archive](media/samples/sah.png)

</details>

<details><summary>SAF — Payload ranges addressed by the matching SAH</summary>

![SAF: Payload ranges addressed by the matching SAH](media/samples/saf.png)

</details>

## Images and cursors

| Format | Data read | Where GX uses it |
|---|---|---|
| PNG | Image pixels and alpha. The optional private ancillary `gxMP` chunk stores authored mip levels as embedded PNG images. | Required for loose interface art, icons, cursors and minimaps. `_dds.png` names preserve distinct DDS-origin atlases. Also supported for world and sky textures. [PNG and mip reader](../../internal/data/image/png.go) |
| DDS | DDS texture header, level data and authored mipmaps. The supported paths include DXT1, DXT2/3, DXT4/5 and supported uncompressed 24/32-bit channel masks. | Compressed 3D material and effect textures, with old UI DDS converted to PNG during import. [DDS reader](../../internal/data/image/dds.go) |
| TGA | Supported raw or RLE TGA pixels, origin information and alpha | Legacy texture decoding for 3D resources and UI migration. [TGA reader](../../internal/data/image/tga.go) |
| BMP | Uncompressed BI_RGB, with an 8-bit palette or 24/32-bit pixels | Legacy textures and sky fallback when applicable. [BMP reader](../../internal/data/image/bmp.go) |
| JPEG | JPEG image decoded to texture pixels | Supported material and import image format. Interface resources are PNG in playable data. [JPEG reader](../../internal/data/image/jpeg.go) |
| CUR | Cursor icon directory, hotspot and image data | Import and verification utility. The seven active cursors are `Cursor/01.png`–`07.png`, with hotspot (0,0). [CUR reader](../../internal/data/image/cur.go) |

Guild emblem payloads have their own decoder. See the [emblem reader](../../internal/data/emblem/emblem.go) for the supported bitmap layouts.

## Audio

| Format | Data read | GX use |
|---|---|---|
| `.ogg` | Ogg container carrying Vorbis audio. Supported mono and stereo sources are converted to 44.1 kHz stereo PCM in the mixer. | The runtime format for music, WLD ambience, terrain footsteps, combat and UI sounds. WLD volume and reach come from placement data, separate from the audio bytes. |
| `.wav` | RIFF/WAVE PCM read by the import and validation tools | Original audio source. The importer produces Ogg Vorbis copies and retargets resource references. |

See the [Vorbis reader](../../internal/audio/ogg.go), [WAV reader](../../internal/audio/wav.go) and the [import guide](../../docs/data-formats.md). A visual example of where sounds are assigned appears on the [WLD page](format-world.md).

## Fonts

`fonts/ui.ttf` is the external UI face. The external font pack supplies
fallback faces under `fonts/unicode/` and a `fonts/fonts.json` coverage
manifest. Files are loaded on demand by coverage. The colour emoji face
is drawn in a separate raster layer, allowing chat tint to preserve emoji
colour. See the text and labels in the gameplay capture and [native typography](native-typography.md).

## Legacy data archives

SAH starts with the three-byte signature, int32 version, int32 file count
and a 40-byte reserved header area. The recursive directory index follows.
File entries identify byte ranges in the companion SAF, which carries
the payloads. The importer checks each range against the actual SAF size.
GX's migration tools read the pair and output loose resources. The game
starts from its indexed `data/` directory and performs case-insensitive
lookup there. [Archive reader](../../internal/data/archive/archive.go) · [Loose directory index](../../internal/data/archive/directory.go)

## Containers and fixed offsets

The following offsets are zero-based. Multibyte numbers are little-endian
unless the row specifies otherwise. See each reader above for bounds and
unsupported variants.

| Format | Relevant binary fields |
|---|---|
| PNG | Eight signature bytes. Each chunk is `be32 payloadLength, byte[4] chunkType, byte[payloadLength] payload, be32 CRC`. IHDR starts with big-endian width and height. See the GX extension below. |
| DDS | `DDS ` at 0, header size at 4, height at 12, width at 16, mip count at 28, pixel-format flags at 80, FourCC at 84, bit count at 88, masks at 92/96/100/104. The supported level payload starts at 128. Block levels use 8 bytes per 4×4 DXT1 block and 16 bytes for DXT2/3/4/5. |
| TGA | 18-byte header. ID length at 0, color-map mode at 1, image type at 2, width and height at 12/14, bits per pixel at 16, descriptor at 17. The decoder skips the ID; RLE packets carry a byte whose high bit selects run/repetition and whose low seven bits encode count minus one. |
| BMP | `BM` at 0, pixel offset at 10, DIB size at 14, signed width/height at 18/22, bits per pixel at 28, compression at 30. BI_RGB rows are padded to a four-byte stride. Negative height means top-down. |
| JPEG | JPEG SOI marker `FF D8`; variable-length marker segments use big-endian lengths where present. GX delegates entropy and image decoding to Go's JPEG decoder. |
| CUR | 6-byte header (reserved uint16, type uint16, count uint16), then 16-byte entries: four one-byte dimension/palette fields, two uint16 hotspot coordinates, uint32 data size and uint32 data offset. The image decoder uses the supported bitmap layouts and mask. |
| WAV | `RIFF`, uint32 container size, `WAVE`, then chunks of four-byte ID, uint32 size and data. The reader uses `fmt ` and `data`. Each odd-sized chunk has one padding byte. The format payload starts with uint16 encoding and channel count, uint32 sample rate and byte rate, then uint16 block alignment and bits/sample. GX supports PCM 8/16/24/32-bit and 32-bit float. |
| Ogg Vorbis | Ogg pages start with `OggS`, followed by version, header flags, 64-bit granule position, stream serial, page number, checksum, segment count and lacing values. The Vorbis packets carry codec identification, comments, setup and audio. GX delegates these container and codec layouts to its Vorbis dependency. |
| TTF and OTF | A big-endian SFNT header precedes a table directory. Each 16-byte entry names a four-byte table tag, checksum, offset and length. The runtime font stack loads the glyph and metrics tables from external faces. |

SAH's root directory is `str name, i32 fileCount, file[fileCount],
i32 subdirectoryCount, directory[subdirectoryCount]`. An entry is
`str name, i64 payloadOffset, u32 payloadLength, i32 version`. Strings
have an int32 byte count. A SAF read starts at that offset and consumes
exactly the requested length. There is no separate SAF directory in the
GX reader.

### GX PNG mip payload

The private `gxMP` chunk payload is `le32 levelCount`, followed by that
many `le32 pngByteLength, byte[pngByteLength] completePng` pairs.
Only additional mips are listed, in decreasing size order. Each dimension
halves from the previous level with a minimum of one. The count is 1–15.
The outer PNG chunk keeps standard big-endian framing and CRC. [Chunk parser and encoder](../../internal/data/image/png.go)
