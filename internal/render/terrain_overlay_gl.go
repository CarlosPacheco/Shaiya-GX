package render

import (
	"github.com/Spelunkern/Shaiya-GX/internal/render/gl"
	"unsafe"
)

const terrainLayerBlocksUnit = 15

// UploadTerrainLayerBlocks stores one unfiltered byte of layer bits per block.
func UploadTerrainLayerBlocks(side int, blocks []byte) *Texture {
	t := &Texture{W: side, H: side, bytes: uint64(len(blocks))}
	gl.CreateTextures(gl.TEXTURE_2D, 1, &t.ID)
	gl.TextureStorage2D(t.ID, 1, gl.R8UI, int32(side), int32(side))
	var alignment int32
	gl.GetIntegerv(gl.UNPACK_ALIGNMENT, &alignment)
	gl.PixelStorei(gl.UNPACK_ALIGNMENT, 1)
	gl.TextureSubImage2D(t.ID, 0, 0, 0, int32(side), int32(side), gl.RED_INTEGER, gl.UNSIGNED_BYTE, unsafe.Pointer(&blocks[0]))
	gl.PixelStorei(gl.UNPACK_ALIGNMENT, alignment)
	gl.TextureParameteri(t.ID, gl.TEXTURE_MIN_FILTER, gl.NEAREST)
	gl.TextureParameteri(t.ID, gl.TEXTURE_MAG_FILTER, gl.NEAREST)
	addGPUBytes(t.bytes)
	return t
}
