//go:build gx_bgfx && cgo && (windows || darwin || (linux && !x11 && !wayland))

package bgfxgpu

/*
#include <bgfx/c99/bgfx.h>
#include "views.h"

static bgfx_uniform_handle_t gx_sprite_sampler(bool depth) {
	return bgfx_create_uniform(depth ? "s_worldDepth" : "s_tex", BGFX_UNIFORM_TYPE_SAMPLER, 1);
}

static bgfx_uniform_handle_t gx_sprite_depth_settings(void) {
	return bgfx_create_uniform("u_depthSettings", BGFX_UNIFORM_TYPE_VEC4, 1);
}

static void gx_sprite_layout(bgfx_vertex_layout_t *layout) {
	bgfx_vertex_layout_begin(layout, bgfx_get_renderer_type());
	bgfx_vertex_layout_add(layout, BGFX_ATTRIB_POSITION, 2, BGFX_ATTRIB_TYPE_FLOAT, false, false);
	bgfx_vertex_layout_add(layout, BGFX_ATTRIB_TEXCOORD0, 2, BGFX_ATTRIB_TYPE_FLOAT, false, false);
	bgfx_vertex_layout_add(layout, BGFX_ATTRIB_COLOR0, 4, BGFX_ATTRIB_TYPE_FLOAT, false, false);
	bgfx_vertex_layout_add(layout, BGFX_ATTRIB_TEXCOORD1, 1, BGFX_ATTRIB_TYPE_FLOAT, false, false);
	bgfx_vertex_layout_end(layout);
}

typedef enum gx_sprite_blend {
	GX_SPRITE_ALPHA,
	GX_SPRITE_OPAQUE,
	GX_SPRITE_PREMULTIPLIED,
	GX_SPRITE_ADDITIVE,
 GX_SPRITE_ADDITIVE_RGB
} gx_sprite_blend;

static void gx_sprite_submit(bgfx_program_handle_t program, bgfx_uniform_handle_t sampler,
                             bgfx_texture_handle_t texture, bgfx_uniform_handle_t depthSampler,
                             bgfx_texture_handle_t depth, bgfx_uniform_handle_t depthSettings,
                             const float *settings, bgfx_transient_vertex_buffer_t *buffer,
                             uint32_t count, gx_sprite_blend blend) {
	bgfx_set_texture(0, sampler, texture, UINT32_MAX);
	bgfx_set_texture(1, depthSampler, depth, BGFX_SAMPLER_U_CLAMP | BGFX_SAMPLER_V_CLAMP |
		(settings[2] > 0.5f ? 0 : BGFX_SAMPLER_MIN_POINT | BGFX_SAMPLER_MAG_POINT));
	bgfx_set_uniform(depthSettings, settings, 1);
	bgfx_set_transient_vertex_buffer(0, buffer, 0, count);
	uint64_t state = BGFX_STATE_WRITE_RGB | BGFX_STATE_WRITE_A;
	if (blend == GX_SPRITE_ADDITIVE_RGB) {
		state |= BGFX_STATE_BLEND_FUNC(BGFX_STATE_BLEND_ONE, BGFX_STATE_BLEND_ONE);
	} else if (blend == GX_SPRITE_PREMULTIPLIED) {
		state |= BGFX_STATE_BLEND_FUNC(BGFX_STATE_BLEND_ONE, BGFX_STATE_BLEND_INV_SRC_ALPHA);
	} else if (blend != GX_SPRITE_OPAQUE) {
		state |= BGFX_STATE_BLEND_FUNC(BGFX_STATE_BLEND_SRC_ALPHA,
			blend == GX_SPRITE_ADDITIVE ? BGFX_STATE_BLEND_ONE : BGFX_STATE_BLEND_INV_SRC_ALPHA);
	}
	bgfx_set_state(state, 0);
	bgfx_submit(GX_VIEW_UI, program, 0, BGFX_DISCARD_ALL);
}
*/
import "C"

import (
	"fmt"
	"math"
	"unsafe"

	"github.com/Spelunkern/Shaiya-GX/internal/render"
)

const invalidHandle = math.MaxUint16
const maxBatchVertices = 8192 * 6

type spriteBlend uint8

const (
	spriteAlpha         spriteBlend = C.GX_SPRITE_ALPHA
	spriteOpaque        spriteBlend = C.GX_SPRITE_OPAQUE
	spritePremultiplied spriteBlend = C.GX_SPRITE_PREMULTIPLIED
	spriteAdditive      spriteBlend = C.GX_SPRITE_ADDITIVE
	spriteAdditiveRGB   spriteBlend = C.GX_SPRITE_ADDITIVE_RGB
)

type Sprites struct {
	program                     C.bgfx_program_handle_t
	sampler                     C.bgfx_uniform_handle_t
	depthSampler, depthSettings C.bgfx_uniform_handle_t
	depthTarget                 *RenderTarget
	mask                        *Texture
	portrait                    bool
	labelDepth                  float32
	grayscale                   bool
	layout                      C.bgfx_vertex_layout_t
	texture                     *Texture
	vertices                    []spriteVertex
	clip                        render.QuadClip
	blend                       spriteBlend
}

func (d *Device) NewSprites(vertex, fragment []byte) (*Sprites, error) {
	program, err := createProgram(vertex, fragment)
	if err != nil {
		return nil, err
	}
	sprites := &Sprites{program: program, labelDepth: -1,
		sampler: C.gx_sprite_sampler(false), depthSampler: C.gx_sprite_sampler(true),
		depthSettings: C.gx_sprite_depth_settings()}
	if sprites.sampler.idx == invalidHandle || sprites.depthSampler.idx == invalidHandle || sprites.depthSettings.idx == invalidHandle {
		sprites.Close()
		return nil, fmt.Errorf("bgfx could not create sprite uniforms")
	}
	C.gx_sprite_layout(&sprites.layout)
	return sprites, nil
}

func createProgram(vertex, fragment []byte) (C.bgfx_program_handle_t, error) {
	vs, err := createShader(vertex)
	if err != nil {
		return C.bgfx_program_handle_t{idx: invalidHandle}, fmt.Errorf("vertex shader: %w", err)
	}
	defer C.bgfx_destroy_shader(vs)
	fs, err := createShader(fragment)
	if err != nil {
		return C.bgfx_program_handle_t{idx: invalidHandle}, fmt.Errorf("fragment shader: %w", err)
	}
	defer C.bgfx_destroy_shader(fs)
	program := C.bgfx_create_program(vs, fs, false)
	if program.idx == invalidHandle {
		return C.bgfx_program_handle_t{idx: invalidHandle}, fmt.Errorf("bgfx could not link shaders")
	}
	return program, nil
}

func createShader(binary []byte) (C.bgfx_shader_handle_t, error) {
	if len(binary) < 4 || uint64(len(binary)) > math.MaxUint32 {
		return C.bgfx_shader_handle_t{idx: invalidHandle}, fmt.Errorf("invalid shader binary size")
	}
	handle := C.bgfx_create_shader(copyToBGFX(binary))
	if handle.idx == invalidHandle {
		return handle, fmt.Errorf("bgfx rejected shader binary")
	}
	return handle, nil
}

func copyToBGFX(data []byte) *C.bgfx_memory_t {
	return C.bgfx_copy(unsafe.Pointer(unsafe.SliceData(data)), C.uint32_t(len(data)))
}

func (s *Sprites) Close() {
	if s != nil && s.program.idx != invalidHandle {
		for _, uniform := range [...]C.bgfx_uniform_handle_t{s.sampler, s.depthSampler, s.depthSettings} {
			if uniform.idx != invalidHandle {
				C.bgfx_destroy_uniform(uniform)
			}
		}
		C.bgfx_destroy_program(s.program)
		s.program.idx = invalidHandle
	}
}

type spriteVertex struct {
	x, y, u, v float32
	color      [4]float32
	depth      float32
}

// SetNameDepth scopes subsequent sprites to the world target's sampled
// depth. A nil target disables the test. Depth uses GX's forward convention.
func (s *Sprites) SetNameDepth(target *RenderTarget, depth float32) error {
	if target != s.depthTarget {
		if err := s.Flush(); err != nil {
			return err
		}
		s.depthTarget = target
	}
	if target == nil {
		depth = -1
	}
	s.labelDepth = depth
	return nil
}

func (s *Sprites) drawSnapshot(texture, mask *Texture, x, y, w, h float32) error {
	if err := s.Flush(); err != nil {
		return err
	}
	s.mask, s.portrait = mask, mask == nil
	defer func() { s.mask, s.portrait = nil, false }()
	if err := s.Draw(texture, x, y, w, h, 0, 0, 1, 1, [4]float32{1, 1, 1, 1}); err != nil {
		return err
	}
	return s.Flush()
}

// Draw queues a textured rectangle in top-left framebuffer coordinates.
func (s *Sprites) Draw(texture *Texture, x, y, width, height, u0, v0, u1, v1 float32, tint [4]float32) error {
	return s.draw(texture, x, y, width, height, u0, v0, u1, v1, tint, spriteAlpha)
}

func (s *Sprites) draw(texture *Texture, x, y, width, height, u0, v0, u1, v1 float32, tint [4]float32, blend spriteBlend) error {
	if texture == nil || texture.width == 0 || texture.handle.idx == invalidHandle {
		return fmt.Errorf("invalid bgfx sprite texture")
	}
	x, y, width, height, u0, v0, u1, v1, visible := s.clip.Apply(x, y, width, height, u0, v0, u1, v1)
	if !visible {
		return nil
	}
	if texture != s.texture || blend != s.blend || len(s.vertices)+6 > maxBatchVertices {
		if err := s.Flush(); err != nil {
			return err
		}
		s.texture, s.blend = texture, blend
	}
	right, bottom := x+width, y+height
	topLeft := spriteVertex{x, y, u0, v0, tint, s.labelDepth}
	topRight := spriteVertex{right, y, u1, v0, tint, s.labelDepth}
	bottomLeft := spriteVertex{x, bottom, u0, v1, tint, s.labelDepth}
	bottomRight := spriteVertex{right, bottom, u1, v1, tint, s.labelDepth}
	s.vertices = append(s.vertices, topLeft, topRight, bottomRight, topLeft, bottomRight, bottomLeft)
	return nil
}

// Flush must run before presenting. Texture changes also flush to preserve blend order.
func (s *Sprites) Flush() error {
	if len(s.vertices) == 0 {
		return nil
	}
	count := C.uint32_t(len(s.vertices))
	if C.bgfx_get_avail_transient_vertex_buffer(count, &s.layout) < count {
		return fmt.Errorf("bgfx transient sprite buffer is full")
	}
	var buffer C.bgfx_transient_vertex_buffer_t
	C.bgfx_alloc_transient_vertex_buffer(&buffer, count, &s.layout)
	copy(unsafe.Slice((*spriteVertex)(unsafe.Pointer(buffer.data)), len(s.vertices)), s.vertices)
	depth := s.texture.handle
	var settings [4]C.float
	if t := s.depthTarget; t != nil {
		depth = t.depth
		if bool(C.bgfx_get_caps().originBottomLeft) {
			settings[0] = 1
		}
		if t.reverseDepth {
			settings[1] = 1
		}
	}
	if s.mask != nil || s.portrait {
		if s.mask != nil {
			depth, settings[2] = s.mask.handle, 1
		} else {
			depth, settings[2] = s.texture.handle, 2
		}
		if bool(C.bgfx_get_caps().originBottomLeft) {
			settings[0] = 1
		}
	}
	if s.grayscale {
		settings[3] = 1
	}
	C.gx_sprite_submit(s.program, s.sampler, s.texture.handle, s.depthSampler, depth, s.depthSettings,
		&settings[0], &buffer, count, C.gx_sprite_blend(s.blend))
	s.vertices = s.vertices[:0]
	return nil
}
