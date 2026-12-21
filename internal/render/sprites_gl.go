package render

import (
	"fmt"
	"github.com/Spelunkern/Shaiya-GX/internal/render/gl"
	shaders "github.com/Spelunkern/Shaiya-GX/internal/render/glshaders"
	"slices"
	"strings"
	"unsafe"
)

const spriteVertexBytes = int(unsafe.Sizeof(spriteVertex{}))

func NewSprites(maxQuads int) (*Sprites, error) {
	vertexSource, fragmentSource := shaders.SpriteVertex, shaders.SpriteFragment
	if gl.Core33 {
		const version = "#version 450 core"
		const header = version + "\n#define GX_GL33_SPRITE"
		vertexSource = strings.Replace(vertexSource, version, header, 1)
		fragmentSource = strings.Replace(fragmentSource, version, header, 1)
	}
	p, err := Program("UI sprites", vertexSource, fragmentSource)
	if err != nil {
		return nil, err
	}
	s := &Sprites{prog: p, uScreen: gl.GetUniformLocation(p, gl.Str("screen\x00")), uPixelScale: gl.GetUniformLocation(p, gl.Str("pixelScale\x00")), cap: maxQuads, nameDepth: -1}
	s.uMasked = gl.GetUniformLocation(p, gl.Str("masked\x00"))
	s.uCircle = gl.GetUniformLocation(p, gl.Str("circle\x00"))
	s.uGrayscale = gl.GetUniformLocation(p, gl.Str("grayscale\x00"))
	gl.CreateBuffers(1, &s.vbo)
	gl.NamedBufferData(s.vbo, maxQuads*6*spriteVertexBytes, nil, gl.STREAM_DRAW)
	addGPUBytes(uint64(maxQuads * 6 * spriteVertexBytes))
	gl.CreateVertexArrays(1, &s.vao)
	gl.VertexArrayVertexBuffer(s.vao, 0, s.vbo, 0, int32(spriteVertexBytes))
	var vertex spriteVertex
	offsets := [4]uintptr{unsafe.Offsetof(vertex.Position), unsafe.Offsetof(vertex.UV), unsafe.Offsetof(vertex.Color), unsafe.Offsetof(vertex.Label)}
	for i, n := range []int32{2, 2, 4, 2} {
		gl.EnableVertexArrayAttrib(s.vao, uint32(i))
		gl.VertexArrayAttribFormat(s.vao, uint32(i), n, gl.FLOAT, false, uint32(offsets[i]))
		gl.VertexArrayAttribBinding(s.vao, uint32(i), 0)
	}
	if gl.Core33 {
		gl.EnableVertexArrayAttrib(s.vao, 4)
		gl.VertexArrayAttribIFormat(s.vao, 4, 1, gl.UNSIGNED_INT, uint32(unsafe.Offsetof(vertex.TextureSlot)))
		gl.VertexArrayAttribBinding(s.vao, 4, 0)
		// Units 1 and 2 belong to the portrait mask and world depth.
		for slot := range s.coreTextures {
			name := fmt.Sprintf("spriteTextures[%d]\x00", slot)
			gl.ProgramUniform1i(p, gl.GetUniformLocation(p, gl.Str(name)), int32(coreSpriteUnit(slot)))
		}
	}
	return s, nil
}

func (s *Sprites) DeleteGL() {
	if s == nil {
		return
	}

	if s.prog == 0 {
		return
	}
	s.ResetHoverDepth()
	s.depth.Delete()
	gl.DeleteVertexArrays(1, &s.vao)
	gl.DeleteBuffers(1, &s.vbo)
	gl.DeleteProgram(s.prog)
	removeGPUBytes(uint64(s.cap * 6 * spriteVertexBytes))
	*s = Sprites{}
}

func (s *Sprites) BeginGL(w, h int) {
	s.clipped = false

	gl.UseProgram(s.prog)
	gl.Uniform2f(s.uScreen, float32(w), float32(h))
	gl.Uniform1f(s.uPixelScale, float32(uiPixelScale))
	gl.BindVertexArray(s.vao)
	gl.Enable(gl.BLEND)
	gl.BlendFunc(gl.SRC_ALPHA, gl.ONE_MINUS_SRC_ALPHA)
	gl.Disable(gl.DEPTH_TEST)
}

func (s *Sprites) reserveGL(t *Texture, vertices int) uint32 {
	if gl.Core33 && s.prog != 0 && t != nil {
		if len(s.verts)+vertices > s.cap*6 || s.tex == nil && len(s.verts) != 0 {
			s.Flush()
		}
		slot := slices.Index(s.coreTextures[:s.coreTextureCount], t)
		if slot < 0 {
			if s.coreTextureCount == len(s.coreTextures) {
				s.Flush()
			}
			slot = s.coreTextureCount
			s.coreTextures[slot] = t
			s.coreTextureCount++
		}
		s.tex = t
		return uint32(slot)
	}
	if s.tex != t || len(s.verts)+vertices > s.cap*6 {
		s.Flush()
		s.tex = t
	}
	return 0
}

func (s *Sprites) setMaskGL(mode int32, mask *Texture) {

	gl.Uniform1i(s.uMasked, mode)
	if mask != nil {
		gl.BindTextureUnit(1, mask.ID)
	}
}

func coreSpriteUnit(slot int) uint32 {
	if slot == 0 {
		return 0
	}
	return uint32(slot + 2)
}

func (s *Sprites) FlushGL() {
	if len(s.verts) == 0 || s.tex == nil {
		s.verts = s.verts[:0]
		return
	}

	// Fresh storage per batch: the GPU may still be reading the previous one.
	gl.NamedBufferData(s.vbo, len(s.verts)*spriteVertexBytes, unsafe.Pointer(&s.verts[0]), gl.STREAM_DRAW)
	if gl.Core33 {
		var previous int32
		gl.GetIntegerv(gl.ACTIVE_TEXTURE, &previous)
		for slot, texture := range s.coreTextures[:s.coreTextureCount] {
			gl.ActiveTexture(gl.TEXTURE0 + coreSpriteUnit(slot))
			gl.BindTexture(gl.TEXTURE_2D, texture.ID)
		}
		gl.ActiveTexture(uint32(previous))
		clear(s.coreTextures[:s.coreTextureCount])
		s.coreTextureCount = 0
	} else {
		gl.BindTextureUnit(0, s.tex.ID)
	}
	gl.DrawArrays(gl.TRIANGLES, 0, int32(len(s.verts)))
	drawCalls++

	s.verts = s.verts[:0]
}

func (s *Sprites) AdditiveBlendGL(sourceAlpha bool) {
	s.Flush()

	source := uint32(gl.ONE)
	if sourceAlpha {
		source = gl.SRC_ALPHA
	}
	gl.BlendFunc(source, gl.ONE)
}

func (s *Sprites) AlphaBlendGL() {
	s.Flush()

	gl.BlendFunc(gl.SRC_ALPHA, gl.ONE_MINUS_SRC_ALPHA)
}

func (s *Sprites) setGrayscaleGL(enabled bool) {

	var mode int32
	if enabled {
		mode = 1
	}
	gl.ProgramUniform1i(s.prog, s.uGrayscale, mode)
}

func (s *Sprites) DrawAdditiveGL(texture *Texture, x, y, w, h, u0, v0, u1, v1 float32, tint [4]float32, useAlpha bool) {
	s.Flush()

	source := uint32(gl.ONE)
	if useAlpha {
		source = gl.SRC_ALPHA
	}
	gl.BlendFunc(source, gl.ONE)
	s.Draw(texture, x, y, w, h, u0, v0, u1, v1, tint)
	s.Flush()
	gl.BlendFunc(gl.SRC_ALPHA, gl.ONE_MINUS_SRC_ALPHA)
}

// spritesGL is the OpenGL state of a Sprites.
type spritesGL struct {
	prog             uint32
	vao              uint32
	vbo              uint32
	uScreen          int32
	uMasked          int32
	uPixelScale      int32
	uCircle          int32
	uGrayscale       int32
	depth            *Texture
	hoverDepth       hoverDepthReadback
	coreTextures     [8]*Texture
	coreTextureCount int
}
