//go:build gx_bgfx && cgo && (windows || darwin || (linux && !x11 && !wayland))

package bgfxgpu

/*
#include <bgfx/c99/bgfx.h>
#include "views.h"
#include "fog.h"

static void gx_copy_water_background(bgfx_texture_handle_t src, bgfx_texture_handle_t dst,
                                     uint16_t x, uint16_t y, uint16_t copyWidth, uint16_t copyHeight) {
	bgfx_texture_region_t source = { .handle = src, .x = x, .y = y, .width = copyWidth, .height = copyHeight };
	bgfx_texture_region_t dest = { .handle = dst, .x = x, .y = y, .width = copyWidth, .height = copyHeight };
	bgfx_blit(GX_VIEW_WATER_COPY, &dest, &source);
}

static bgfx_uniform_handle_t gx_water_uniform(int i) {
	const char *names[] = { "s_waterFrame", "s_waterBackground", "s_waterNormalA",
		"s_waterNormalB", "s_waterReflection", "u_waterTint", "u_waterParams" };
	return bgfx_create_uniform(names[i], i < 5 ? BGFX_UNIFORM_TYPE_SAMPLER : BGFX_UNIFORM_TYPE_VEC4, 1);
}

static void gx_draw_water(bgfx_program_handle_t program, bgfx_vertex_buffer_handle_t vertices,
                          bgfx_index_buffer_handle_t indices, uint32_t count,
                          const bgfx_uniform_handle_t *uniforms, const bgfx_texture_handle_t *textures,
                          const float *model, const float *tint, const float *params, bool reversed,
                          const bgfx_uniform_handle_t *fogUniforms, const float *fog) {
	gx_set_fog(fogUniforms, fog, true, false);
	bgfx_set_transform(model, 1);
	for (uint8_t i = 0; i < 5; i++) {
		bgfx_set_texture(i, uniforms[i], textures[i], (i == 1 || i == 4) ? BGFX_SAMPLER_U_CLAMP | BGFX_SAMPLER_V_CLAMP : 0);
	}
	bgfx_set_uniform(uniforms[5], tint, 1);
	bgfx_set_uniform(uniforms[6], params, 1);
	bgfx_set_vertex_buffer(0, vertices, 0, UINT32_MAX);
	bgfx_set_index_buffer(indices, 0, count);
	bgfx_set_state(BGFX_STATE_WRITE_RGB | BGFX_STATE_WRITE_A | BGFX_STATE_MSAA |
		BGFX_STATE_BLEND_FUNC(BGFX_STATE_BLEND_SRC_ALPHA, BGFX_STATE_BLEND_INV_SRC_ALPHA) |
		(reversed ? BGFX_STATE_DEPTH_TEST_GEQUAL : BGFX_STATE_DEPTH_TEST_LEQUAL), 0);
	bgfx_submit(GX_VIEW_TRANSLUCENT, program, 0, BGFX_DISCARD_ALL);
}
*/
import "C"

import (
	"fmt"
	"math"

	"github.com/Spelunkern/Shaiya-GX/internal/render"
)

type waterPass struct {
	program  C.bgfx_program_handle_t
	uniforms [7]C.bgfx_uniform_handle_t
}

func newWaterPass(vs, fs []byte) (*waterPass, error) {
	program, err := createProgram(vs, fs)
	if err != nil {
		return nil, err
	}
	p := &waterPass{program: program}
	for i := range p.uniforms {
		p.uniforms[i] = C.gx_water_uniform(C.int(i))
		if p.uniforms[i].idx == invalidHandle {
			for _, uniform := range p.uniforms[:i] {
				C.bgfx_destroy_uniform(uniform)
			}
			C.bgfx_destroy_program(program)
			return nil, fmt.Errorf("could not create bgfx water uniforms")
		}
	}
	return p, nil
}

func (p *waterPass) close() {
	if p == nil {
		return
	}
	for _, uniform := range p.uniforms {
		C.bgfx_destroy_uniform(uniform)
	}
	C.bgfx_destroy_program(p.program)
}

func (d *Device) copyWaterBackground(region render.ScreenRegion) error {
	target := d.worldTarget
	w, h := target.Size()
	if bg := d.waterBackground; bg == nil || bg.width != w || bg.height != h {
		handle := C.bgfx_create_texture_2d(C.uint16_t(w), C.uint16_t(h), false, 1,
			C.BGFX_TEXTURE_FORMAT_RGBA8, C.BGFX_TEXTURE_BLIT_DST, nil, 0)
		bg, err := textureResult(handle, w, h)
		if err != nil {
			return err
		}
		d.waterBackground.Close()
		d.waterBackground = bg
	}
	// Include a one-pixel border for linear filtering of the displaced UV.
	region = region.Expand(1/float32(w), 1/float32(h))
	x, y, cw, ch := region.Pixels(int32(w), int32(h))
	if !bool(C.bgfx_get_caps().originBottomLeft) {
		y = int32(h) - y - ch
	}
	C.gx_copy_water_background(target.color.handle, d.waterBackground.handle,
		C.uint16_t(x), C.uint16_t(y), C.uint16_t(cw), C.uint16_t(ch))
	return nil
}

func (d *Device) bindWaterSurface(view, projection render.M4) {
	w, h := d.worldTarget.Size()
	C.bgfx_set_view_frame_buffer(C.GX_VIEW_TRANSLUCENT, d.worldTarget.handle)
	C.bgfx_set_view_rect(C.GX_VIEW_TRANSLUCENT, 0, 0, C.uint16_t(w), C.uint16_t(h), 0, 1)
	C.bgfx_set_view_clear(C.GX_VIEW_TRANSLUCENT, C.BGFX_CLEAR_NONE, 0, 1, 0)
	d.setCamera(C.GX_VIEW_TRANSLUCENT, view, projection, d.reverseDepth)
}

func (p *waterPass) draw(d *Device, w *FieldWater, frame *Texture, elapsed float64) {
	textures := [5]C.bgfx_texture_handle_t{frame.handle, frame.handle, w.normals[0].handle, w.normals[1].handle, frame.handle}
	model := render.Identity()
	tint := [4]C.float{C.float(w.tint[0]), C.float(w.tint[1]), C.float(w.tint[2]), C.float(w.tint[3])}
	params := [4]C.float{C.float(math.Mod(elapsed*1.5, 200.0/3)), C.float(w.definition.TileSize)}
	if bool(C.bgfx_get_caps().originBottomLeft) {
		params[2] = 1
	}
	if !d.waterTransmission {
		textures[1] = d.waterBackground.handle
	}
	if d.reflectionReady {
		textures[4] = d.waterReflection.color.handle
		params[3] = 1
		if d.waterTransmission {
			params[3] = -1
		}
	}
	C.gx_draw_water(p.program, w.mesh.vertices, w.mesh.indices, C.uint32_t(w.mesh.count), &p.uniforms[0], &textures[0],
		(*C.float)(&model[0]), &tint[0], &params[0], C.bool(d.reverseDepth), &d.fog[0], &d.fogValues[0])
}
