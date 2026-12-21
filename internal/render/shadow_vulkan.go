package render

// Tile lazily allocates a silhouette target for an additional actor.
func (m *ShadowMap) Tile(scene *Scene3D, index int) *ShadowMap {
	if m.tiles[index] == nil {
		tile, err := scene.NewShadowMap()
		if err != nil {

			if scene.vulkanFrame != nil {
				scene.vulkanFrame.RecordError(err)
			}

			return nil
		}
		m.tiles[index] = tile
	}
	return m.tiles[index]
}

// ProjectMasked applies the same alpha cutoff as the receiver's material.
func (m *ShadowMap) ProjectMasked(s *Scene3D, projector M4, v []Vertex, idx []uint32, opacity float32, material *Texture) {
	m.projectVulkan(s, projector, v, idx, opacity, material, .5)
}
