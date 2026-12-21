package render

import (
	"unsafe"
)

func (c *EffectGeometryCache) VulkanGeometry(s *Scene3D, id uint64, vertices []Vertex, indices []uint32, keyVertices int, sample func() []EffectKeyVertex) *EffectGeometry {
	if c == nil {
		return nil
	}
	if cached := c.entries[id]; cached != nil {
		return cached
	}
	device := s.vulkanFrame.Device()
	if !c.canStore(vertices, indices, keyVertices) || (keyVertices != 0 && !device.SupportsEffectKeyframes()) {
		return nil
	}
	if s.LimitCrowdUploads && !s.vulkanMapPackingFrame.AdmitEffectUpload() {
		return nil
	}
	mesh, err := NewVulkanMesh(device, vertices, indices)
	if err != nil {
		return nil
	}
	if keyVertices != 0 {
		if err := mesh.vulkan.SetEffectKeys(sample()); err != nil {
			mesh.Delete()
			return nil
		}
		mesh.boundsValid = false
	}
	size := len(vertices)*vertexSize + len(indices)*4 + keyVertices*int(unsafe.Sizeof(EffectKeyVertex{}))
	return c.store(id, &EffectGeometry{mesh: mesh, animated: keyVertices != 0}, uint64(size))
}
