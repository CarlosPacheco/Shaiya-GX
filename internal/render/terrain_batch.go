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

	s.vulkanTerrainRanges = append(s.vulkanTerrainRanges[:0], ranges...)
	return
}

func (s *Scene3D) drawTerrainRanges(m *Mesh, layer TerrainSplat, light, layerBlocks *Texture, first bool, count int) {
	if m == nil || m.Count == 0 || count == 0 {
		return
	}

	s.queueVulkanTerrain(m, layer, light, layerBlocks, first, s.vulkanTerrainRanges[:count])
	return
}

// DrawTerrainRange is also used to compare grouped rendering against the
// original per-cell traversal.
func (s *Scene3D) DrawTerrainRange(m *Mesh, layer TerrainSplat, light, layerBlocks *Texture, first bool, r TerrainRange) {
	if m == nil || r.Count == 0 {
		return
	}

	s.queueVulkanTerrain(m, layer, light, layerBlocks, first, []TerrainRange{r})
	return
}
