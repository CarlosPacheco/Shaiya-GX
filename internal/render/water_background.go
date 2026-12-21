package render

import ()

// CaptureWaterBackground copies the already drawn scene to avoid a second
// world traversal. The result is screen-space refraction, so foreground
// geometry near water edges may differ from a clipped native capture.
func (s *Scene3D) CaptureWaterBackground() {
	s.CaptureWaterBackgroundRegion(FullScreenRegion)
}

// CaptureWaterBackgroundRegion copies only where the water shader can sample.
// The texture retains the full viewport size and screen-space coordinates.
func (s *Scene3D) CaptureWaterBackgroundRegion(region ScreenRegion) {

	s.captureVulkanWaterBackground(region)
}

func (s *Scene3D) ReleaseWaterBackground() {

	if s != nil && s.waterBackground != nil {
		s.waterBackground.Delete()
		s.waterBackground = nil
	}
}
