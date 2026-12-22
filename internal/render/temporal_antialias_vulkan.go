package render

func (s *Scene3D) ResolveVulkanTemporal() {
	f := s.vulkanFrame
	projection := s.StableGPUProjection()
	if projection[0] == 0 || projection[5] == 0 {
		f.ResetTemporal()
		return
	}
	oldView, oldProjection, valid := f.TemporalHistory()
	valid = valid && temporalHistoryCompatible(s.View, projection, oldView, oldProjection)
	reprojection := jitterProjection(projection, s.TemporalJitter).Inverse().Mul(s.View.Inverse()).Mul(oldView).Mul(oldProjection)
	infinity := projection[10]
	if projection[11] != 0 {
		infinity /= projection[11]
	}
	f.SetTemporal(s.View, projection, reprojection, s.TemporalJitter, infinity, valid)
}
