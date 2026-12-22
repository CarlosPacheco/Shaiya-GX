package render

import (
	"github.com/Spelunkern/Shaiya-GX/internal/render/gl"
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

func (d *DebugLines) Delete() {
	if gl.Active() {
		d.DeleteGL()
		return
	}
}
