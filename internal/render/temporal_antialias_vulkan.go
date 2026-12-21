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

// StableGPUProjection is the scene projection without temporal jitter.
func (s *Scene3D) StableGPUProjection() M4 {
	copy := *s
	copy.TemporalJitter = [2]float32{}
	return copy.depthProjection(s.Proj)
}

func temporalHistoryCompatible(view, projection, previousView, previousProjection M4) bool {
	if projection != previousProjection {
		return false
	}
	a, b := view.Inverse(), previousView.Inverse()
	delta := V3{a[12] - b[12], a[13] - b[13], a[14] - b[14]}
	forward := V3{view[2], view[6], view[10]}
	old := V3{previousView[2], previousView[6], previousView[10]}
	return delta.Len() < 10 && forward.Dot(old) > .5
}
