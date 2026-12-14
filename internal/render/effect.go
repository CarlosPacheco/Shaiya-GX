package render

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
}

// BeginEffects establishes state common to consecutive transparent EFT draws.
// Material changes keep their original order; no depth is written.
func (s *Scene3D) BeginEffects() {
	s.Begin()
	if s.UsesDX11() {
		s.effectPass.active = s.dx11EffectQueue != nil
		return
	}

	s.effectPass.active = s.vulkanFrame.Device().SupportsEffectBatches()
	if s.effectPass.active {
		s.vulkanEffects.geometry.Trim()
	}
	return
}

func (s *Scene3D) EndEffects() {

	s.flushVulkanEffects()
	if s.UsesDX11() {
		s.flushDX11Effects()
		s.effectPass = effectPassState{}
		s.End()
		return
	}
	s.effectPass = effectPassState{}
	s.End()
	return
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
	if s.UsesDX11() {
		if s.queueDX11Effects(m, t, worlds, colors, source, destination, !clamp) {
			return
		}
		s.submitDX11Instances(m, t, worlds, colors, dx11ModelStyle{
			tint: [4]float32{1, 1, 1, 1}, alphaRef: -1, effect: true,
			effectSource: source, effectDestination: destination, effectRepeat: !clamp,
		})
		return
	}

	if s.queueVulkanPackedEffect(m, t, worlds, colors, src, dst, !clamp, nil) {
		return
	}
	previous := t.repeat
	t.repeat = !clamp
	s.queueVulkanTinted(m, nil, nil, worlds, colors, vulkanEffectStyle(t, colors[0], src, dst))
	t.repeat = previous
	return
}

// DrawGroundItems uses the native unlit texture-factor colour while retaining
// scene fog and depth. Independent factors share a single instanced draw.
func (s *Scene3D) DrawGroundItems(m *Mesh, t *Texture, worlds []M4, colors [][4]float32) {
	if m == nil || m.Count == 0 || t == nil || len(worlds) == 0 || len(worlds) != len(colors) {
		return
	}
	worlds, colors = s.visibleEffectInstances(m, worlds, colors)
	if len(worlds) == 0 {
		return
	}
	if s.UsesDX11() {
		s.submitDX11Instances(m, t, worlds, colors,
			dx11ModelStyle{tint: [4]float32{1, 1, 1, 1}, alphaRef: .5})
		return
	}

	style := vulkanSceneStyle{mode: 8, alphaRef: .5}
	style.textures[0] = t
	s.queueVulkanTinted(m, nil, nil, worlds, colors, style)
	return
}

// DrawEffectMesh shares one GPU stream across every 3DE particle and cast.
func (s *Scene3D) DrawEffectMesh(vertices []Vertex, indices []uint32, t *Texture, world M4, color [4]float32, source, destination int32) {

	s.DrawEffectMeshBatch(vertices, indices, t, []M4{world}, [][4]float32{color}, source, destination)
	return
}

// DrawEffectMeshBatch shares one sampled 3DE pose among consecutive
// particles, preserving their order and individual transforms and colors.
func (s *Scene3D) DrawEffectMeshBatch(vertices []Vertex, indices []uint32, t *Texture, worlds []M4, colors [][4]float32, source, destination int32) {
	if len(worlds) == 0 || len(worlds) != len(colors) {
		return
	}
	if s.UsesDX11() {
		if s.dx11Error != nil || t == nil || len(vertices) == 0 || len(indices) == 0 {
			return
		}
		mesh, err := s.dx11Mesh(vertices, indices)
		if err != nil {
			s.dx11Error = err
			return
		}
		defer mesh.Delete()
		s.flushDX11Effects()
		active := s.effectPass.active
		s.effectPass.active = false
		s.DrawEffectBatch(mesh, t, worlds, colors, source, destination)
		s.effectPass.active = active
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
		t.repeat = true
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
	return
}

// EFTBlend follows the authored catalog at Game.exe 0x6ccc34, not D3D enums.
func EFTBlend(source, destination int32) (uint32, uint32, bool) {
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
	src, dst, ok := EFTBlend(source, destination)
	return ok && src == blendSrcAlpha && (dst == blendOne || dst == blendOneMinusSrcAlpha)
}

// DrawEffect renders texture * vertex-equivalent tint, depth tested without
// depth writes (0x55cb10, native_effect_ports.cpp and native_controller_state.cpp).
func (s *Scene3D) DrawEffect(m *Mesh, t *Texture, world M4, color [4]float32, source, destination int32, clampTexture ...bool) {
	s.drawEffect(m, t, world, color, source, destination, len(clampTexture) != 0 && clampTexture[0], false)
}

func (s *Scene3D) drawEffect(m *Mesh, t *Texture, world M4, color [4]float32, source, destination int32, clamp, checked bool) {
	src, dst, ok := EFTBlend(source, destination)
	if !ok || t == nil || m == nil || m.Count == 0 || (!checked && s.meshOccluded(m, world)) {
		return
	}
	if s.UsesDX11() {
		if s.queueDX11Effects(m, t, []M4{world}, [][4]float32{color}, source, destination, !clamp) {
			return
		}
		s.submitDX11Model(m, t, world, dx11ModelStyle{
			tint: color, alphaRef: -1, effect: true,
			effectSource: source, effectDestination: destination, effectRepeat: !clamp,
		})
		return
	}

	s.drawVulkanEffect(m, t, world, color, src, dst, clamp)
	return
}

func (s *Scene3D) queueDX11Effects(mesh *Mesh, texture *Texture, worlds []M4, colors [][4]float32, source, destination int32, repeat bool) bool {
	if !s.effectPass.active || s.dx11Error != nil {
		return false
	}
	if s.dx11EffectQueue(s, mesh, texture, worlds, colors, source, destination, repeat) {
		return true
	}
	s.flushDX11Effects()
	return false
}

func (s *Scene3D) flushDX11Effects() {
	if s.effectPass.active {
		s.dx11EffectFlush(s)
	}
}
