package render

import ()

// Delete releases the scene's streaming buffer and shader of the scene.
func (s *Scene3D) Delete() {
	if s == nil {
		return
	}

	if s.UsesDX11() {
		if s.dx11SceneClose != nil {
			s.dx11SceneClose()
		}
		return
	}
	s.ReleaseWaterBackground()
}

// SetInstances uploads one model's placements once; all its material parts
// reuse them. Camera products are computed before local vertices, preserving
// the precision fix for animated and static models.
func (s *Scene3D) SetInstances(worlds []M4) {
	if s.UsesDX11() {
		s.dx11Instances = append(s.dx11Instances[:0], worlds...)
		return
	}

	s.vulkanInstances = append(s.vulkanInstances[:0], worlds...)
}

func (s *Scene3D) DrawInstanced(m *Mesh, t *Texture, alphaRef float32) {
	if s.UsesDX11() {
		s.submitDX11Instances(m, t, s.dx11Instances, nil,
			dx11ModelStyle{tint: [4]float32{1, 1, 1, 1}, lit: true, alphaRef: alphaRef})
		return
	}

	s.drawVulkanInstances(m, t, alphaRef, false)
}

// DrawEquipmentInstanced uses the same raster state as DrawEquipment.
func (s *Scene3D) DrawEquipmentInstanced(m *Mesh, t *Texture, alphaRef float32) {
	if s.UsesDX11() {
		s.submitDX11Instances(m, t, s.dx11Instances, nil,
			dx11ModelStyle{tint: [4]float32{1, 1, 1, 1}, lit: true, cullBack: true, alphaRef: alphaRef})
		return
	}

	s.drawVulkanInstances(m, t, alphaRef, true)
}
