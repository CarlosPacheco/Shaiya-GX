//go:build gx_bgfx && cgo && (windows || darwin || (linux && !x11 && !wayland))

package bgfxgpu

/*
#include <bgfx/c99/bgfx.h>
#include "views.h"

static bgfx_uniform_handle_t gx_glow_uniform(int i) {
	const char* names[] = { "s_glowScene", "s_glowFiltered", "u_glow", "u_glowWeights" };
	return bgfx_create_uniform(names[i], i < 2 ? BGFX_UNIFORM_TYPE_SAMPLER : BGFX_UNIFORM_TYPE_VEC4, 1);
}

static void gx_glow_draw(bgfx_view_id_t view, bgfx_frame_buffer_handle_t target, uint16_t w, uint16_t h,
                         bgfx_program_handle_t program, const bgfx_uniform_handle_t* uniforms,
                         bgfx_texture_handle_t source, bgfx_texture_handle_t filtered,
                         const float* params, const float* weights) {
	bgfx_set_view_frame_buffer(view, target);
	bgfx_set_view_rect(view, 0, 0, w, h, 0, 1);
	bgfx_set_view_clear(view, BGFX_CLEAR_NONE, 0, 1, 0);
	const uint32_t clamp = BGFX_SAMPLER_U_CLAMP | BGFX_SAMPLER_V_CLAMP;
	bgfx_set_texture(0, uniforms[0], source, clamp);
	bgfx_set_texture(1, uniforms[1], filtered, clamp);
	bgfx_set_uniform(uniforms[2], params, 1);
	bgfx_set_uniform(uniforms[3], weights, 1);
	bgfx_set_vertex_count(3);
	bgfx_set_state(BGFX_STATE_WRITE_RGB | BGFX_STATE_WRITE_A, 0);
	bgfx_submit(view, program, 0, BGFX_DISCARD_ALL);
}
*/
import "C"

import "fmt"

type SceneGlow struct {
	program                 C.bgfx_program_handle_t
	uniforms                [4]C.bgfx_uniform_handle_t
	targets                 [2]C.bgfx_frame_buffer_handle_t
	width, height           int
	frame                   C.bgfx_frame_buffer_handle_t
	frameWidth, frameHeight int
	fxaa                    C.bgfx_frame_buffer_handle_t
	fxaaWidth, fxaaHeight   int
}

func NewSceneGlow(vs, fs []byte) (*SceneGlow, error) {
	program, err := createProgram(vs, fs)
	if err != nil {
		return nil, err
	}
	g := &SceneGlow{
		program: program,
		frame:   C.bgfx_frame_buffer_handle_t{idx: invalidHandle},
		fxaa:    C.bgfx_frame_buffer_handle_t{idx: invalidHandle},
	}
	for i := range g.targets {
		g.targets[i].idx = invalidHandle
	}
	for i := range g.uniforms {
		g.uniforms[i] = C.gx_glow_uniform(C.int(i))
		if g.uniforms[i].idx == invalidHandle {
			for _, uniform := range g.uniforms[:i] {
				C.bgfx_destroy_uniform(uniform)
			}
			C.bgfx_destroy_program(program)
			return nil, fmt.Errorf("could not create bgfx glow uniforms")
		}
	}
	return g, nil
}

func (g *SceneGlow) releaseTargets() {
	for i, target := range g.targets {
		if target.idx != invalidHandle {
			C.bgfx_destroy_frame_buffer(target)
		}
		g.targets[i].idx = invalidHandle
	}
	g.width, g.height = 0, 0
}

func (g *SceneGlow) Close() {
	g.releaseTargets()
	g.releaseFrame()
	if g.fxaa.idx != invalidHandle {
		C.bgfx_destroy_frame_buffer(g.fxaa)
	}
	for _, uniform := range g.uniforms {
		C.bgfx_destroy_uniform(uniform)
	}
	C.bgfx_destroy_program(g.program)
}

func (g *SceneGlow) releaseFrame() {
	if g.frame.idx != invalidHandle {
		C.bgfx_destroy_frame_buffer(g.frame)
		g.frame.idx = invalidHandle
	}
}

func (g *SceneGlow) bindFrame(w, h int) error {
	if g.frame.idx == invalidHandle || w != g.frameWidth || h != g.frameHeight {
		g.releaseFrame()
		g.frame = C.bgfx_create_frame_buffer(C.uint16_t(w), C.uint16_t(h), C.BGFX_TEXTURE_FORMAT_RGBA8,
			C.BGFX_SAMPLER_U_CLAMP|C.BGFX_SAMPLER_V_CLAMP)
		if g.frame.idx == invalidHandle {
			return fmt.Errorf("could not create bgfx frame target %dx%d", w, h)
		}
		g.frameWidth, g.frameHeight = w, h
	}
	C.bgfx_set_view_frame_buffer(C.GX_VIEW_UI, g.frame)
	return nil
}

func renderTargetOrigin() C.float {
	if bool(C.bgfx_get_caps().originBottomLeft) {
		return 1
	}
	return 0
}

// CompositeScene adds scene glow and directs subsequent UI draws to the same color target.
func (g *SceneGlow) CompositeScene(scene *RenderTarget, frameW, frameH, level int, fxaa bool) error {
	w, h := scene.Size()
	if err := g.bindFrame(frameW, frameH); err != nil {
		return err
	}
	params := [4]C.float{0, renderTargetOrigin()}
	weights := [4]C.float{}
	source := scene.color.handle
	draw := func(view C.bgfx_view_id_t, target C.bgfx_frame_buffer_handle_t, width, height int, source, filter C.bgfx_texture_handle_t) {
		C.gx_glow_draw(view, target, C.uint16_t(width), C.uint16_t(height), g.program, &g.uniforms[0], source, filter, &params[0], &weights[0])
	}
	if fxaa {
		if g.fxaa.idx == invalidHandle || w != g.fxaaWidth || h != g.fxaaHeight {
			if g.fxaa.idx != invalidHandle {
				C.bgfx_destroy_frame_buffer(g.fxaa)
			}
			g.fxaa = C.bgfx_create_frame_buffer(C.uint16_t(w), C.uint16_t(h), C.BGFX_TEXTURE_FORMAT_RGBA8,
				C.BGFX_SAMPLER_U_CLAMP|C.BGFX_SAMPLER_V_CLAMP)
			if g.fxaa.idx == invalidHandle {
				return fmt.Errorf("could not create bgfx FXAA target %dx%d", w, h)
			}
			g.fxaaWidth, g.fxaaHeight = w, h
		}
		params = [4]C.float{4, params[1], 1 / C.float(w), 1 / C.float(h)}
		draw(C.GX_VIEW_FXAA, g.fxaa, w, h, source, source)
		source = C.bgfx_get_texture(g.fxaa, 0)
		params[0] = 0
	}
	if level == 0 {
		draw(C.GX_VIEW_GLOW_COMPOSITE, g.frame, frameW, frameH, source, source)
		return nil
	}
	hw, hh := max(1, w/2), max(1, h/2)
	if hw != g.width || hh != g.height {
		g.releaseTargets()
		for i := range g.targets {
			g.targets[i] = C.bgfx_create_frame_buffer(C.uint16_t(hw), C.uint16_t(hh), C.BGFX_TEXTURE_FORMAT_RGBA8,
				C.BGFX_SAMPLER_U_CLAMP|C.BGFX_SAMPLER_V_CLAMP)
			if g.targets[i].idx == invalidHandle {
				g.releaseTargets()
				return fmt.Errorf("could not create bgfx glow target %dx%d", hw, hh)
			}
		}
		g.width, g.height = hw, hh
	}
	params[2], params[3] = 1/C.float(hw), 1/C.float(hh)
	weights = [4]C.float{44, 35}
	if level == 1 {
		weights = [4]C.float{22, 17}
	}
	half := C.bgfx_get_texture(g.targets[0], 0)
	filtered := C.bgfx_get_texture(g.targets[1], 0)
	draw(C.GX_VIEW_GLOW_DOWNSAMPLE, g.targets[0], hw, hh, source, source)
	params[0] = 1
	draw(C.GX_VIEW_GLOW_FILTER, g.targets[1], hw, hh, half, half)
	params[0] = 2
	draw(C.GX_VIEW_GLOW_COMPOSITE, g.frame, frameW, frameH, source, filtered)
	return nil
}

// PresentBrightness applies the native windowed brightness curve to the composed frame.
func (g *SceneGlow) PresentBrightness(level int) {
	params := [4]C.float{3, renderTargetOrigin()}
	factor := 1 + float32(min(4, max(0, level))-2)*.15
	weights := [4]C.float{1 / C.float(factor)}
	source := C.bgfx_get_texture(g.frame, 0)
	C.gx_glow_draw(C.GX_VIEW_BRIGHTNESS, C.bgfx_frame_buffer_handle_t{idx: invalidHandle},
		C.uint16_t(g.frameWidth), C.uint16_t(g.frameHeight), g.program, &g.uniforms[0],
		source, source, &params[0], &weights[0])
}
