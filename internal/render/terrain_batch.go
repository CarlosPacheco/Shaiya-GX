package render

import "github.com/Spelunkern/Shaiya-GX/internal/render/gl"
import (
	"github.com/Spelunkern/Shaiya-GX/internal/render/vulkan"
)

// TerrainRange identifies one cell in a shared indexed terrain mesh.
type TerrainRange = vulkan.MeshRange

// SetTerrainRanges uploads a compact list of visible cells once, reused by
// each material layer of the same batch.
func (s *Scene3D) SetTerrainRanges(ranges []TerrainRange) {
	if gl.Active() {
		s.SetTerrainRangesGL(ranges)
		return
	}
	s.vulkanTerrainRanges = append(s.vulkanTerrainRanges[:0], ranges...)
}

func (s *Scene3D) drawTerrainRanges(m *Mesh, layer TerrainSplat, light, layerBlocks *Texture, first bool, count int) {
	if gl.Active() {
		if m != nil && m.Count != 0 && count != 0 {
			s.terrainLayerState(layer, light, layerBlocks, first)
			s.drawPreparedTerrain(m, count)
		}
		return
	}
	if gl.Active() {
		if m != nil && m.Count != 0 && count != 0 {
			s.terrainLayerState(layer, light, layerBlocks, first)
			s.drawPreparedTerrain(m, count)
		}
		return
	}
	if m == nil || m.Count == 0 || count == 0 {
		return
	}

	s.queueVulkanTerrain(m, layer, light, layerBlocks, first, s.vulkanTerrainRanges[:count])
}

// DrawTerrainRange is also used to compare grouped rendering against the
// original per-cell traversal.
func (s *Scene3D) DrawTerrainRange(m *Mesh, layer TerrainSplat, light, layerBlocks *Texture, first bool, r TerrainRange) {
	if gl.Active() {
		s.DrawTerrainRangeGL(m, layer, light, layerBlocks, first, r)
		return
	}
	if m == nil || r.Count == 0 {
		return
	}

	s.queueVulkanTerrain(m, layer, light, layerBlocks, first, []TerrainRange{r})
}
