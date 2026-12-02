//go:build gx_bgfx && cgo && (windows || darwin || (linux && !x11 && !wayland))

package bgfxgpu

/*
#include <bgfx/c99/bgfx.h>
#include "views.h"
#include "fog.h"

static void gx_mesh_layout(bgfx_vertex_layout_t *layout) {
	bgfx_vertex_layout_begin(layout, bgfx_get_renderer_type());
	bgfx_vertex_layout_add(layout, BGFX_ATTRIB_POSITION, 3, BGFX_ATTRIB_TYPE_FLOAT, false, false);
	bgfx_vertex_layout_add(layout, BGFX_ATTRIB_NORMAL, 3, BGFX_ATTRIB_TYPE_FLOAT, false, false);
	bgfx_vertex_layout_add(layout, BGFX_ATTRIB_TEXCOORD0, 2, BGFX_ATTRIB_TYPE_FLOAT, false, false);
	bgfx_vertex_layout_add(layout, BGFX_ATTRIB_TEXCOORD1, 2, BGFX_ATTRIB_TYPE_FLOAT, false, false);
	bgfx_vertex_layout_end(layout);
}

static void gx_skin_layout(bgfx_vertex_layout_t *layout) {
	bgfx_vertex_layout_begin(layout, bgfx_get_renderer_type());
	bgfx_vertex_layout_add(layout, BGFX_ATTRIB_INDICES, 4, BGFX_ATTRIB_TYPE_FLOAT, false, false);
	bgfx_vertex_layout_add(layout, BGFX_ATTRIB_WEIGHT, 4, BGFX_ATTRIB_TYPE_FLOAT, false, false);
	bgfx_vertex_layout_end(layout);
}

static bgfx_uniform_handle_t gx_skin_bones(void) {
	return bgfx_create_uniform("u_bones", BGFX_UNIFORM_TYPE_VEC4, 288);
}

static bgfx_uniform_handle_t gx_mesh_sampler(bool lightmap) {
	return bgfx_create_uniform(lightmap ? "s_modelLightmap" : "s_mesh", BGFX_UNIFORM_TYPE_SAMPLER, 1);
}

static bgfx_uniform_handle_t gx_mesh_light(void) {
	return bgfx_create_uniform("u_light", BGFX_UNIFORM_TYPE_VEC4, 1);
}

static bgfx_uniform_handle_t gx_mesh_material(void) {
	return bgfx_create_uniform("u_material", BGFX_UNIFORM_TYPE_VEC4, 1);
}

static bgfx_uniform_handle_t gx_mesh_tint(void) {
	return bgfx_create_uniform("u_modelTint", BGFX_UNIFORM_TYPE_VEC4, 1);
}

static uint64_t gx_actor_blend(void) {
	return BGFX_STATE_WRITE_Z | BGFX_STATE_BLEND_FUNC(BGFX_STATE_BLEND_SRC_ALPHA, BGFX_STATE_BLEND_INV_SRC_ALPHA);
}

static uint64_t gx_eft_blend(int32_t source, int32_t dest, bool preview) {
	const uint64_t f[] = { BGFX_STATE_BLEND_ZERO, BGFX_STATE_BLEND_ONE,
		BGFX_STATE_BLEND_SRC_COLOR, BGFX_STATE_BLEND_INV_SRC_COLOR, BGFX_STATE_BLEND_SRC_ALPHA,
		BGFX_STATE_BLEND_INV_SRC_ALPHA, BGFX_STATE_BLEND_DST_ALPHA, BGFX_STATE_BLEND_INV_DST_ALPHA,
		BGFX_STATE_BLEND_DST_COLOR, BGFX_STATE_BLEND_INV_DST_COLOR, BGFX_STATE_BLEND_SRC_ALPHA_SAT,
		BGFX_STATE_BLEND_SRC_ALPHA, BGFX_STATE_BLEND_INV_SRC_ALPHA };
	if (source < 0 || source > 12 || dest < 0 || dest > 12) return 0;
	uint64_t dst = source == 11 ? f[5] : (source == 12 ? f[4] : f[dest]);
	if (preview) {
		// Keep additive RGB even where the equipment target has no coverage.
		return BGFX_STATE_BLEND_FUNC_SEPARATE(f[source], dst,
			dst == f[5] ? BGFX_STATE_BLEND_ONE : BGFX_STATE_BLEND_ZERO,
			dst == f[5] ? BGFX_STATE_BLEND_INV_SRC_ALPHA : BGFX_STATE_BLEND_ONE);
	}
	return BGFX_STATE_BLEND_FUNC(f[source], dst);
}

static void gx_particle_submit(bgfx_view_id_t view, bgfx_program_handle_t program, bgfx_vertex_buffer_handle_t vertices,
                               bgfx_index_buffer_handle_t indices, uint32_t count,
                               bgfx_uniform_handle_t sampler, bgfx_texture_handle_t texture,
                               const bgfx_instance_data_buffer_t *instances, uint32_t num,
                               uint32_t samplerFlags, bool reversed, uint64_t blend,
                               const bgfx_uniform_handle_t *fogUniforms, const float *fog) {
	// Authored EFT tint bypasses distance fog; preserve water-plane clipping.
	gx_set_fog(fogUniforms, fog, false, view == GX_VIEW_REFLECTION);
	bgfx_set_texture(0, sampler, texture, samplerFlags);
	bgfx_set_vertex_buffer(0, vertices, 0, UINT32_MAX);
	bgfx_set_index_buffer(indices, 0, count);
	bgfx_set_instance_data_buffer(instances, 0, num);
	uint64_t coverage = view >= GX_VIEW_EQUIPMENT && view <= GX_VIEW_APPEARANCE ? BGFX_STATE_WRITE_A : 0;
	bgfx_set_state(BGFX_STATE_WRITE_RGB | coverage | BGFX_STATE_MSAA | blend |
		(reversed ? BGFX_STATE_DEPTH_TEST_GEQUAL : BGFX_STATE_DEPTH_TEST_LEQUAL), 0);
	bgfx_submit(view, program, 0, BGFX_DISCARD_ALL);
}

static void gx_mesh_submit(bgfx_view_id_t view, bgfx_program_handle_t program,
                           bgfx_vertex_buffer_handle_t vertices, bgfx_dynamic_vertex_buffer_handle_t pose,
                           bgfx_index_buffer_handle_t indices,
                           uint32_t first, uint32_t count,
                           bgfx_uniform_handle_t sampler, bgfx_texture_handle_t texture,
                           bgfx_uniform_handle_t light, bgfx_uniform_handle_t material,
                           bgfx_uniform_handle_t lmSampler, bgfx_texture_handle_t lightmap,
                           const float *model, const float *lighting, const float *settings,
                           bool cullBack, bool blend, bool reverseDepth, bool sky, uint32_t samplerFlags, bool additive, bool mirrored,
                           bgfx_uniform_handle_t tintUniform, const float *tint, uint64_t customBlend,
                           const bgfx_transient_vertex_buffer_t *tvb, const bgfx_transient_index_buffer_t *tib,
                           const bgfx_uniform_handle_t *fogUniforms, const float *fog, bool noFog,
                           const bgfx_instance_data_buffer_t *instances, uint32_t instanceCount,
                           bgfx_vertex_buffer_handle_t skin, bgfx_uniform_handle_t boneUniform, const float *bones, uint16_t boneRows) {
	gx_set_fog(fogUniforms, fog, !noFog && (view == GX_VIEW_WORLD || view == GX_VIEW_TRANSLUCENT || view == GX_VIEW_REFLECTION), view == GX_VIEW_REFLECTION);
	bgfx_set_transform(model, 1);
	bgfx_set_uniform(light, lighting, 1);
	bgfx_set_uniform(material, settings, 1);
	bgfx_set_uniform(tintUniform, tint, 1);
	bgfx_set_texture(0, sampler, texture, samplerFlags);
	bgfx_set_texture(1, lmSampler, lightmap, BGFX_SAMPLER_U_CLAMP | BGFX_SAMPLER_V_CLAMP);
	if (tvb) {
		bgfx_set_transient_vertex_buffer(0, tvb, 0, UINT32_MAX);
		bgfx_set_transient_index_buffer(tib, 0, count);
	} else {
		if (pose.idx != UINT16_MAX) bgfx_set_dynamic_vertex_buffer(0, pose, 0, UINT32_MAX);
		else bgfx_set_vertex_buffer(0, vertices, 0, UINT32_MAX);
		bgfx_set_index_buffer(indices, first, count);
	}
	if (instances) bgfx_set_instance_data_buffer(instances, 0, instanceCount);
	if (skin.idx != UINT16_MAX) {
		bgfx_set_vertex_buffer(1, skin, 0, UINT32_MAX);
		bgfx_set_uniform(boneUniform, bones, boneRows);
	}
	uint64_t state = BGFX_STATE_WRITE_RGB | BGFX_STATE_MSAA;
	// Scene targets keep their clear alpha for EFT destination-alpha blends.
	// Shadow masks and transparent equipment previews need fragment coverage.
	if (view < GX_VIEW_REFLECTION_SKY || (view >= GX_VIEW_EQUIPMENT && view <= GX_VIEW_APPEARANCE)) {
		state |= BGFX_STATE_WRITE_A;
	}
	if (!sky) state |= reverseDepth ? BGFX_STATE_DEPTH_TEST_GEQUAL : BGFX_STATE_DEPTH_TEST_LEQUAL;
	if (customBlend) {
		state |= customBlend;
	} else if (additive) {
		state |= BGFX_STATE_BLEND_FUNC(BGFX_STATE_BLEND_SRC_ALPHA, BGFX_STATE_BLEND_ONE);
	} else if (blend) {
		state |= BGFX_STATE_BLEND_FUNC_SEPARATE(BGFX_STATE_BLEND_SRC_ALPHA, BGFX_STATE_BLEND_INV_SRC_ALPHA,
			BGFX_STATE_BLEND_ONE, BGFX_STATE_BLEND_INV_SRC_ALPHA);
	} else if (!sky) {
		state |= BGFX_STATE_WRITE_Z;
	}
	if (cullBack) state |= mirrored ? BGFX_STATE_CULL_CW : BGFX_STATE_CULL_CCW;
	bgfx_set_state(state, 0);
	bgfx_submit(view, program, 0, BGFX_DISCARD_ALL);
}
*/
import "C"

import (
	"fmt"
	"math"
	"unsafe"

	"github.com/Spelunkern/Shaiya-GX/internal/render"
	"github.com/Spelunkern/Shaiya-GX/internal/scene"
)

// Mesh keeps an immutable index buffer and either fixed vertices or a dynamic pose.
type Mesh struct {
	vertices    C.bgfx_vertex_buffer_handle_t
	indices     C.bgfx_index_buffer_handle_t
	pose        C.bgfx_dynamic_vertex_buffer_handle_t
	skin        C.bgfx_vertex_buffer_handle_t // optional second stream: bone indices and weights
	vertexCount int
	count       uint32
}

func (d *Device) NewMesh(vertices []render.Vertex, indices []uint32) (*Mesh, error) {
	return d.newMesh(len(vertices), vertices, indices)
}

// NewAnimatedMesh reserves a fixed-size vertex stream and uploads topology once.
func (d *Device) NewAnimatedMesh(vertexCount int, indices []uint32) (*Mesh, error) {
	return d.newMesh(vertexCount, nil, indices)
}

func (d *Device) newMesh(vertexCount int, vertices []render.Vertex, indices []uint32) (*Mesh, error) {
	if vertexCount <= 0 || len(indices) == 0 || len(indices)%3 != 0 ||
		uint64(vertexCount) > math.MaxUint32/uint64(unsafe.Sizeof(render.Vertex{})) ||
		uint64(len(indices)) > math.MaxUint32/4 {
		return nil, fmt.Errorf("invalid bgfx mesh size")
	}
	var largest uint32
	for _, index := range indices {
		largest = max(largest, index)
	}
	if uint64(largest) >= uint64(vertexCount) {
		return nil, fmt.Errorf("bgfx mesh index %d lies outside %d vertices", largest, vertexCount)
	}
	var indexBuffer C.bgfx_index_buffer_handle_t
	if largest <= math.MaxUint16 {
		narrow := make([]uint16, len(indices))
		for i, index := range indices {
			narrow[i] = uint16(index)
		}
		indexBuffer = C.bgfx_create_index_buffer(copyElements(narrow), 0)
	} else {
		indexBuffer = C.bgfx_create_index_buffer(copyElements(indices), C.BGFX_BUFFER_INDEX32)
	}
	if indexBuffer.idx == invalidHandle {
		return nil, fmt.Errorf("bgfx could not upload mesh indices")
	}
	var layout C.bgfx_vertex_layout_t
	C.gx_mesh_layout(&layout)
	mesh := &Mesh{indices: indexBuffer, count: uint32(len(indices)), vertexCount: vertexCount,
		vertices: C.bgfx_vertex_buffer_handle_t{idx: invalidHandle},
		skin:     C.bgfx_vertex_buffer_handle_t{idx: invalidHandle},
		pose:     C.bgfx_dynamic_vertex_buffer_handle_t{idx: invalidHandle}}
	if vertices == nil {
		mesh.pose = C.bgfx_create_dynamic_vertex_buffer(C.uint32_t(vertexCount), &layout, 0)
	} else {
		mesh.vertices = C.bgfx_create_vertex_buffer(copyElements(vertices), &layout, 0)
	}
	if mesh.pose.idx == invalidHandle && mesh.vertices.idx == invalidHandle {
		C.bgfx_destroy_index_buffer(indexBuffer)
		return nil, fmt.Errorf("bgfx could not allocate mesh vertices")
	}
	return mesh, nil
}

// BonePalette holds three vec4 columns per bone. It is a pointer in StaticMaterial
// so materials stay comparable for batching.
type BonePalette struct{ Data []float32 }

// SkinVertex is the second stream read by the GPU skinning shader.
type SkinVertex struct{ Index, Weight [4]float32 }

// MaxGPUBones is the palette size the skin shader accepts.
const MaxGPUBones = 96

// NewSkinnedMesh uploads a bind pose plus per-vertex bone indices and weights.
func (d *Device) NewSkinnedMesh(vertices []render.Vertex, skin []SkinVertex, indices []uint32) (*Mesh, error) {
	if len(skin) != len(vertices) {
		return nil, fmt.Errorf("bgfx skin stream has %d entries for %d vertices", len(skin), len(vertices))
	}
	mesh, err := d.newMesh(len(vertices), vertices, indices)
	if err != nil {
		return nil, err
	}
	var layout C.bgfx_vertex_layout_t
	C.gx_skin_layout(&layout)
	mesh.skin = C.bgfx_create_vertex_buffer(copyElements(skin), &layout, 0)
	if mesh.skin.idx == invalidHandle {
		mesh.Close()
		return nil, fmt.Errorf("bgfx could not allocate skin weights")
	}
	return mesh, nil
}

func (m *Mesh) UpdateVertices(vertices []render.Vertex) error {
	if m == nil || m.count == 0 || m.pose.idx == invalidHandle || len(vertices) != m.vertexCount {
		return fmt.Errorf("invalid bgfx vertex pose")
	}
	C.bgfx_update_dynamic_vertex_buffer(m.pose, 0, copyElements(vertices))
	return nil
}

func copyElements[T render.Vertex | SkinVertex | uint16 | uint32](data []T) *C.bgfx_memory_t {
	size := uintptr(len(data)) * unsafe.Sizeof(data[0])
	return C.bgfx_copy(unsafe.Pointer(unsafe.SliceData(data)), C.uint32_t(size))
}

func (m *Mesh) Close() {
	if m == nil || m.count == 0 {
		return
	}
	C.bgfx_destroy_index_buffer(m.indices)
	if m.skin.idx != invalidHandle {
		C.bgfx_destroy_vertex_buffer(m.skin)
	}
	if m.pose.idx == invalidHandle {
		C.bgfx_destroy_vertex_buffer(m.vertices)
	} else {
		C.bgfx_destroy_dynamic_vertex_buffer(m.pose)
	}
	m.count = 0
}

// StaticModels draws textured Gouraud-shaded meshes with depth testing.
type StaticModels struct {
	portrait       bool
	equipment      C.bgfx_view_id_t
	weaponEffects  *Effects
	particles      *ParticleBatches
	translucent    bool
	reflectActor   bool
	reflectionOnly bool
	shadowView     C.bgfx_view_id_t
	shadowCaster   bool
	placementLight render.V3
	actorOpacity   float32
	device         *Device
	placed         C.bgfx_program_handle_t
	skinProgram    C.bgfx_program_handle_t
	bones          C.bgfx_uniform_handle_t
	program        C.bgfx_program_handle_t
	sampler        C.bgfx_uniform_handle_t
	lmSampler      C.bgfx_uniform_handle_t
	light          C.bgfx_uniform_handle_t
	material       C.bgfx_uniform_handle_t
	tint           C.bgfx_uniform_handle_t
}

func (d *Device) NewStaticModels(vertex, fragment []byte) (*StaticModels, error) {
	program, err := createProgram(vertex, fragment)
	if err != nil {
		return nil, err
	}
	pass := &StaticModels{device: d, program: program, placed: C.bgfx_program_handle_t{idx: invalidHandle}, skinProgram: C.bgfx_program_handle_t{idx: invalidHandle}, bones: C.bgfx_uniform_handle_t{idx: invalidHandle}, sampler: C.gx_mesh_sampler(false), lmSampler: C.gx_mesh_sampler(true),
		light: C.gx_mesh_light(), material: C.gx_mesh_material(), tint: C.gx_mesh_tint()}
	if pass.sampler.idx == invalidHandle || pass.lmSampler.idx == invalidHandle || pass.light.idx == invalidHandle || pass.material.idx == invalidHandle || pass.tint.idx == invalidHandle {
		pass.Close()
		return nil, fmt.Errorf("bgfx could not create static model uniforms")
	}
	return pass, nil
}

func (p *StaticModels) Close() {
	if p == nil || p.program.idx == invalidHandle {
		return
	}
	for _, uniform := range [...]C.bgfx_uniform_handle_t{p.sampler, p.lmSampler, p.light, p.material, p.tint} {
		if uniform.idx != invalidHandle {
			C.bgfx_destroy_uniform(uniform)
		}
	}
	if p.placed.idx != invalidHandle {
		C.bgfx_destroy_program(p.placed)
	}
	if p.skinProgram.idx != invalidHandle {
		C.bgfx_destroy_program(p.skinProgram)
	}
	if p.bones.idx != invalidHandle {
		C.bgfx_destroy_uniform(p.bones)
	}
	C.bgfx_destroy_program(p.program)
	p.program.idx = invalidHandle
}

// EnablePlacedInstancing prepares the matching shader for repeated world meshes.
func (p *StaticModels) EnablePlacedInstancing(vertex, fragment []byte) error {
	program, err := createProgram(vertex, fragment)
	if err != nil {
		return err
	}
	p.placed = program
	return nil
}

// EnableGPUSkinning prepares the shader that skins character parts on the GPU.
func (p *StaticModels) EnableGPUSkinning(vertex, fragment []byte) error {
	program, err := createProgram(vertex, fragment)
	if err != nil {
		return err
	}
	bones := C.gx_skin_bones()
	if bones.idx == invalidHandle {
		C.bgfx_destroy_program(program)
		return fmt.Errorf("bgfx could not create the bone palette uniform")
	}
	p.skinProgram, p.bones = program, bones
	return nil
}

// WithPlacementLight uses the scene's light for world objects and animated placements.
func (p *StaticModels) WithPlacementLight(light render.V3) *StaticModels {
	pass := *p
	pass.placementLight = light
	return &pass
}

func (p *StaticModels) placedLight() render.V3 {
	if p.placementLight != (render.V3{}) {
		return p.placementLight
	}
	return render.V3{-1, -1, -1}
}

func (p *StaticModels) drawPlaced(mesh *Mesh, material StaticMaterial, transforms []render.M4) error {
	if len(transforms) == 0 {
		return nil
	}
	const stride = C.uint16_t(unsafe.Sizeof(render.M4{}))
	count := C.uint32_t(len(transforms))
	if count > 1 && p.placed.idx != invalidHandle && C.bgfx_get_avail_instance_data_buffer(count, stride) == count {
		var buffer C.bgfx_instance_data_buffer_t
		C.bgfx_alloc_instance_data_buffer(&buffer, count, stride)
		copy(unsafe.Slice((*render.M4)(unsafe.Pointer(buffer.data)), len(transforms)), transforms)
		identity := render.Identity()
		light := [4]C.float{C.float(material.LightDir[0]), C.float(material.LightDir[1]), C.float(material.LightDir[2]), C.float(material.Ambient)}
		settings := [4]C.float{C.float(material.AlphaRef)}
		if material.Unlit {
			settings[2] = 1
		}
		tint := [4]C.float{1, 1, 1, 1}
		view := p.worldView()
		C.gx_mesh_submit(view, p.placed, mesh.vertices, mesh.pose, mesh.indices, 0, C.uint32_t(mesh.count),
			p.sampler, material.Texture.handle, p.light, p.material, p.lmSampler, material.Texture.handle,
			(*C.float)(&identity[0]), &light[0], &settings[0], C.bool(material.CullBack), C.bool(material.Blend), C.bool(p.device.reverseDepth), false, material.Texture.meshSampler(material.Clamp), false,
			C.bool(view == C.GX_VIEW_REFLECTION && !p.device.waterTransmission), p.tint, &tint[0], 0, nil, nil,
			&p.device.fog[0], p.device.fogForView(view), C.bool(material.NoFog), &buffer, count,
			C.bgfx_vertex_buffer_handle_t{idx: invalidHandle}, p.bones, nil, 0)
		return nil
	}
	for _, model := range transforms {
		if err := p.Draw(mesh, material, model); err != nil {
			return err
		}
	}
	return nil
}

// DrawPortrait fills a persistent target with the character's idle pose.
func (p *StaticModels) DrawPortrait(target *RenderTarget, actor *Character, view, projection render.M4) error {
	actor.Pose.DetachCloth()
	target.bind(C.GX_VIEW_PORTRAIT, 0x000000ff, 1)
	p.device.setCamera(C.GX_VIEW_PORTRAIT, view, projection, false)
	pass := *p
	pass.portrait = true
	return actor.Draw(&pass, render.Identity())
}

// WithWeaponEffects enables attached emitters in equipment previews.
func (p *StaticModels) WithWeaponEffects(effects *Effects, particles *ParticleBatches) *StaticModels {
	pass := *p
	pass.weaponEffects, pass.particles = effects, particles
	return &pass
}

// DrawEquipment renders the inventory actor over a transparent background.
func (p *StaticModels) DrawEquipment(target *RenderTarget, actor *Character, heightScale, dt float32) error {
	return p.drawEquipment(target, actor, heightScale, dt, C.GX_VIEW_EQUIPMENT, 1, 1, 0)
}

// DrawInspect uses an independent view so both equipment previews can appear at once.
func (p *StaticModels) DrawInspect(target *RenderTarget, actor *Character, heightScale, dt float32) error {
	return p.drawEquipment(target, actor, heightScale, dt, C.GX_VIEW_INSPECT, 1, 1, 0)
}

func (p *StaticModels) DrawEmblem(target *RenderTarget, actor *Character, heightScale, dt, yaw float32) error {
	return p.drawEquipment(target, actor, heightScale, dt, C.GX_VIEW_EMBLEM, 1.22, .62, float64(yaw))
}

// DrawMall renders the selected outfit or mount inside the shop panel.
func (p *StaticModels) DrawMall(target *RenderTarget, actor *Character, heightScale, dt, yaw float32, mount bool) error {
	if !mount {
		return p.drawEquipment(target, actor, heightScale, dt, C.GX_VIEW_MALL, 1, 1.2, float64(yaw))
	}
	const fov = 34 * math.Pi / 180
	w, h := target.Size()
	center := actor.bindMin.Add(actor.bindMax).Scale(.5)
	size := actor.bindMax.Sub(actor.bindMin)
	aspect := float32(w) / float32(h)
	tanV := math.Tan(fov / 2)
	tanH := tanV * float64(aspect)
	length := float64(max(size[0], size[2]))
	distance := float32(math.Max(float64(size[1])/2/tanV, length*.45/tanH)+length/2) * .85
	view := render.LookAtLH(render.V3{0, center[1], distance}, render.V3{0, center[1], 0}, render.V3{0, 1, 0})
	target.bind(C.GX_VIEW_MALL, 0, 1)
	C.bgfx_touch(C.GX_VIEW_MALL)
	p.device.setCamera(C.GX_VIEW_MALL, view, render.PerspectiveFovLH(fov, aspect, .01, 100), false)
	pass := *p
	pass.equipment = C.GX_VIEW_MALL
	yaw -= 35 * math.Pi / 180
	forward := render.V3{float32(math.Sin(float64(yaw))), 0, -float32(math.Cos(float64(yaw)))}
	world := render.Basis(render.V3{}, forward, render.V3{0, 1, 0})
	world[12] = -center[0]*world[0] - center[2]*world[8]
	world[14] = -center[0]*world[2] - center[2]*world[10]
	actor.Pose.Update(dt)
	return actor.Draw(&pass, world)
}

func (p *StaticModels) DrawAppearance(target *RenderTarget, actor *Character, scale, x, y, dt float32) error {
	actor.Pose.DetachCloth()
	w, h := target.Size()
	id := C.bgfx_view_id_t(C.GX_VIEW_APPEARANCE)
	target.bind(id, 0, 1)
	C.bgfx_touch(id)
	p.device.setCamera(id, render.Identity(), render.OrthoOffCenterLH(0, float32(w), 0, float32(h), 1, 400), false)
	pass := *p
	pass.equipment = id
	model := render.Identity()
	model[0], model[5], model[10] = scale, scale, scale
	model[12], model[13], model[14] = x, y, 150
	actor.Pose.Update(dt)
	// The appearance editor uses pixel-space placement with its own scale.
	return actor.drawLit(&pass, model, render.V3{-1, -1, -1}, 1)
}

func (p *StaticModels) drawEquipment(target *RenderTarget, actor *Character, heightScale, dt float32, id C.bgfx_view_id_t, centerScale, distanceScale float32, yaw float64) error {
	actor.Pose.DetachCloth()
	const fov = 34 * math.Pi / 180
	w, h := target.Size()
	center, distance := actor.inventoryFrame(fov, heightScale)
	center, distance = center*centerScale, distance*distanceScale
	view := render.LookAtLH(render.V3{0, center, distance}, render.V3{0, center, 0}, render.V3{0, 1, 0})
	projection := render.PerspectiveFovLH(fov, float32(w)/float32(h), .1, 100)
	target.bind(id, 0, 1)
	C.bgfx_touch(id)
	p.device.setCamera(id, view, projection, false)
	pass := *p
	pass.equipment = id
	actor.Pose.Update(dt)
	forward := render.V3{float32(math.Sin(yaw)), 0, -float32(math.Cos(yaw))}
	if err := actor.Draw(&pass, render.Basis(render.V3{}, forward, render.V3{0, 1, 0})); err != nil || p.weaponEffects == nil {
		return err
	}
	actor.Pose.World = actor.world
	return p.weaponEffects.Submit(&pass, p.particles, func(submit func(scene.EffectPacket) error) error {
		return actor.Pose.SubmitWeaponEffectsPortable(view, submit)
	})
}

// SetWorldCamera accepts GX's zero-to-one depth projection on any backend.
func (d *Device) SetWorldCamera(view, projection render.M4) {
	d.temporalView, d.temporalProjection = view, projection
	d.worldFrustum = render.ViewFrustum(view, projection)
	d.setCamera(C.GX_VIEW_WORLD, view, projection, d.reverseDepth)
}

// BeginSky draws a separate background projection before world depth is cleared.
func (d *Device) BeginSky(view, projection render.M4, clear uint32) {
	sky := d.skyView()
	width, height := d.width, d.height
	framebuffer := C.bgfx_frame_buffer_handle_t{idx: invalidHandle}
	target := d.worldTarget
	if d.reflecting {
		target = d.waterReflection
	}
	if target != nil {
		width, height = target.Size()
		framebuffer = target.handle
	}
	C.bgfx_set_view_frame_buffer(sky, framebuffer)
	C.bgfx_set_view_rect(sky, 0, 0, C.uint16_t(width), C.uint16_t(height), 0, 1)
	C.bgfx_set_view_clear(sky, C.BGFX_CLEAR_COLOR, C.uint32_t(clear), 1, 0)
	C.bgfx_set_view_clear(d.worldView(), C.BGFX_CLEAR_DEPTH, 0, d.clearDepth(), 0)
	d.setCamera(sky, view, projection, false)
	C.bgfx_touch(sky)
}

func (d *Device) skyView() C.bgfx_view_id_t {
	if d.reflecting {
		return C.GX_VIEW_REFLECTION_SKY
	}
	return C.GX_VIEW_SKY
}

func (d *Device) worldView() C.bgfx_view_id_t {
	if d.reflecting {
		return C.GX_VIEW_REFLECTION
	}
	return C.GX_VIEW_WORLD
}

func (d *Device) setCamera(id C.bgfx_view_id_t, view, projection render.M4, reversed bool) {
	if reversed {
		projection = projection.ReverseDepth()
	}
	if id == C.GX_VIEW_WORLD || id == C.GX_VIEW_SKY || id == C.GX_VIEW_TRANSLUCENT {
		projection = render.JitterProjection(projection, d.temporalJitter)
	}
	if bool(C.bgfx_get_caps().homogeneousDepth) {
		toHomogeneous := render.M4{1, 0, 0, 0, 0, 1, 0, 0, 0, 0, 2, 0, 0, 0, -1, 1}
		projection = projection.Mul(toHomogeneous)
	}
	C.bgfx_set_view_mode(id, C.BGFX_VIEW_MODE_SEQUENTIAL)
	C.bgfx_set_view_transform(id, unsafe.Pointer(&view[0]), unsafe.Pointer(&projection[0]))
}

type StaticMaterial struct {
	Texture    *Texture
	Lightmap   *Texture
	AlphaRef   float32
	CorpseFade float32
	CullBack   bool
	Blend      bool
	Additive   bool
	Sky        bool
	Clamp      bool
	Unlit      bool
	NoFog      bool
	// Bones holds three vec4 columns per bone for a mesh with a skin stream.
	Bones    *BonePalette
	LightDir render.V3
	Ambient  float32
}

func (p *StaticModels) Draw(mesh *Mesh, material StaticMaterial, model render.M4) error {
	if mesh == nil || mesh.count == 0 || material.Texture == nil || material.Texture.handle.idx == invalidHandle {
		return fmt.Errorf("invalid bgfx model")
	}
	p.draw(mesh, material, model, [4]float32{1, 1, 1, 1}, 0, nil, nil)
	return nil
}

func (p *StaticModels) worldView() C.bgfx_view_id_t {
	if p.translucent {
		return C.GX_VIEW_TRANSLUCENT
	}
	return p.device.worldView()
}

func (p *StaticModels) draw(mesh *Mesh, material StaticMaterial, model render.M4, tint [4]float32, blend C.uint64_t,
	tvb *C.bgfx_transient_vertex_buffer_t, tib *C.bgfx_transient_index_buffer_t) {
	light := [4]C.float{C.float(material.LightDir[0]), C.float(material.LightDir[1]), C.float(material.LightDir[2]), C.float(material.Ambient)}
	settings := [4]C.float{C.float(material.AlphaRef), 0, 0, C.float(material.CorpseFade)}
	if material.Unlit {
		settings[2] = 1
	}
	lightmap := material.Texture.handle
	if material.Lightmap != nil {
		settings[1] = 1
		lightmap = material.Lightmap.handle
	}
	view, reversed := p.worldView(), p.device.reverseDepth
	if material.Sky {
		view = p.device.skyView()
	}
	if p.portrait {
		view, reversed = C.GX_VIEW_PORTRAIT, false
	} else if p.equipment != 0 {
		view, reversed = p.equipment, false
		if !material.Blend && blend == 0 {
			settings[1] = -1 // composite surviving fragments as opaque coverage
		}
	}
	if p.actorOpacity > 0 && p.actorOpacity < 1 {
		settings[1] = -1
		tint[3] *= p.actorOpacity
		blend = C.gx_actor_blend()
	}
	program := p.program
	skin := C.bgfx_vertex_buffer_handle_t{idx: invalidHandle}
	var bones *C.float
	var boneRows C.uint16_t
	if material.Bones != nil && len(material.Bones.Data) != 0 && mesh.skin.idx != invalidHandle && p.skinProgram.idx != invalidHandle {
		program, skin = p.skinProgram, mesh.skin
		bones, boneRows = (*C.float)(unsafe.Pointer(&material.Bones.Data[0])), C.uint16_t(len(material.Bones.Data)/4)
	}
	submit := func(view C.bgfx_view_id_t) {
		C.gx_mesh_submit(view, program, mesh.vertices, mesh.pose, mesh.indices, 0, C.uint32_t(mesh.count),
			p.sampler, material.Texture.handle, p.light, p.material, p.lmSampler, lightmap,
			(*C.float)(unsafe.Pointer(&model[0])), &light[0], &settings[0], C.bool(material.CullBack), C.bool(material.Blend), C.bool(reversed), C.bool(material.Sky), material.Texture.meshSampler(material.Clamp), C.bool(material.Additive), C.bool(view == C.GX_VIEW_REFLECTION && !p.device.waterTransmission), p.tint, (*C.float)(unsafe.Pointer(&tint[0])), blend, tvb, tib, &p.device.fog[0], p.device.fogForView(view), C.bool(material.NoFog), nil, 0,
			skin, p.bones, bones, boneRows)
	}
	if p.reflectionOnly {
		submit(C.GX_VIEW_REFLECTION)
		return
	}
	submit(view)
	if p.reflectActor && view == C.GX_VIEW_WORLD {
		submit(C.GX_VIEW_REFLECTION)
	}
	if p.shadowCaster && !material.Blend {
		reversed = false
		settings[1] = -1
		submit(p.shadowView)
	}
}

// DrawGroundItem submits an unlit, alpha-tested drop in both world views.
func (p *StaticModels) DrawGroundItem(mesh *Mesh, texture *Texture, matrix render.M4, brightness float32) {
	pass := *p
	pass.reflectActor = p.device.waterCaptureScheduled
	pass.draw(mesh, StaticMaterial{Texture: texture, AlphaRef: .5, Unlit: true},
		matrix, [4]float32{brightness, brightness, brightness, 1}, 0, nil, nil)
}

// DrawEffectMesh submits one transient unlit world effect batch.
func (p *StaticModels) DrawEffectMesh(vertices []render.Vertex, indices []uint32, texture *Texture, tint [4]float32, source, destination int32) error {
	if len(indices) == 0 {
		return nil
	}
	return p.drawEffect(nil, vertices, indices, StaticMaterial{Texture: texture, AlphaRef: -1, Unlit: true, Clamp: true},
		render.Identity(), tint, source, destination)
}

func (p *StaticModels) drawEffect(mesh *Mesh, vertices []render.Vertex, indices []uint32, material StaticMaterial,
	matrix render.M4, tint [4]float32, source, destination int32) error {
	material.NoFog = true
	blend := C.gx_eft_blend(C.int32_t(source), C.int32_t(destination), C.bool(p.equipment != 0))
	if blend == 0 {
		return nil
	}
	if mesh != nil {
		p.draw(mesh, material, matrix, tint, blend, nil, nil)
		return nil
	}
	var layout C.bgfx_vertex_layout_t
	C.gx_mesh_layout(&layout)
	var tvb C.bgfx_transient_vertex_buffer_t
	var tib C.bgfx_transient_index_buffer_t
	if !bool(C.bgfx_alloc_transient_buffers(&tvb, &layout, C.uint32_t(len(vertices)), &tib, C.uint32_t(len(indices)), true)) {
		return fmt.Errorf("bgfx transient effect buffers are full")
	}
	copy(unsafe.Slice((*render.Vertex)(unsafe.Pointer(tvb.data)), len(vertices)), vertices)
	copy(unsafe.Slice((*uint32)(unsafe.Pointer(tib.data)), len(indices)), indices)
	geometry := Mesh{count: uint32(len(indices))}
	p.draw(&geometry, material, matrix, tint, blend, &tvb, &tib)
	return nil
}

type particleInstance struct {
	world render.M4
	color [4]float32
}

type ParticleBatches struct {
	program C.bgfx_program_handle_t
}

func (d *Device) NewParticleBatches(vs, fs []byte) (*ParticleBatches, error) {
	program, err := createProgram(vs, fs)
	if err != nil {
		return nil, err
	}
	return &ParticleBatches{program: program}, nil
}

func (b *ParticleBatches) Close() {
	if b != nil && b.program.idx != invalidHandle {
		C.bgfx_destroy_program(b.program)
		b.program.idx = invalidHandle
	}
}

// draw batches only consecutive identical geometry and material to retain native blending order.
func (b *ParticleBatches) draw(pass *StaticModels, mesh *Mesh, material StaticMaterial,
	source, destination int32, instances []particleInstance) error {
	material.NoFog = true
	blend := C.gx_eft_blend(C.int32_t(source), C.int32_t(destination), C.bool(pass.equipment != 0))
	if blend == 0 {
		return nil
	}
	const stride = C.uint16_t(unsafe.Sizeof(particleInstance{}))
	if len(instances) > 1 {
		count := C.uint32_t(len(instances))
		if C.bgfx_get_avail_instance_data_buffer(count, stride) == count {
			var buffer C.bgfx_instance_data_buffer_t
			C.bgfx_alloc_instance_data_buffer(&buffer, count, stride)
			copy(unsafe.Slice((*particleInstance)(unsafe.Pointer(buffer.data)), len(instances)), instances)
			view, reversed := pass.worldView(), pass.device.reverseDepth
			if pass.equipment != 0 {
				view, reversed = pass.equipment, false
			}
			C.gx_particle_submit(view, b.program, mesh.vertices, mesh.indices, C.uint32_t(mesh.count),
				pass.sampler, material.Texture.handle, &buffer, count, material.Texture.meshSampler(material.Clamp), C.bool(reversed), blend,
				&pass.device.fog[0], pass.device.fogForView(view))
			return nil
		}
	}
	for _, instance := range instances {
		pass.draw(mesh, material, instance.world, instance.color, blend, nil, nil)
	}
	return nil
}
