package render

import (
	"github.com/Spelunkern/Shaiya-GX/internal/render/gl"
)

func (s *Scene3D) BeginEffectsGL() {
	s.Begin()
	
	if s.UsesVulkan() {
		s.effectPass.active = s.vulkanFrame.Device().SupportsEffectBatches()
		if s.effectPass.active {
			s.vulkanEffects.geometry.Trim()
		}
		return
	}
	s.effectPass = effectPassState{active: true, src: ^uint32(0), dst: ^uint32(0)}
	gl.Uniform1i(s.uMode, 3)
	gl.Uniform1i(s.uLit, 0)
	gl.Uniform2f(s.uUVOff, 0, 0)
	gl.Enable(gl.BLEND)
	gl.DepthMask(false)
}

func (s *Scene3D) effectMaterial(t *Texture, src, dst uint32, repeat bool) {
	p := &s.effectPass
	if !p.active {
		gl.Uniform1i(s.uMode, 3)
		gl.Uniform1i(s.uLit, 0)
		gl.Uniform2f(s.uUVOff, 0, 0)
		gl.Enable(gl.BLEND)
		gl.BlendFunc(src, dst)
		gl.DepthMask(false)
		t.SetWrap(repeat)
		gl.BindTextureUnit(0, t.ID)
		return
	}
	s.effectBlend(src, dst)
	if p.texture == t && p.repeat == repeat {
		return
	}
	if p.texture != t {
		if p.texture != nil && p.repeat {
			p.texture.SetWrap(false)
		}
		gl.BindTextureUnit(0, t.ID)
	}
	t.SetWrap(repeat)
	p.texture, p.repeat = t, repeat
}

func (s *Scene3D) effectBlend(src, dst uint32) {
	p := &s.effectPass
	if p.src != src || p.dst != dst {
		gl.BlendFunc(src, dst)
		p.src, p.dst = src, dst
	}
}

func (s *Scene3D) drawEffectBatchGL(m *Mesh, t *Texture, worlds []M4, colors [][4]float32, source, destination int32, clamp, checked bool) {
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
	
	if s.UsesVulkan() {
		if s.queueVulkanPackedEffect(m, t, worlds, colors, src, dst, !clamp, nil) {
			return
		}
		previous := t.repeat
		t.repeat = !clamp
		s.queueVulkanTinted(m, nil, nil, worlds, colors, vulkanEffectStyle(t, colors[0], src, dst))
		t.repeat = previous
		return
	}
	if !s.supportsInstanceColors(len(worlds)) {
		for i, world := range worlds {
			s.drawEffect(m, t, world, colors[i], source, destination, clamp, true)
		}
		return
	}
	repeat := !clamp
	if s.queueEffect(m, t, worlds, colors, nil, nil, src, dst, repeat) {
		return
	}
	s.flushEffectQueue()
	s.uploadInstances(worlds, colors)
	gl.Uniform1i(s.uInstanced, 1)
	gl.Uniform4f(s.uTint, 1, 1, 1, 1)
	s.effectMaterial(t, src, dst, repeat)
	s.drawInstances(m)
	if !s.effectPass.active {
		t.SetWrap(false)
	}
	gl.Uniform1i(s.uInstanceColorOffset, 0)
}

func (s *Scene3D) DrawGroundItemsGL(m *Mesh, t *Texture, worlds []M4, colors [][4]float32) {
	if m == nil || m.Count == 0 || t == nil || len(worlds) == 0 || len(worlds) != len(colors) {
		return
	}
	worlds, colors = s.visibleEffectInstances(m, worlds, colors)
	if len(worlds) == 0 {
		return
	}
	
	if s.UsesVulkan() {
		style := vulkanSceneStyle{mode: 8, alphaRef: .5}
		style.textures[0] = t
		s.queueVulkanTinted(m, nil, nil, worlds, colors, style)
		return
	}
	gl.Uniform1i(s.uMode, 8)
	gl.Uniform1i(s.uLit, 0)
	gl.Uniform1f(s.uRef, .5)
	s.blend(false)
	gl.DepthMask(true)
	bindDiffuse(t)
	if !s.supportsInstanceColors(len(worlds)) {
		for i, world := range worlds {
			s.setWorld(world)
			gl.Uniform4fv(s.uTint, 1, &colors[i][0])
			m.Draw()
		}
		return
	}
	s.uploadInstances(worlds, colors)
	gl.Uniform1i(s.uInstanced, 1)
	gl.Uniform4f(s.uTint, 1, 1, 1, 1)
	s.drawInstances(m)
	gl.Uniform1i(s.uInstanceColorOffset, 0)
}

func EFTBlendGL(source, destination int32) (uint32, uint32, bool) {
	f := [...]uint32{gl.ZERO, gl.ONE, gl.SRC_COLOR, gl.ONE_MINUS_SRC_COLOR, gl.SRC_ALPHA, gl.ONE_MINUS_SRC_ALPHA, gl.DST_ALPHA, gl.ONE_MINUS_DST_ALPHA, gl.DST_COLOR, gl.ONE_MINUS_DST_COLOR, gl.SRC_ALPHA_SATURATE, gl.SRC_ALPHA, gl.ONE_MINUS_SRC_ALPHA}
	if source < 0 || source >= int32(len(f)) || destination < 0 || destination >= int32(len(f)) {
		return 0, 0, false
	}
	s, d := f[source], f[destination]
	if source == 11 {
		d = gl.ONE_MINUS_SRC_ALPHA
	} else if source == 12 {
		d = gl.SRC_ALPHA
	}
	return s, d, true
}

func EffectZeroAlphaIsInvisibleGL(source, destination int32) bool {
	src, dst, ok := EFTBlend(source, destination)
	return ok && src == gl.SRC_ALPHA && (dst == gl.ONE || dst == gl.ONE_MINUS_SRC_ALPHA)
}

func (s *Scene3D) drawEffectGL(m *Mesh, t *Texture, world M4, color [4]float32, source, destination int32, clamp, checked bool) {
	src, dst, ok := EFTBlend(source, destination)
	if !ok || t == nil || m == nil || m.Count == 0 || (!checked && s.meshOccluded(m, world)) {
		return
	}
	
	if s.UsesVulkan() {
		s.drawVulkanEffect(m, t, world, color, src, dst, clamp)
		return
	}
	repeat := !clamp
	if s.effectPass.active {
		if s.queueEffect(m, t, []M4{world}, [][4]float32{color}, nil, nil, src, dst, repeat) {
			return
		}
	}
	s.flushEffectQueue()
	s.setWorld(world)
	gl.Uniform4fv(s.uTint, 1, &color[0])
	s.effectMaterial(t, src, dst, repeat)
	m.Draw()
	if !s.effectPass.active {
		t.SetWrap(false)
	}
}

// drawEffectMeshGL streams one CPU-posed mesh and draws it for every instance.
func (s *Scene3D) drawEffectMeshGL(vertices []Vertex, indices []uint32, t *Texture, worlds []M4, colors [][4]float32, source, destination int32, clamp bool) {
	s.flushEffectQueue()
	if s.effectStream == nil {
		s.effectStream = NewStreamMesh()
	}
	s.effectStream.Stream(vertices, indices)
	if len(worlds) == 1 {
		s.drawEffect(s.effectStream, t, worlds[0], colors[0], source, destination, clamp, false)
	} else {
		s.drawEffectBatch(s.effectStream, t, worlds, colors, source, destination, clamp, false)
	}
}

// streamGL uploads CPU geometry to the shared stream mesh for an immediate draw.
func (s *Scene3D) streamGL(vertices []Vertex, indices []uint32) *Mesh {
	s.flushEffectQueue()
	if s.effectStream == nil {
		s.effectStream = NewStreamMesh()
	}
	s.effectStream.Stream(vertices, indices)
	return s.effectStream
}

// endEffectsGL draws whatever the pass still queues and restores the texture.
func (s *Scene3D) endEffectsGL() {
	s.flushEffectQueue()
	if s.effectPass.texture != nil && s.effectPass.repeat {
		s.effectPass.texture.SetWrap(false)
	}
	s.effectPass = effectPassState{}
	s.End()
}
