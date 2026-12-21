package render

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
}

func (p *CrowdPalettes) Reset() {
	p.Matrices = p.Matrices[:0]
}

func (p *CrowdPalettes) Delete() {

	*p = CrowdPalettes{}
}

func (s *Scene3D) CrowdSkinInstance(world M4) SkinInstance {
	view := s.modelView(world)
	return SkinInstance{World: world, View: view, Projection: view.Mul(s.depthProjection(s.Proj))}
}

// DrawCrowd preserves independent skeletal palettes while sharing material and
// draw state. Callers queue only opaque or alpha-tested world characters.
func (k *Skinner) DrawCrowd(s *Scene3D, groups []SkinGroup, instances []SkinInstance, palettes *CrowdPalettes, ambient float32) int {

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

	return 1 << 20, 1 << 14
}
