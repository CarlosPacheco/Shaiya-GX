package render

import "github.com/Spelunkern/Shaiya-GX/internal/render/gl"
import (
	"unsafe"

	"github.com/Spelunkern/Shaiya-GX/internal/render/vulkan"
)

type SkinInstance = vulkan.SkinInstance

// M4 and Vulkan's packed palettes both store 16 floats per matrix.
func skinPaletteMatrices(matrices []M4) [][16]float32 {
	return unsafe.Slice((*[16]float32)(unsafe.Pointer(unsafe.SliceData(matrices))), len(matrices))
}

type SkinGroup struct {
	Mesh     *SkinMesh
	Texture  *Texture
	AlphaRef float32
	Unlit    bool
	TwoSided bool
	First    int
	Count    int
}

// CrowdPalettes owns the append-only bone buffer used by the scene's camera
// passes. Reset starts a new store before subsequent draw calls use it.
type CrowdPalettes struct {
	Matrices []M4

	// OpenGL 3.3 state.
	atlas    vertexTexels
	buffer   uint32
	capacity int
	uploaded int
}

func (p *CrowdPalettes) Reset() {
	p.Matrices = p.Matrices[:0]
	p.uploaded = 0 // the GL atlas is uploaded again
}

func (p *CrowdPalettes) Delete() {
	if gl.Active() {
		p.DeleteGL()
		return
	}
	*p = CrowdPalettes{}
}

func (s *Scene3D) CrowdSkinInstance(world M4) SkinInstance {
	view := s.modelView(world)
	return SkinInstance{World: world, View: view, Projection: view.Mul(s.depthProjection(s.Proj))}
}

// DrawCrowd preserves independent skeletal palettes while sharing material and
// draw state. Callers queue only opaque or alpha-tested world characters.
func (k *Skinner) DrawCrowd(s *Scene3D, groups []SkinGroup, instances []SkinInstance, palettes *CrowdPalettes, ambient float32) int {
	if gl.Active() {
		return k.DrawCrowdGL(s, groups, instances, palettes, ambient)
	}
	if len(instances) == 0 {
		return 0
	}

	return s.drawVulkanSkinCrowd(groups, instances, palettes, ambient)
}

// RigidInstanceVisible applies the ordinary model's per-mesh occlusion test
// before a rigid attachment is added to an instanced draw.
func (s *Scene3D) RigidInstanceVisible(mesh *Mesh, world M4) bool {
	return !s.meshOccluded(mesh, world)
}

func (s *Scene3D) CrowdLimits() (paletteMatrices, instances int) {
	if gl.Active() {
		return s.CrowdLimitsGL()
	}

	return 1 << 20, 1 << 14
}
