package render

import (
	"github.com/Spelunkern/Shaiya-GX/internal/render/gl"
	"github.com/Spelunkern/Shaiya-GX/internal/render/vulkan"
)

func beginModelFaces(cullBack bool) bool {
	if !cullBack {
		gl.Disable(gl.CULL_FACE)
		gl.FrontFace(gl.CCW)
		return false
	}
	gl.Enable(gl.CULL_FACE)
	gl.FrontFace(gl.CW)
	gl.CullFace(gl.BACK)
	return true
}

func endModelFaces(culled bool) {
	if culled {
		gl.Disable(gl.CULL_FACE)
		gl.FrontFace(gl.CCW)
	}
}

func (s *Scene3D) BeginTranslucentWorldModelsGL() {
	s.Begin()
	if s.UsesDX11() || s.UsesVulkan() {
		return
	}
	gl.Uniform1i(s.uMode, 0)
	gl.Uniform1f(s.uRef, -1)
	s.blend(true)
	gl.DepthMask(false)
}

func (s *Scene3D) DrawTranslucentWorldModelGL(m *Mesh, t *Texture, worlds []M4, lit bool) {
	if m == nil || m.Count == 0 || len(worlds) == 0 {
		return
	}
	
	if s.UsesVulkan() {
		style := vulkanSceneStyle{alphaRef: -1, lit: lit, blend: vulkan.MeshAlpha, noDepthWrite: true}
		style.textures[0] = t
		s.queueVulkanInstances(m, worlds, style)
		return
	}
	lighting := int32(0)
	if lit {
		lighting = 1
	}
	gl.Uniform1i(s.uLit, lighting)
	bindDiffuse(t)
	if len(worlds) == 1 {
		s.setWorld(worlds[0])
		m.Draw()
		return
	}
	s.SetInstances(worlds)
	gl.Uniform1i(s.uInstanced, 1)
	s.drawInstances(m)
}

func (s *Scene3D) EndTranslucentWorldModelsGL() {
	if s.UsesDX11() || s.UsesVulkan() {
		return
	}
	gl.DepthMask(true)
	s.blend(false)
}

// Only proven coincident front/back sheets are culled. Ordinary unpaired
// sheets stay two-sided, including cutout vegetation and thin decorations.
func beginWorldFaces(m *Mesh) bool {
	return beginModelFaces(m != nil && m.CullBack)
}
