package render

import (
	"github.com/Spelunkern/Shaiya-GX/internal/render/vulkan"
)

func (s *Scene3D) drawVulkanLines(lines []DebugLineVertex) {
	vertices := make([]Vertex, len(lines))
	indices := make([]uint32, len(lines))
	for i, line := range lines {
		vertices[i] = Vertex{
			Pos: line.Position, Normal: V3(line.Color[:3]), UV: [2]float32{line.Color[3]},
		}
		indices[i] = uint32(i)
	}
	mesh, err := NewVulkanMesh(s.vulkanFrame.Device(), vertices, indices)
	if err != nil {
		s.vulkanFrame.RecordError(err)
		return
	}
	defer mesh.Delete()
	world := Identity()
	view := s.modelView(world)
	mvp := view.Mul(s.depthProjection(s.Proj))
	uniforms := s.vulkanUniforms(world, view, mvp, vulkanSceneStyle{mode: 13}, false)
	s.vulkanFrame.AddMesh(mesh.vulkan, uniforms, vulkan.MeshMaterial{}, vulkan.MeshRaster{Lines: true, Blend: vulkan.MeshAlpha})
	drawCalls++
}
