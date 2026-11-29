# Texture, audio, font and archive formats

[Format catalog](data-formats.md) · [Runtime data and import](../../docs/data-formats.md)

![GX gameplay with the minimap, interface icons and text shown over the 3D scene](../../gallery/2026-11-29-in-game.png)

*GX gameplay capture. The interface and minimap are PNG resources, text is rasterized from the font pack, and the world textures are loaded from their own materials.*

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
