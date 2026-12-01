package render

import (
	"slices"

	"github.com/Spelunkern/Shaiya-GX/internal/render/gl"
)

// TerrainRange identifies one cell in a shared indexed terrain mesh.
type TerrainRange struct {
	First, Count uint32
	Bounds       [4]float32 // min X/Z, max X/Z in world units
}

// SetTerrainRanges stores a compact list of visible cells once, reused by
// each material layer of the same batch.
func (s *Scene3D) SetTerrainRanges(ranges []TerrainRange) {
	if len(ranges) == 0 {
		return
	}
	s.terrainRanges = append(s.terrainRanges[:0], ranges...)
}

func (s *Scene3D) drawTerrainRanges(m *Mesh, layer TerrainSplat, light *Texture, layerBlocks *TerrainLayerBlocks, first bool, count int) {
	if m == nil || m.Count == 0 || count == 0 {
		return
	}
	s.terrainLayerState(layer, light, layerBlocks, first)
	s.drawPreparedTerrain(m, count)
}

func (s *Scene3D) drawPreparedTerrain(m *Mesh, count int) {
	gl.BindVertexArray(m.vao)
	s.terrainCounts = slices.Grow(s.terrainCounts[:0], count)[:count]
	s.terrainOffsets = slices.Grow(s.terrainOffsets[:0], count)[:count]
	for i, cell := range s.terrainRanges[:count] {
		s.terrainCounts[i] = int32(cell.Count)
		s.terrainOffsets[i] = uintptr(cell.First) * m.indexBytes
	}
	gl.MultiDrawElementsWithOffsets(gl.TRIANGLES, &s.terrainCounts[0], m.indexType, &s.terrainOffsets[0], int32(count))
	drawCalls++
}

// DrawTerrainRange is also used to compare grouped rendering against the
// original per-cell traversal.
func (s *Scene3D) DrawTerrainRange(m *Mesh, layer TerrainSplat, light *Texture, layerBlocks *TerrainLayerBlocks, first bool, r TerrainRange) {
	if m == nil || r.Count == 0 {
		return
	}
	s.terrainLayerState(layer, light, layerBlocks, first)
	gl.BindVertexArray(m.vao)
	gl.DrawElementsWithOffset(gl.TRIANGLES, int32(r.Count), m.indexType, uintptr(r.First)*m.indexBytes)
	drawCalls++
}
