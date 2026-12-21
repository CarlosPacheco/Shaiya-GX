package render

func (s *Scene3D) captureVulkanWaterBackground(region ScreenRegion) {
	frame := s.vulkanFrame
	w, h := frame.SceneSize()
	x, y, width, height := region.Pixels(int32(w), int32(h))
	if width == 0 || height == 0 {
		return
	}
	if s.waterBackground == nil || s.waterBackground.W != w || s.waterBackground.H != h {
		s.ReleaseWaterBackground()
		image, err := frame.NewSceneColorTexture()
		if err != nil {
			frame.RecordError(err)
			return
		}
		s.waterBackground = &Texture{W: w, H: h, vulkan: image}
	}
	frame.CopySceneColor(s.waterBackground.vulkan, x, y, width, height)
}
