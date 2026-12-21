package render

import (
	"math"

	"github.com/Spelunkern/Shaiya-GX/internal/render/vulkan"
)

type terrainHalo struct {
	texture   *Texture
	center    V3
	projector M4
}

// SetTerrainHalo projects the original light texture from the fixed EP5.4
// offset (0x549130). The input position is at the character's feet.
func (s *Scene3D) SetTerrainHalo(texture *Texture, feet V3) {

	h := &s.terrainHalo
	h.texture = texture
	if texture == nil {
		return
	}

	h.center = feet
	view := LookAtLH(feet.Add(V3{20, 50, 20}), feet, V3{0, 1, 0})
	h.projector = view.Mul(PerspectiveFovLH(math.Pi/4, 1.25, .1, 400))
}

func (s *Scene3D) HasTerrainHalo() bool {
	return s.terrainHalo.texture != nil && s.UsesVulkan()
}

// Redraw resident terrain cells with the same depth as the base terrain pass.
// The small receiver bounds keep distant slopes out of the projection.
func (s *Scene3D) drawTerrainHalo(m *Mesh, ranges int) {

	h := &s.terrainHalo
	if !s.HasTerrainHalo() || s.Shadow {
		return
	}
	const reach = 16
	x, z := h.center[0], h.center[2]
	if m.boundsValid && (m.maximum[0] < x-reach || m.minimum[0] > x+reach || m.maximum[2] < z-reach || m.minimum[2] > z+reach) {
		return
	}

	style := vulkanSceneStyle{
		mode: 12, projector: h.projector, tint: [4]float32{x, z, reach, reach},
		blend: vulkan.MeshAdditive, depthEqual: true, noDepthWrite: true,
	}
	style.textures[0] = h.texture
	s.queueVulkanRanges(m, Identity(), style, s.vulkanTerrainRanges[:ranges])
}
