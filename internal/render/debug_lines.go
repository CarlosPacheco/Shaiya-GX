package render

import ()

type DebugLineVertex struct {
	Position V3
	Color    [4]float32
}
type DebugLines struct {
}

func (s *Scene3D) NewDebugLines() (*DebugLines, error) {

	return &DebugLines{}, nil
}

// Draw is an x-ray diagnostic pass. It restores the raster/binding state and
// does not write depth, shadow, reflection or picking buffers.
func (d *DebugLines) Draw(scene *Scene3D, vertices []DebugLineVertex) {

	if d == nil || len(vertices) == 0 {
		return
	}

	scene.drawVulkanLines(vertices)
}

func (d *DebugLines) Delete() {

}
