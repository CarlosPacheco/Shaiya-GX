//go:build gx_bgfx && cgo && (windows || darwin || (linux && !x11 && !wayland))

package bgfxgpu

/*
#include <bgfx/c99/bgfx.h>
#include "views.h"

static void gx_set_target(bgfx_view_id_t view, bgfx_frame_buffer_handle_t target, uint16_t width, uint16_t height, uint32_t clear, float depth) {
	bgfx_set_view_frame_buffer(view, target);
	bgfx_set_view_rect(view, 0, 0, width, height, 0, 1);
	bgfx_set_view_clear(view, BGFX_CLEAR_COLOR | BGFX_CLEAR_DEPTH, clear, depth, 0);
}
*/
import "C"

import (
	"fmt"

	"github.com/Spelunkern/Shaiya-GX/internal/render"
)

// RenderTarget owns the sampleable color and depth images of an offscreen pass.
type RenderTarget struct {
	handle       C.bgfx_frame_buffer_handle_t
	color        Texture
	depth        C.bgfx_texture_handle_t
	reverseDepth bool
}

func (d *Device) NewRenderTarget(w, h int) (*RenderTarget, error) {
	return d.newRenderTarget(w, h, C.BGFX_TEXTURE_RT)
}

// SceneMSAASamples returns the counts supported by both scene attachments.
func (d *Device) SceneMSAASamples() []int {
	caps := C.bgfx_get_caps()
	formats := caps.formats[C.BGFX_TEXTURE_FORMAT_RGBA8] & caps.formats[d.depthFormat]
	var counts []int
	for i, count := range [...]int{2, 4, 8, 16} {
		if formats&(C.BGFX_CAPS_FORMAT_TEXTURE_FRAMEBUFFER_MSAA_X2<<i) != 0 {
			counts = append(counts, count)
		}
	}
	return counts
}

// NewSceneTarget allocates a scene framebuffer with sampleable resolved color and depth.
func (d *Device) NewSceneTarget(w, h, count int) (*RenderTarget, error) {
	switch count {
	case 0:
		return d.NewRenderTarget(w, h)
	case 2:
		return d.newRenderTarget(w, h, C.BGFX_TEXTURE_RT_MSAA_X2)
	case 4:
		return d.newRenderTarget(w, h, C.BGFX_TEXTURE_RT_MSAA_X4)
	case 8:
		return d.newRenderTarget(w, h, C.BGFX_TEXTURE_RT_MSAA_X8)
	case 16:
		return d.newRenderTarget(w, h, C.BGFX_TEXTURE_RT_MSAA_X16)
	default:
		return nil, fmt.Errorf("invalid bgfx scene sample count %d", count)
	}
}

// NewPortraitTarget matches the canonical snapshot resolution and MSAA.
func (d *Device) NewPortraitTarget() (*RenderTarget, error) {
	return d.newRenderTarget(384, 384, C.BGFX_TEXTURE_RT_MSAA_X4)
}

func (d *Device) newRenderTarget(w, h int, samples C.uint64_t) (*RenderTarget, error) {
	caps := C.bgfx_get_caps()
	if !validTextureDimensions(w, h, int(caps.limits.maxTextureSize)) {
		return nil, fmt.Errorf("invalid bgfx render target size %dx%d", w, h)
	}
	flags := samples | C.BGFX_SAMPLER_U_CLAMP | C.BGFX_SAMPLER_V_CLAMP
	color := C.bgfx_create_texture_2d(C.uint16_t(w), C.uint16_t(h), false, 1, C.BGFX_TEXTURE_FORMAT_RGBA8, flags, nil, 0)
	if color.idx == invalidHandle {
		return nil, fmt.Errorf("bgfx could not allocate render target color")
	}
	depth := C.bgfx_create_texture_2d(C.uint16_t(w), C.uint16_t(h), false, 1, d.depthFormat, flags, nil, 0)
	if depth.idx == invalidHandle {
		C.bgfx_destroy_texture(color)
		return nil, fmt.Errorf("bgfx could not allocate render target depth")
	}
	attachments := [2]C.bgfx_texture_handle_t{color, depth}
	handle := C.bgfx_create_frame_buffer_from_handles(2, &attachments[0], false)
	if handle.idx == invalidHandle {
		C.bgfx_destroy_texture(depth)
		C.bgfx_destroy_texture(color)
		return nil, fmt.Errorf("bgfx could not allocate framebuffer")
	}
	return &RenderTarget{handle: handle, depth: depth, color: Texture{handle: color, width: w, height: h}}, nil
}

func (t *RenderTarget) Close() {
	if t == nil || t.color.width == 0 || t.handle.idx == invalidHandle {
		return
	}
	C.bgfx_destroy_frame_buffer(t.handle)
	C.bgfx_destroy_texture(t.depth)
	t.color.Close()
	t.handle.idx = invalidHandle
}

func (t *RenderTarget) Size() (width, height int) {
	if t == nil {
		return 0, 0
	}
	return t.color.width, t.color.height
}

// BindWorldTarget redirects the current frame's world view to an offscreen target.
func (d *Device) BindWorldTarget(t *RenderTarget, clear uint32) {
	d.worldTarget = t
	t.reverseDepth = d.reverseDepth
	t.bind(C.GX_VIEW_WORLD, clear, d.clearDepth())
}

func (t *RenderTarget) bind(view C.bgfx_view_id_t, clear uint32, depth C.float) {
	C.gx_set_target(view, t.handle, C.uint16_t(t.color.width), C.uint16_t(t.color.height), C.uint32_t(clear), depth)
}

// DrawTarget submits the color attachment to the backbuffer UI view.
func (s *Sprites) DrawTarget(t *RenderTarget, x, y, width, height float32) error {
	return s.drawTarget(t, x, y, width, height, spriteOpaque)
}

func (s *Sprites) drawTarget(t *RenderTarget, x, y, width, height float32, blend spriteBlend) error {
	v0, v1 := float32(0), float32(1)
	if bool(C.bgfx_get_caps().originBottomLeft) {
		v0, v1 = 1, 0
	}
	return s.draw(&t.color, x, y, width, height, 0, v0, 1, v1, [4]float32{1, 1, 1, 1}, blend)
}

// SnapshotTexture transfers ownership of an offscreen target to an App texture.
func (t *RenderTarget) SnapshotTexture() *render.Texture {
	w, h := t.Size()
	return render.NewExternalTexture(w, h, t)
}

func snapshotTexture(texture *render.Texture) (*Texture, bool) {
	if texture != nil {
		switch resource := texture.Resource().(type) {
		case *Texture:
			return resource, true
		case *RenderTarget:
			return &resource.color, true
		}
	}
	return nil, false
}
