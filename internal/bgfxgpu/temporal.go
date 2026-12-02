//go:build gx_bgfx && cgo && (windows || darwin || (linux && !x11 && !wayland))

package bgfxgpu

/*
#include <bgfx/c99/bgfx.h>
#include "views.h"

static bgfx_uniform_handle_t gx_temporal_uniform(int i) {
	const char *names[] = { "s_temporalColor", "s_temporalDepth", "s_historyColor",
		"s_historyDepth", "u_reprojection", "u_temporal", "u_temporalJitter" };
	return bgfx_create_uniform(names[i], i < 4 ? BGFX_UNIFORM_TYPE_SAMPLER :
		(i == 4 ? BGFX_UNIFORM_TYPE_MAT4 : BGFX_UNIFORM_TYPE_VEC4), 1);
}

static void gx_temporal_draw(bgfx_frame_buffer_handle_t target, uint16_t w, uint16_t h,
	bgfx_program_handle_t program, const bgfx_uniform_handle_t *uniforms,
	const bgfx_texture_handle_t *textures, const float *reprojection, const float *params, const float *jitter) {
	bgfx_set_view_frame_buffer(GX_VIEW_TEMPORAL, target);
	bgfx_set_view_rect(GX_VIEW_TEMPORAL, 0, 0, w, h, 0, 1);
	bgfx_set_view_clear(GX_VIEW_TEMPORAL, BGFX_CLEAR_NONE, 0, 1, 0);
	for (uint8_t i = 0; i < 4; ++i) {
		uint32_t flags = BGFX_SAMPLER_U_CLAMP | BGFX_SAMPLER_V_CLAMP;
		if (i & 1) flags |= BGFX_SAMPLER_MIN_POINT | BGFX_SAMPLER_MAG_POINT;
		bgfx_set_texture(i, uniforms[i], textures[i], flags);
	}
	bgfx_set_uniform(uniforms[4], reprojection, 1);
	bgfx_set_uniform(uniforms[5], params, 1);
	bgfx_set_uniform(uniforms[6], jitter, 1);
	bgfx_set_vertex_count(3);
	bgfx_set_state(BGFX_STATE_WRITE_RGB | BGFX_STATE_WRITE_A | BGFX_STATE_WRITE_Z | BGFX_STATE_DEPTH_TEST_ALWAYS, 0);
	bgfx_submit(GX_VIEW_TEMPORAL, program, 0, BGFX_DISCARD_ALL);
}
*/
import "C"

import (
	"fmt"

	"github.com/Spelunkern/Shaiya-GX/internal/render"
)

type TemporalAA struct {
	device                           *Device
	program                          C.bgfx_program_handle_t
	uniforms                         [7]C.bgfx_uniform_handle_t
	history                          [2]*RenderTarget
	valid                            bool
	sequence                         uint64
	index                            int
	previousView, previousProjection render.M4
}

func (d *Device) NewTemporalAA(vs, fs []byte) (*TemporalAA, error) {
	program, err := createProgram(vs, fs)
	if err != nil {
		return nil, err
	}
	t := &TemporalAA{device: d, program: program}
	for i := range t.uniforms {
		t.uniforms[i] = C.gx_temporal_uniform(C.int(i))
		if t.uniforms[i].idx == invalidHandle {
			for _, u := range t.uniforms[:i] {
				C.bgfx_destroy_uniform(u)
			}
			C.bgfx_destroy_program(program)
			return nil, fmt.Errorf("could not create bgfx temporal uniforms")
		}
	}
	return t, nil
}

func (t *TemporalAA) Close() {
	for _, target := range t.history {
		target.Close()
	}
	for _, u := range t.uniforms {
		C.bgfx_destroy_uniform(u)
	}
	C.bgfx_destroy_program(t.program)
}

// Begin sets the scene's raster jitter and resets history on camera cuts and resize.
func (t *TemporalAA) Begin(w, h int, reset bool) error {
	if tw, th := t.history[0].Size(); tw != w || th != h {
		var targets [2]*RenderTarget
		for i := range targets {
			target, err := t.device.NewRenderTarget(w, h)
			if err != nil {
				targets[0].Close()
				return err
			}
			targets[i] = target
		}
		for _, target := range t.history {
			target.Close()
		}
		t.history, reset = targets, true
	}
	if reset {
		t.valid, t.sequence = false, 0
	}
	t.device.temporalJitter = render.TemporalJitter(t.sequence, w, h)
	t.sequence++
	return nil
}

// Resolve provides stable scene color and depth to the later views.
func (t *TemporalAA) Resolve(scene *RenderTarget) *RenderTarget {
	d := t.device
	view, projection := d.temporalView, d.temporalProjection
	if d.reverseDepth {
		projection = projection.ReverseDepth()
	}
	valid := t.valid && render.TemporalHistoryCompatible(view, projection, t.previousView, t.previousProjection)
	reprojection := render.Identity()
	previous, output := scene, t.history[t.index]
	if valid {
		previous = t.history[1-t.index]
		current := render.JitterProjection(projection, d.temporalJitter)
		reprojection = current.Inverse().Mul(view.Inverse()).Mul(t.previousView).Mul(t.previousProjection)
	}
	w, h := scene.Size()
	infinity := projection[10]
	if projection[11] != 0 {
		infinity /= projection[11]
	}
	params := [4]C.float{1 / C.float(w), 1 / C.float(h), 0, C.float(infinity)}
	if valid {
		params[2] = 1
	}
	jitter := [4]C.float{C.float(d.temporalJitter[0]), C.float(d.temporalJitter[1]), renderTargetOrigin()}
	textures := [4]C.bgfx_texture_handle_t{scene.color.handle, scene.depth, previous.color.handle, previous.depth}
	C.gx_temporal_draw(output.handle, C.uint16_t(w), C.uint16_t(h), t.program, &t.uniforms[0], &textures[0],
		(*C.float)(&reprojection[0]), &params[0], &jitter[0])
	output.reverseDepth = scene.reverseDepth
	t.previousView, t.previousProjection, t.valid = view, projection, true
	t.index = 1 - t.index
	return output
}
