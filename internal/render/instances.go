package render

import "github.com/Spelunkern/Shaiya-GX/internal/render/gl"
import ()

// Delete releases the scene's streaming buffer and shader of the scene.
func (s *Scene3D) Delete() {
	if gl.Active() {
		s.DeleteGL()
		return
	}
	if s == nil {
		return
	}

	s.ReleaseWaterBackground()
}

// SetInstances uploads one model's placements once; all its material parts
// reuse them. Camera products are computed before local vertices, preserving
// the precision fix for animated and static models.
func (s *Scene3D) SetInstances(worlds []M4) {
	if gl.Active() {
		s.uploadInstances(worlds, nil)
		return
	}

	s.vulkanInstances = append(s.vulkanInstances[:0], worlds...)
}

func (s *Scene3D) DrawInstanced(m *Mesh, t *Texture, alphaRef float32) {
	if gl.Active() {
		s.DrawInstancedGL(m, t, alphaRef)
		return
	}

	s.drawVulkanInstances(m, t, alphaRef, false)
}

// DrawEquipmentInstanced uses the same raster state as DrawEquipment.
func (s *Scene3D) DrawEquipmentInstanced(m *Mesh, t *Texture, alphaRef float32) {
	if gl.Active() {
		beginModelFaces(true)
		s.DrawInstanced(m, t, alphaRef)
		endModelFaces(true)
		return
	}

	s.drawVulkanInstances(m, t, alphaRef, true)
}
