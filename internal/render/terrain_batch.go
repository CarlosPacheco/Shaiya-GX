package render

import (
	"github.com/Spelunkern/Shaiya-GX/internal/render/vulkan"
)

// TerrainRange identifies one cell in a shared indexed terrain mesh.
type TerrainRange = vulkan.MeshRange

type terrainCommand struct{ Count, Instances, First, BaseVertex, BaseInstance uint32 }

// SetTerrainRanges uploads a compact list of visible cells once, reused by
// each material layer of the same batch.
func (s *Scene3D) SetTerrainRanges(ranges []TerrainRange) {
	if s.dx11Terrain != nil {
		s.dx11Ranges = append(s.dx11Ranges[:0], ranges...)
		return
	}

	s.vulkanTerrainRanges = append(s.vulkanTerrainRanges[:0], ranges...)
	return
}

func (s *Scene3D) drawTerrainRanges(m *Mesh, layer TerrainSplat, light, layerBlocks *Texture, first bool, count int) {
	if m == nil || m.Count == 0 || count == 0 {
		return
	}
	if s.dx11Terrain != nil {
		s.submitDX11Terrain(m, layer, light, layerBlocks, first, s.dx11Ranges[:count])
		return
	}

	s.queueVulkanTerrain(m, layer, light, layerBlocks, first, s.vulkanTerrainRanges[:count])
	return
}

// DrawTerrainRange is also used to compare grouped rendering against the
// original per-cell traversal.
func (s *Scene3D) DrawTerrainRange(m *Mesh, layer TerrainSplat, light, layerBlocks *Texture, first bool, r TerrainRange) {
	if s.UsesDX11() {
		if m != nil && r.Count != 0 {
			s.submitDX11Terrain(m, layer, light, layerBlocks, first, []TerrainRange{r})
		}
		return
	}
	if m == nil || r.Count == 0 {
		return
	}

	s.queueVulkanTerrain(m, layer, light, layerBlocks, first, []TerrainRange{r})
	return
}
