package render

import "github.com/Spelunkern/Shaiya-GX/internal/render/gl"
import (
	"math"

	"github.com/Spelunkern/Shaiya-GX/internal/render/vulkan"
)

type terrainHalo struct {
	texture   *Texture
	center    V3
	projector M4

	// OpenGL 3.3 state.
	program    uint32
	uViewProj  int32
	uProjector int32
	uView      int32
	uClipPlane int32
	uArea      int32
	uFogRange  int32
	tried      bool
}

// SetTerrainHalo projects the original light texture from the fixed EP5.4
// offset (0x549130). The input position is at the character's feet.
func (s *Scene3D) SetTerrainHalo(texture *Texture, feet V3) {
	if gl.Active() {
		s.SetTerrainHaloGL(texture, feet)
		return
	}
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
	return s.terrainHalo.texture != nil && (s.UsesVulkan() || gl.Active() && s.terrainHalo.program != 0)
}

// Redraw resident terrain cells with the same depth as the base terrain pass.
// The small receiver bounds keep distant slopes out of the projection.
func (s *Scene3D) drawTerrainHalo(m *Mesh, ranges int) {
	if gl.Active() {
		s.drawTerrainHaloGL(m, ranges)
		return
	}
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
