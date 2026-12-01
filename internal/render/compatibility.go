package render

import "github.com/Spelunkern/Shaiya-GX/internal/render/gl"

func bindBufferTexture(unit, format, buffer uint32, texture *uint32) {
	gl.ActiveTexture(gl.TEXTURE0 + unit)
	if *texture == 0 {
		gl.GenTextures(1, texture)
		gl.BindTexture(gl.TEXTURE_BUFFER, *texture)
		gl.TexBuffer(gl.TEXTURE_BUFFER, format, buffer)
	} else {
		gl.BindTexture(gl.TEXTURE_BUFFER, *texture)
	}
}
