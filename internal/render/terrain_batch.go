package render

import (
	"slices"
	"unsafe"

	"github.com/Spelunkern/Shaiya-GX/internal/render/gl"
)

// TerrainRange identifies one cell in a shared indexed terrain mesh.
type TerrainRange struct {
	First, Count uint32
	Bounds       [4]float32 // min X/Z, max X/Z in world units
}

type terrainCommand struct{ Count, Instances, First, BaseVertex, BaseInstance uint32 }

// SetTerrainRanges uploads a compact list of visible cells once, reused by
// each material layer of the same batch.
func (s *Scene3D) SetTerrainRanges(ranges []TerrainRange) {
	if len(ranges) == 0 {
		return
	}
	if !core33 && s.terrainIndirect == 0 {
		gl.CreateBuffers(1, &s.terrainIndirect)
	}
	if cap(s.terrainCommands) < len(ranges) {
		s.terrainCommands = make([]terrainCommand, len(ranges))
	} else {
		s.terrainCommands = s.terrainCommands[:len(ranges)]
	}
	commands := s.terrainCommands
	for i, r := range ranges {
		commands[i] = terrainCommand{Count: r.Count, Instances: 1, First: r.First}
	}
	if core33 {
		s.terrainRanges = append(s.terrainRanges[:0], ranges...)
		return
	}
	bytes := uint64(len(commands) * 20)
	gl.NamedBufferData(s.terrainIndirect, int(bytes), unsafe.Pointer(&commands[0]), gl.STREAM_DRAW)
	removeGPUBytes(s.terrainIndirectBytes)
	s.terrainIndirectBytes = bytes
	addGPUBytes(bytes)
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
	if core33 {
		s.terrainCounts = slices.Grow(s.terrainCounts[:0], count)[:count]
		s.terrainOffsets = slices.Grow(s.terrainOffsets[:0], count)[:count]
		for i, command := range s.terrainCommands[:count] {
			s.terrainCounts[i] = int32(command.Count)
			s.terrainOffsets[i] = uintptr(command.First) * m.indexBytes
		}
		gl.MultiDrawElementsWithOffsets(gl.TRIANGLES, &s.terrainCounts[0], m.indexType, &s.terrainOffsets[0], int32(count))
		drawCalls++
		return
	}
	gl.BindBuffer(gl.DRAW_INDIRECT_BUFFER, s.terrainIndirect)
	gl.MultiDrawElementsIndirect(gl.TRIANGLES, m.indexType, nil, int32(count), 0)
	gl.BindBuffer(gl.DRAW_INDIRECT_BUFFER, 0)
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
