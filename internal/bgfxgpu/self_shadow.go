//go:build gx_bgfx && cgo && (windows || darwin || (linux && !x11 && !wayland))

package bgfxgpu

/*
#include <bgfx/c99/bgfx.h>
#include <stdlib.h>
#include "fog.h"
#include "views.h"

static bool gx_shadow_receiver(bgfx_transient_vertex_buffer_t *vb, bgfx_transient_index_buffer_t *ib,
		uint32_t vertexCount, uint32_t indexCount) {
	bgfx_vertex_layout_t layout;
	bgfx_vertex_layout_begin(&layout, bgfx_get_renderer_type());
	bgfx_vertex_layout_add(&layout, BGFX_ATTRIB_POSITION, 3, BGFX_ATTRIB_TYPE_FLOAT, false, false);
	bgfx_vertex_layout_end(&layout);
	return bgfx_alloc_transient_buffers(vb, &layout, vertexCount, ib, indexCount, true);
}

static void gx_project_shadow(bgfx_view_id_t view, bgfx_program_handle_t program, bgfx_texture_handle_t mask,
		const bgfx_uniform_handle_t *uniforms, const float *projector, const float *params,
		const bgfx_transient_vertex_buffer_t *vb, const bgfx_transient_index_buffer_t *ib,
		uint32_t indexCount, const bgfx_uniform_handle_t *fogUniforms, const float *fog,
		bool reverseDepth, bool clip) {
	gx_set_fog(fogUniforms, fog, true, clip);
	bgfx_set_texture(0, uniforms[0], mask, BGFX_SAMPLER_U_CLAMP | BGFX_SAMPLER_V_CLAMP);
	bgfx_set_uniform(uniforms[1], projector, 1);
	bgfx_set_uniform(uniforms[2], params, 1);
	bgfx_set_transient_vertex_buffer(0, vb, 0, UINT32_MAX);
	bgfx_set_transient_index_buffer(ib, 0, indexCount);
	bgfx_set_state(BGFX_STATE_WRITE_RGB | BGFX_STATE_MSAA |
		BGFX_STATE_BLEND_FUNC(BGFX_STATE_BLEND_SRC_ALPHA, BGFX_STATE_BLEND_INV_SRC_ALPHA) |
		(reverseDepth ? BGFX_STATE_DEPTH_TEST_GEQUAL : BGFX_STATE_DEPTH_TEST_LEQUAL), 0);
	bgfx_submit(view, program, 0, BGFX_DISCARD_ALL);
}
*/
import "C"

import (
	"fmt"
	"unsafe"

	"github.com/Spelunkern/Shaiya-GX/internal/render"
	"github.com/Spelunkern/Shaiya-GX/internal/scene"
)

// SelfShadow owns the local character's silhouette target and projection pass.
type SelfShadow struct {
	program  C.bgfx_program_handle_t
	uniforms [3]C.bgfx_uniform_handle_t
	masks    [render.ShadowTiles]*RenderTarget
	parts    [][]render.Vertex
}

func (d *Device) NewSelfShadow(vs, fs []byte) (*SelfShadow, error) {
	program, err := createProgram(vs, fs)
	if err != nil {
		return nil, err
	}
	s := &SelfShadow{program: program}
	names := [...]string{"s_shadowMask", "u_shadowProjector", "u_shadowParams"}
	kinds := [...]C.bgfx_uniform_type_t{C.BGFX_UNIFORM_TYPE_SAMPLER, C.BGFX_UNIFORM_TYPE_MAT4, C.BGFX_UNIFORM_TYPE_VEC4}
	for i, name := range names {
		cname := C.CString(name)
		s.uniforms[i] = C.bgfx_create_uniform(cname, kinds[i], 1)
		C.free(unsafe.Pointer(cname))
		if s.uniforms[i].idx == invalidHandle {
			for _, uniform := range s.uniforms[:i] {
				C.bgfx_destroy_uniform(uniform)
			}
			C.bgfx_destroy_program(program)
			return nil, fmt.Errorf("create bgfx shadow uniform %s", name)
		}
	}
	s.masks[0], err = d.NewRenderTarget(256, 256)
	if err != nil {
		s.Close()
		return nil, err
	}
	return s, nil
}

func (s *SelfShadow) Close() {
	if s == nil {
		return
	}
	for _, mask := range s.masks {
		mask.Close()
	}
	for _, uniform := range s.uniforms {
		C.bgfx_destroy_uniform(uniform)
	}
	C.bgfx_destroy_program(s.program)
}

// DrawWorldPose submits the actor and captures its silhouette from the same posed meshes.
func (s *SelfShadow) DrawWorldPose(pass *StaticModels, actor *Character, ambient float32, world *scene.World) error {
	return s.draw(pass, actor, world, 0, func(caster *StaticModels) error {
		return actor.DrawWorldPose(caster, ambient)
	})
}

// DrawPreview captures the roster actor with its original preview light.
func (s *SelfShadow) DrawPreview(pass *StaticModels, actor *Character, matrix render.M4, light render.V3, world *scene.World) error {
	return s.draw(pass, actor, world, 0, func(caster *StaticModels) error {
		return actor.DrawPreview(caster, matrix, light)
	})
}

// DrawOtherActor captures and projects one nearby actor's silhouette.
func (s *SelfShadow) DrawOtherActor(pass *StaticModels, actor *Character, ambient float32, world *scene.World, slot int) error {
	return s.draw(pass, actor, world, slot, func(caster *StaticModels) error {
		return actor.DrawWorldPose(caster, ambient)
	})
}

func (s *SelfShadow) draw(pass *StaticModels, actor *Character, world *scene.World, slot int, drawActor func(*StaticModels) error) error {
	caster := *pass
	caster.shadowCaster = true
	caster.shadowView = C.GX_VIEW_SELF_SHADOW + C.bgfx_view_id_t(slot)
	mask := s.masks[slot]
	if mask == nil {
		var err error
		mask, err = pass.device.NewRenderTarget(256, 256)
		if err != nil {
			return err
		}
		s.masks[slot] = mask
	}
	mask.bind(caster.shadowView, 0, 1)
	if err := drawActor(&caster); err != nil {
		return err
	}

	s.parts = s.parts[:0]
	for i := range actor.parts {
		p := &actor.parts[i]
		if !p.cloakShoulder || !actor.HideCloak {
			s.parts = append(s.parts, p.vertices)
		}
	}
	view, projection, vertices, indices := actor.Pose.PortableShadow(world, actor.world, s.parts)
	clear(s.parts)
	if len(indices) == 0 {
		return nil
	}
	d := pass.device
	d.setCamera(caster.shadowView, view, projection, false)
	var vb C.bgfx_transient_vertex_buffer_t
	var ib C.bgfx_transient_index_buffer_t
	if !bool(C.gx_shadow_receiver(&vb, &ib, C.uint32_t(len(vertices)), C.uint32_t(len(indices)))) {
		return nil
	}
	pos := unsafe.Slice((*render.V3)(unsafe.Pointer(vb.data)), len(vertices))
	for i, v := range vertices {
		pos[i] = v.Pos
	}
	copy(unsafe.Slice((*uint32)(unsafe.Pointer(ib.data)), len(indices)), indices)
	projector := view.Mul(projection)
	params := [4]C.float{-.5, -.000002}
	if bool(C.bgfx_get_caps().originBottomLeft) {
		params[0] = .5
	}
	if d.reverseDepth {
		params[1] = -params[1]
	}
	project := func(id C.bgfx_view_id_t, clip bool) {
		C.gx_project_shadow(id, s.program, mask.color.handle, &s.uniforms[0], (*C.float)(&projector[0]), &params[0],
			&vb, &ib, C.uint32_t(len(indices)), &d.fog[0], d.fogForView(id), C.bool(d.reverseDepth), C.bool(clip))
	}
	project(C.GX_VIEW_WORLD, false)
	if slot == 0 && d.waterCaptureScheduled {
		project(C.GX_VIEW_REFLECTION, !d.waterTransmission)
	}
	return nil
}
