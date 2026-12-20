package render

import (
	"github.com/Spelunkern/Shaiya-GX/internal/render/gl"
	"slices"
	"unsafe"
)

type terrainCommand struct{ Count, Instances, First, BaseVertex, BaseInstance uint32 }

func (s *Scene3D) SetTerrainRangesGL(ranges []TerrainRange) {
	if s.dx11Terrain != nil {
		s.dx11Ranges = append(s.dx11Ranges[:0], ranges...)
		return
	}
	if s.UsesVulkan() {
		s.vulkanTerrainRanges = append(s.vulkanTerrainRanges[:0], ranges...)
		return
	}
	if len(ranges) == 0 {
		return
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
	if gl.Core33 {
		return
	}
	if s.terrainIndirect == 0 {
		gl.CreateBuffers(1, &s.terrainIndirect)
	}
	bytes := uint64(len(commands) * 20)
	gl.NamedBufferData(s.terrainIndirect, int(bytes), unsafe.Pointer(&commands[0]), gl.STREAM_DRAW)
	removeGPUBytes(s.terrainIndirectBytes)
	s.terrainIndirectBytes = bytes
	addGPUBytes(bytes)
}

// OpenGL 3.3 submits the same cells with direct multi-draw.
func (s *Scene3D) drawPreparedTerrain(m *Mesh, count int) {
	gl.BindVertexArray(m.vao)
	if gl.Core33 {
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

func (s *Scene3D) DrawTerrainRangeGL(m *Mesh, layer TerrainSplat, light, layerBlocks *Texture, first bool, r TerrainRange) {
	if m == nil || r.Count == 0 {
		return
	}
	if s.UsesVulkan() {
		s.queueVulkanTerrain(m, layer, light, layerBlocks, first, []TerrainRange{r})
		return
	}
	s.terrainLayerState(layer, light, layerBlocks, first)
	gl.BindVertexArray(m.vao)
	gl.DrawElementsWithOffset(gl.TRIANGLES, int32(r.Count), m.indexType, uintptr(r.First)*m.indexBytes)
	drawCalls++
}
