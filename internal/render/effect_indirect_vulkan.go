package render

// ReleasePackedEffects discards packed copies before the owning scene changes.
func (s *Scene3D) ReleasePackedEffects() {
	if s != nil {
		s.effectPipeline.indirect.releaseGeometry()
		s.vulkanEffects.geometry.Close()
	}
}
