package render

// Queue an ordered run. The shared upload is bounded even in a long
// transparent pass. Individual draw ranges retain their original material.
func (s *Scene3D) queueEffect(m *Mesh, texture *Texture, worlds []M4, colors [][4]float32, poses []EffectPose, geometry *EffectGeometry, src, dst uint32, repeat bool) bool {
	if s.effectPass.active && m != nil {
		s.queueCoreEffect(m, texture, worlds, colors, poses, geometry, src, dst, repeat)
		return true
	}
	return false
}

func (s *Scene3D) flushEffectQueue() {
	s.flushCoreEffects()
}
