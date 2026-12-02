package render

import (
	"unsafe"

	"github.com/Spelunkern/Shaiya-GX/internal/render/gl"
)

// CaptureNameDepth copies the current frame's depth once before annotations,
// like Phoenix's classic overlay. No per-label CPU readback or raycasts.
func (s *Sprites) CaptureNameDepth(w, h int) {
	if s.backend != nil {
		if s.backendDepth != nil {
			s.backendDepth.CaptureNameDepth(w, h)
		}
		return
	}
	s.InvalidateNameDepth()
	if w <= 0 || h <= 0 {
		return
	}
	s.Flush()
	var depthFunc int32
	gl.GetIntegerv(gl.DEPTH_FUNC, &depthFunc)
	s.depthReversed = depthFunc == gl.GEQUAL
	reversed := int32(0)
	if s.depthReversed {
		reversed = 1
	}
	gl.UseProgram(s.prog)
	gl.Uniform1i(gl.GetUniformLocation(s.prog, gl.Str("reversedDepth\x00")), reversed)
	if s.depth == nil || s.depth.W != w || s.depth.H != h {
		s.ResetHoverDepth()
		s.deleteNameDepth()
		var id uint32
		gl.CreateTextures(gl.TEXTURE_2D, 1, &id)
		gl.TextureStorage2D(id, 1, gl.DEPTH_COMPONENT32F, int32(w), int32(h))
		gl.TextureParameteri(id, gl.TEXTURE_MIN_FILTER, gl.NEAREST)
		gl.TextureParameteri(id, gl.TEXTURE_MAG_FILTER, gl.NEAREST)
		bytes := uint64(w * h * 4)
		addGPUBytes(bytes)
		s.depth = &Texture{ID: id, W: w, H: h, bytes: bytes}

		gl.CreateFramebuffers(1, &s.depthFBO)
		gl.NamedFramebufferTexture(s.depthFBO, gl.DEPTH_ATTACHMENT, id, 0)
		var draw, read int32
		gl.GetIntegerv(gl.DRAW_FRAMEBUFFER_BINDING, &draw)
		gl.GetIntegerv(gl.READ_FRAMEBUFFER_BINDING, &read)
		gl.BindFramebuffer(gl.FRAMEBUFFER, s.depthFBO)
		gl.DrawBuffer(gl.NONE)
		gl.ReadBuffer(gl.NONE)
		gl.BindFramebuffer(gl.DRAW_FRAMEBUFFER, uint32(draw))
		gl.BindFramebuffer(gl.READ_FRAMEBUFFER, uint32(read))

	}
	gl.CopyTextureSubImage2D(s.depth.ID, 0, 0, 0, 0, 0, int32(w), int32(h))
	gl.BindTextureUnit(2, s.depth.ID)
	s.depthValid = true
	s.depthFrame++
}

// InvalidateNameDepth prevents clicks from using a previous frame when no
// depth copy was needed in the current one.
func (s *Sprites) InvalidateNameDepth() {
	if s != nil && s.backend != nil {
		if s.backendDepth != nil {
			s.backendDepth.InvalidateNameDepth()
		}
		return
	}
	if s != nil {
		s.depthValid, s.depthReadValid = false, false
	}
}

// NameDepth scopes depth-tested text; all ordinary HUD sprites stay in 2D.
func (s *Sprites) NameDepth(depth float32) {
	if s.backend != nil {
		if s.backendDepth != nil {
			s.backendDepth.NameDepth(depth)
		}
		return
	}
	s.nameDepth = depth
}

// NameVisibleAt samples one pixel only on a click, using the same depth and
// tolerance as the label shader. It avoids allowing clicks through walls.
func (s *Sprites) NameVisibleAt(x, y, width, height int, depth float32) bool {
	if s != nil && s.backend != nil {
		return s.backendDepth != nil && s.backendDepth.NameVisibleAt(x, y, width, height, depth)
	}
	if s == nil || !s.depthValid || s.depth == nil || s.depth.W != width || s.depth.H != height || x < 0 || y < 0 || x >= width || y >= height {
		return false
	}
	if !s.depthReadValid || s.depthReadX != x || s.depthReadY != y {
		var value float32
		s.readNameDepth(int32(x), int32(height-1-y), 1, 1, 4, gl.Ptr(&value))
		if s.depthReversed {
			value = 1 - value
		}
		s.depthReadValue = value
		s.depthReadX, s.depthReadY, s.depthReadValid = x, y, true
	}
	return s.depthReadValue+0.000001 >= depth
}

func (s *Sprites) readNameDepth(x, y, width, height, bytes int32, pixels unsafe.Pointer) {
	if s.depthFBO == 0 {
		gl.GetTextureSubImage(s.depth.ID, 0, x, y, 0, width, height, 1, gl.DEPTH_COMPONENT, gl.FLOAT, bytes, pixels)
		return
	}
	var previous int32
	gl.GetIntegerv(gl.READ_FRAMEBUFFER_BINDING, &previous)
	gl.BindFramebuffer(gl.READ_FRAMEBUFFER, s.depthFBO)
	gl.ReadPixels(x, y, width, height, gl.DEPTH_COMPONENT, gl.FLOAT, pixels)
	gl.BindFramebuffer(gl.READ_FRAMEBUFFER, uint32(previous))
}

func (s *Sprites) deleteNameDepth() {
	if s.depthFBO != 0 {
		gl.DeleteFramebuffers(1, &s.depthFBO)
		s.depthFBO = 0
	}
	s.depth.Delete()
	s.depth = nil
}
