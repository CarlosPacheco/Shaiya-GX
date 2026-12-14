package render

import (
	"github.com/Spelunkern/Shaiya-GX/internal/render/vulkan"
)

func (s *Scene3D) DrawWorldModel(m *Mesh, t *Texture, world M4, alphaRef float32) {
	if s.UsesDX11() {
		if !s.meshOccluded(m, world) {
			s.DrawVisibleWorldModel(m, t, world, alphaRef)
		}
		return
	}
	if m != nil && !s.meshOccluded(m, world) {
		s.DrawVisibleWorldModel(m, t, world, alphaRef)
	}
}

// DrawVisibleWorldModel accepts geometry already tested against its mesh bounds.
func (s *Scene3D) DrawVisibleWorldModel(m *Mesh, t *Texture, world M4, alphaRef float32) {
	if s.UsesDX11() {
		s.submitDX11Model(m, t, world, dx11ModelStyle{tint: [4]float32{1, 1, 1, 1}, alphaRef: alphaRef, lit: true, cullBack: m != nil && m.CullBack})
		return
	}
	s.drawVulkanModel(m, t, world, alphaRef, false, true, m != nil && m.CullBack)
}

func (s *Scene3D) WorldMeshHidden(m *Mesh, world M4) bool { return s.meshOccluded(m, world) }

func (s *Scene3D) DrawWorldInstanced(m *Mesh, t *Texture, alphaRef float32) {
	if s.UsesDX11() {
		s.submitDX11Instances(m, t, s.dx11Instances, nil,
			dx11ModelStyle{tint: [4]float32{1, 1, 1, 1}, alphaRef: alphaRef, lit: true, cullBack: m != nil && m.CullBack})
		return
	}
	s.drawVulkanInstances(m, t, alphaRef, m != nil && m.CullBack)
}

// BeginTranslucentWorldModels uses the WLD blended pass state, with depth
// testing against the opaque scene and no alpha test or depth writes.
func (s *Scene3D) BeginTranslucentWorldModels() {
	s.Begin()

}

func (s *Scene3D) DrawTranslucentWorldModel(m *Mesh, t *Texture, worlds []M4, lit bool) {
	if m == nil || m.Count == 0 || len(worlds) == 0 {
		return
	}
	if s.UsesDX11() {
		s.submitDX11Instances(m, t, worlds, nil,
			dx11ModelStyle{tint: [4]float32{1, 1, 1, 1}, alphaRef: -1, blend: true, lit: lit})
		return
	}

	style := vulkanSceneStyle{alphaRef: -1, lit: lit, blend: vulkan.MeshAlpha, noDepthWrite: true}
	style.textures[0] = t
	s.queueVulkanInstances(m, worlds, style)
}

func (s *Scene3D) EndTranslucentWorldModels() {
}
