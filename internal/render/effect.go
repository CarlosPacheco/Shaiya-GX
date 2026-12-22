package render

import "github.com/Spelunkern/Shaiya-GX/internal/render/gl"

// Blend factors named by EFT materials; vulkanBlendFactor maps them.
const (
	blendZero             uint32 = 0
	blendOne              uint32 = 1
	blendSrcColor         uint32 = 0x0300
	blendOneMinusSrcColor uint32 = 0x0301
	blendSrcAlpha         uint32 = 0x0302
	blendOneMinusSrcAlpha uint32 = 0x0303
	blendDstAlpha         uint32 = 0x0304
	blendOneMinusDstAlpha uint32 = 0x0305
	blendDstColor         uint32 = 0x0306
	blendOneMinusDstColor uint32 = 0x0307
	blendSrcAlphaSaturate uint32 = 0x0308
)

type effectPassState struct {
	active bool

	// OpenGL 3.3 state.
	repeat  bool
	src     uint32
	dst     uint32
	texture *Texture
}

// BeginEffects establishes state common to consecutive transparent EFT draws.
// Material changes keep their original order; no depth is written.
func (s *Scene3D) BeginEffects() {
	if gl.Active() {
		s.BeginEffectsGL()
		return
	}
	s.Begin()

	s.effectPass.active = s.vulkanFrame.Device().SupportsEffectBatches()
	if s.effectPass.active {
		s.vulkanEffects.geometry.Trim()
	}
}

func (s *Scene3D) EndEffects() {
	if gl.Active() {
		s.endEffectsGL()
		return
	}
	s.flushVulkanEffects()
	s.effectPass = effectPassState{}
	s.End()
}

// DrawEffectBatch preserves particle order within one emitter while sharing
// geometry, material and draw call; each instance has its own tint.
func (s *Scene3D) DrawEffectBatch(m *Mesh, t *Texture, worlds []M4, colors [][4]float32, source, destination int32, clampTexture ...bool) {
	s.drawEffectBatch(m, t, worlds, colors, source, destination, len(clampTexture) != 0 && clampTexture[0], false)
}

// DrawVisibleEffectBatch submits instances already filtered against this pass.
func (s *Scene3D) DrawVisibleEffectBatch(m *Mesh, t *Texture, worlds []M4, colors [][4]float32, source, destination int32, clamp bool) {
	if len(worlds) == 1 && len(colors) == 1 {
		s.drawEffect(m, t, worlds[0], colors[0], source, destination, clamp, true)
		return
	}
	s.drawEffectBatch(m, t, worlds, colors, source, destination, clamp, true)
}

func (s *Scene3D) drawEffectBatch(m *Mesh, t *Texture, worlds []M4, colors [][4]float32, source, destination int32, clamp, checked bool) {
	if gl.Active() {
		s.drawEffectBatchGL(m, t, worlds, colors, source, destination, clamp, checked)
		return
	}
	src, dst, ok := EFTBlend(source, destination)
	if !ok || t == nil || m == nil || m.Count == 0 || len(worlds) == 0 || len(worlds) != len(colors) {
		return
	}
	if !checked {
		worlds, colors = s.visibleEffectInstances(m, worlds, colors)
		if len(worlds) == 0 {
			return
		}
	}

	if s.queueVulkanPackedEffect(m, t, worlds, colors, src, dst, !clamp, nil) {
		return
	}
	previous := t.repeat
	t.repeat = !clamp
	s.queueVulkanTinted(m, nil, nil, worlds, colors, vulkanEffectStyle(t, colors[0], src, dst))
	t.repeat = previous
}

// DrawGroundItems uses the native unlit texture-factor colour while retaining
// scene fog and depth. Independent factors share a single instanced draw.
func (s *Scene3D) DrawGroundItems(m *Mesh, t *Texture, worlds []M4, colors [][4]float32) {
	if gl.Active() {
		s.DrawGroundItemsGL(m, t, worlds, colors)
		return
	}
	if m == nil || m.Count == 0 || t == nil || len(worlds) == 0 || len(worlds) != len(colors) {
		return
	}
	worlds, colors = s.visibleEffectInstances(m, worlds, colors)
	if len(worlds) == 0 {
		return
	}

	style := vulkanSceneStyle{mode: 8, alphaRef: .5}
	style.textures[0] = t
	s.queueVulkanTinted(m, nil, nil, worlds, colors, style)
}

// DrawEffectMesh shares one GPU stream across every 3DE particle and cast.
func (s *Scene3D) DrawEffectMesh(vertices []Vertex, indices []uint32, t *Texture, world M4, color [4]float32, source, destination int32) {
	s.DrawEffectMeshBatch(vertices, indices, t, []M4{world}, [][4]float32{color}, source, destination)
}

// DrawEffectMeshClamped draws one mesh with the chosen texture addressing.
func (s *Scene3D) DrawEffectMeshClamped(vertices []Vertex, indices []uint32, t *Texture, world M4, color [4]float32, source, destination int32, clamp bool) {
	s.drawEffectMesh(vertices, indices, t, []M4{world}, [][4]float32{color}, source, destination, clamp)
}

// DrawEffectMeshBatch shares one sampled 3DE pose among consecutive
// particles, preserving their order and individual transforms and colors.
func (s *Scene3D) DrawEffectMeshBatch(vertices []Vertex, indices []uint32, t *Texture, worlds []M4, colors [][4]float32, source, destination int32) {
	s.drawEffectMesh(vertices, indices, t, worlds, colors, source, destination, false)
}

func (s *Scene3D) drawEffectMesh(vertices []Vertex, indices []uint32, t *Texture, worlds []M4, colors [][4]float32, source, destination int32, clamp bool) {
	if len(worlds) == 0 || len(worlds) != len(colors) {
		return
	}
	if gl.Active() {
		s.drawEffectMeshGL(vertices, indices, t, worlds, colors, source, destination, clamp)
		return
	}

	src, dst, ok := EFTBlend(source, destination)
	if !ok || t == nil || len(vertices) == 0 || len(indices) == 0 {
		return
	}
	s.flushVulkanEffects()
	if len(worlds) == 1 || s.vulkanFrame.Device().SupportsInstanceColor() {
		var shape Mesh
		shape.updateBounds(vertices)
		worlds, colors = s.visibleEffectInstances(&shape, worlds, colors)
		previous := t.repeat
		t.repeat = !clamp
		s.queueVulkanTinted(nil, vertices, indices, worlds, colors, vulkanEffectStyle(t, [4]float32{}, src, dst))
		t.repeat = previous
		return
	}
	mesh, err := NewVulkanMesh(s.vulkanFrame.Device(), vertices, indices)
	if err != nil {
		s.vulkanFrame.RecordError(err)
		return
	}
	defer mesh.Delete()
	s.DrawEffectBatch(mesh, t, worlds, colors, source, destination)
}

// EFTBlend follows the authored catalog at Game.exe 0x6ccc34, not D3D enums.
func EFTBlend(source, destination int32) (uint32, uint32, bool) {
	if gl.Active() {
		return EFTBlendGL(source, destination)
	}
	f := [...]uint32{blendZero, blendOne, blendSrcColor, blendOneMinusSrcColor, blendSrcAlpha, blendOneMinusSrcAlpha, blendDstAlpha, blendOneMinusDstAlpha, blendDstColor, blendOneMinusDstColor, blendSrcAlphaSaturate, blendSrcAlpha, blendOneMinusSrcAlpha}
	if source < 0 || source >= int32(len(f)) || destination < 0 || destination >= int32(len(f)) {
		return 0, 0, false
	}
	s, d := f[source], f[destination]
	if source == 11 {
		d = blendOneMinusSrcAlpha
	} else if source == 12 {
		d = blendSrcAlpha
	}
	return s, d, true
}

// EffectZeroAlphaIsInvisible reports whether a zero-alpha fragment contributes
// nothing and preserves the destination under the authored blend mode.
func EffectZeroAlphaIsInvisible(source, destination int32) bool {
	if gl.Active() {
		return EffectZeroAlphaIsInvisibleGL(source, destination)
	}
	src, dst, ok := EFTBlend(source, destination)
	return ok && src == blendSrcAlpha && (dst == blendOne || dst == blendOneMinusSrcAlpha)
}

// DrawEffect renders texture * vertex-equivalent tint, depth tested without
// depth writes (0x55cb10, native_effect_ports.cpp and native_controller_state.cpp).
func (s *Scene3D) DrawEffect(m *Mesh, t *Texture, world M4, color [4]float32, source, destination int32, clampTexture ...bool) {
	s.drawEffect(m, t, world, color, source, destination, len(clampTexture) != 0 && clampTexture[0], false)
}

func (s *Scene3D) drawEffect(m *Mesh, t *Texture, world M4, color [4]float32, source, destination int32, clamp, checked bool) {
	if gl.Active() {
		s.drawEffectGL(m, t, world, color, source, destination, clamp, checked)
		return
	}
	src, dst, ok := EFTBlend(source, destination)
	if !ok || t == nil || m == nil || m.Count == 0 || (!checked && s.meshOccluded(m, world)) {
		return
	}

	s.drawVulkanEffect(m, t, world, color, src, dst, clamp)
}
