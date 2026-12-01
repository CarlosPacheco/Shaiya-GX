package render

import (
	"unsafe"

	"github.com/Spelunkern/Shaiya-GX/internal/render/gl"
)

// The effect shader addresses rows with a shift of ten bits.
const effectTextureWidth = 1 << 10
const effectTexelSize = 4 * 4

type effectTexels struct {
	id   uint32
	rows int
}

func effectTexelRows(texels int) int {
	return (texels + effectTextureWidth - 1) / effectTextureWidth
}

// upload stores complete rows and a partial last row without padding the
// caller's data. Some 3.3 contexts fail to sample the equivalent buffer texture.
func (t *effectTexels) upload(texels int, data unsafe.Pointer) {
	if t.id == 0 {
		gl.GenTextures(1, &t.id)
		gl.BindTexture(gl.TEXTURE_2D, t.id)
		gl.TexParameteri(gl.TEXTURE_2D, gl.TEXTURE_MIN_FILTER, gl.NEAREST)
		gl.TexParameteri(gl.TEXTURE_2D, gl.TEXTURE_MAG_FILTER, gl.NEAREST)
	} else {
		gl.BindTexture(gl.TEXTURE_2D, t.id)
	}
	rows := effectTexelRows(texels)
	if rows > t.rows {
		gl.TexImage2D(gl.TEXTURE_2D, 0, gl.RGBA32F, effectTextureWidth, int32(rows), 0, gl.RGBA, gl.FLOAT, nil)
		removeGPUBytes(uint64(t.rows * effectTextureWidth * effectTexelSize))
		addGPUBytes(uint64(rows * effectTextureWidth * effectTexelSize))
		t.rows = rows
	}
	full, tail := texels/effectTextureWidth, texels%effectTextureWidth
	if full != 0 {
		gl.TexSubImage2D(gl.TEXTURE_2D, 0, 0, 0, effectTextureWidth, int32(full), gl.RGBA, gl.FLOAT, data)
	}
	if tail != 0 {
		gl.TexSubImage2D(gl.TEXTURE_2D, 0, 0, int32(full), int32(tail), 1, gl.RGBA, gl.FLOAT,
			unsafe.Add(data, full*effectTextureWidth*effectTexelSize))
	}
}

func (t *effectTexels) delete() {
	if t.id != 0 {
		gl.DeleteTextures(1, &t.id)
		removeGPUBytes(uint64(t.rows * effectTextureWidth * effectTexelSize))
	}
	*t = effectTexels{}
}
