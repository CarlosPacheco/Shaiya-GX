package render

import "github.com/Spelunkern/Shaiya-GX/internal/render/gl"
import (
	"github.com/Spelunkern/Shaiya-GX/internal/render/vulkan"
)

// Sprites batches textured quads in pixel coordinates (origin top-left),
// the space the original UI is laid out in. Blending is the D3D9 UI state
// SRCALPHA / INVSRCALPHA.
type Sprites struct {
	clipRect                   [4]float32
	clipped                    bool
	nameDepth                  float32
	depthValid                 bool
	depthReversed              bool
	depthReadValid             bool
	depthReadX, depthReadY     int
	depthReadValue             float32
	depthFrame                 uint64
	verts                      []spriteVertex
	tex                        *Texture
	cap                        int
	vulkanFrame                *vulkan.Frame
	vulkanHoverPrevious        *vulkan.Frame
	vulkanHoverRequested       bool
	vulkanHoverX, vulkanHoverY int
	vulkanHoverLast            hoverMemory
	vulkanOptions              vulkan.SpriteOptions
	vulkanMask                 *Texture

	// OpenGL 3.3 state.
	dx11Hover func(int, int, int, int) (float32, bool)
	dx11QueueHover func(int, int) error
	dx11ResetHover func()
	dx11DepthAt func(int, int, int, int) (float32, bool)
	dx11Draw func([]spriteVertex, *Texture, *Texture, []*Texture, vulkan.SpriteOptions) error
	dx11Error error
	prog uint32
	vao uint32
	vbo uint32
	uScreen int32
	uMasked int32
	uPixelScale int32
	uCircle int32
	uGrayscale int32
	depth *Texture
	hoverDepth hoverDepthReadback
	coreTextures [8]*Texture
	coreTextureCount int
}

type spriteVertex = vulkan.SpriteVertex

// NewVulkanSprites uses GX's usual sprite batching with a Vulkan frame target.
// The caller owns the target and any textures sent to it.
func (s *Sprites) SetVulkanFrame(frame *vulkan.Frame) {
	if frame != s.vulkanFrame {
		s.vulkanHoverPrevious = s.vulkanFrame
	}
	s.vulkanFrame = frame
}

func NewVulkanSprites(maxQuads int, frame *vulkan.Frame) *Sprites {
	return &Sprites{cap: maxQuads, nameDepth: -1, vulkanFrame: frame}
}

func (s *Sprites) Delete() {
	if gl.Active() {
		s.DeleteGL()
		return
	}
	if s == nil {
		return
	}

	*s = Sprites{}
}

// Begin starts a frame of w x h pixels.
func (s *Sprites) Begin(w, h int) {
	if gl.Active() {
		s.BeginGL(w, h)
		return
	}
	s.clipped = false

	s.vulkanOptions = vulkan.SpriteOptions{Size: [2]float32{float32(w), float32(h)}, PixelScale: float32(uiPixelScale)}
	s.vulkanMask = nil
}

// Draw queues a quad at (x,y) of size (w,h) with texture rect (u0,v0)-(u1,v1).
func (s *Sprites) Draw(t *Texture, x, y, w, h, u0, v0, u1, v1 float32, rgba [4]float32) {
	s.draw(t, x, y, w, h, u0, v0, u1, v1, rgba, 0)
}

// DrawFlat draws a solid quad without interrupting the active texture batch.
func (s *Sprites) DrawFlat(fallback *Texture, x, y, w, h float32, rgba [4]float32) {
	t := s.tex
	if t == nil {
		t = fallback
	}
	s.draw(t, x, y, w, h, 0, 0, 1, 1, rgba, 1)
}

func (s *Sprites) draw(t *Texture, x, y, w, h, u0, v0, u1, v1 float32, rgba [4]float32, flat float32) {
	if s.clipped {
		left, top := max(x, s.clipRect[0]), max(y, s.clipRect[1])
		right, bottom := min(x+w, s.clipRect[2]), min(y+h, s.clipRect[3])
		if right <= left || bottom <= top {
			return
		}
		du, dv := u1-u0, v1-v0
		u0, u1 = u0+du*(left-x)/w, u0+du*(right-x)/w
		v0, v1 = v0+dv*(top-y)/h, v0+dv*(bottom-y)/h
		x, y, w, h = left, top, right-left, bottom-top
	}
	slot := s.reserve(t, 6)
	v := func(px, py, u, vv float32) {
		s.verts = append(s.verts, spriteVertex{
			Position: [2]float32{px, py}, UV: [2]float32{u, vv}, Color: rgba, Label: [2]float32{s.nameDepth, flat}, TextureSlot: slot,
		})
	}
	v(x, y, u0, v0)
	v(x+w, y, u1, v0)
	v(x+w, y+h, u1, v1)
	v(x, y, u0, v0)
	v(x+w, y+h, u1, v1)
	v(x, y+h, u0, v1)
}

func (s *Sprites) reserve(t *Texture, vertices int) uint32 {
	if gl.Active() {
		return s.reserveGL(t, vertices)
	}
	if s.tex != t || len(s.verts)+vertices > s.cap*6 {
		s.Flush()
		s.tex = t
	}
	return 0
}

// DrawImage draws a whole texture at its pixel size.
func (s *Sprites) DrawImage(t *Texture, x, y float32) {
	s.Draw(t, x, y, float32(t.W), float32(t.H), 0, 0, 1, 1, [4]float32{1, 1, 1, 1})
}

// DrawMasked draws a framebuffer snapshot through the original UI alpha mask.
func (s *Sprites) DrawMasked(t, mask *Texture, x, y float32) {
	s.Flush()
	s.setMask(1, mask)
	s.Draw(t, x, y, float32(mask.W), float32(mask.H), 0, 0, 1, 1, [4]float32{1, 1, 1, 1})
	s.Flush()
	s.setMask(0, nil)
}

// DrawPortrait uses Phoenix's final 55x53 ellipse; the offscreen snapshot
// remains square. The original 64px mask includes unrelated rim padding.
func (s *Sprites) DrawPortrait(t *Texture, x, y, w, h float32) {
	s.Flush()
	s.setMask(2, nil)
	s.Draw(t, x, y, w, h, 0, 0, 1, 1, [4]float32{1, 1, 1, 1})
	s.Flush()
	s.setMask(0, nil)
}

func (s *Sprites) setMask(mode int32, mask *Texture) {
	if gl.Active() {
		s.setMaskGL(mode, mask)
		return
	}
	s.vulkanOptions.MaskMode, s.vulkanMask = mode, mask
}

func (s *Sprites) Flush() {
	if gl.Active() {
		s.FlushGL()
		return
	}
	if len(s.verts) == 0 || s.tex == nil {
		s.verts = s.verts[:0]
		return
	}
	options := s.vulkanOptions
	options.Repeat = s.tex.repeat
	if s.vulkanFrame.Add(s.verts, s.tex.vulkan, s.vulkanMask.vulkanSprite(), options) {
		drawCalls++
	}
	s.verts = s.verts[:0]
}

// End flushes the remaining quads.
func (s *Sprites) End() { s.Flush() }

// AdditiveBlend scopes the native additive UI blend until AlphaBlend.
func (s *Sprites) AdditiveBlend(sourceAlpha bool) {
	if gl.Active() {
		s.AdditiveBlendGL(sourceAlpha)
		return
	}
	s.Flush()

	s.vulkanOptions.Blend = vulkan.SpriteAdd
	if sourceAlpha {
		s.vulkanOptions.Blend = vulkan.SpriteAddAlpha
	}
}

func (s *Sprites) AlphaBlend() {
	if gl.Active() {
		s.AlphaBlendGL()
		return
	}
	s.Flush()

	s.vulkanOptions.Blend = vulkan.SpriteAlpha
}

// DrawGrayscale scopes desaturation to this quad and restores color batching.
func (s *Sprites) DrawGrayscale(t *Texture, x, y, w, h, u0, v0, u1, v1 float32, rgba [4]float32) {
	s.Flush()
	s.setGrayscale(true)
	s.Draw(t, x, y, w, h, u0, v0, u1, v1, rgba)
	s.Flush()
	s.setGrayscale(false)
}

func (s *Sprites) setGrayscale(enabled bool) {
	if gl.Active() {
		s.setGrayscaleGL(enabled)
		return
	}
	s.vulkanOptions.Grayscale = enabled
}

// DrawAdditive draws an additive sprite between ordered alpha batches.
func (s *Sprites) DrawAdditive(texture *Texture, x, y, w, h, u0, v0, u1, v1 float32, tint [4]float32, useAlpha bool) {
	if gl.Active() {
		s.DrawAdditiveGL(texture, x, y, w, h, u0, v0, u1, v1, tint, useAlpha)
		return
	}
	s.Flush()

	s.vulkanOptions.Blend = vulkan.SpriteAdd
	if useAlpha {
		s.vulkanOptions.Blend = vulkan.SpriteAddAlpha
	}
	s.Draw(texture, x, y, w, h, u0, v0, u1, v1, tint)
	s.Flush()
	s.vulkanOptions.Blend = vulkan.SpriteAlpha
}
