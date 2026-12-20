package render

import "github.com/Spelunkern/Shaiya-GX/internal/render/gl"
import (
	"github.com/Spelunkern/Shaiya-GX/internal/render/vulkan"
)

type DebugLineVertex struct {
	Position V3
	Color    [4]float32
}
type DebugLines struct {
	// OpenGL 3.3 state.
	bytes   uint64
	program uint32
	vao     uint32
	buffer  uint32
	matrix  int32
}

func (s *Scene3D) NewDebugLines() (*DebugLines, error) {
	if gl.Active() {
		return NewDebugLines()
	}
	return &DebugLines{}, nil
}

// Draw is an x-ray diagnostic pass. It restores the raster/binding state and
// does not write depth, shadow, reflection or picking buffers.
func (d *DebugLines) Draw(scene *Scene3D, vertices []DebugLineVertex) {
	if gl.Active() {
		d.DrawGL(scene, vertices)
		return
	}
	if d == nil || len(vertices) == 0 {
		return
	}

	scene.drawVulkanLines(vertices)
}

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
func (d *DebugLines) Delete() {
	if gl.Active() {
		d.DeleteGL()
		return
	}
}
