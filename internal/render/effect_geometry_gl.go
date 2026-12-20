package render

import (
	"github.com/Spelunkern/Shaiya-GX/internal/render/gl"
	"unsafe"
)

func (c *EffectGeometryCache) GLGeometry(s *Scene3D, id uint64, vertices []Vertex, indices []uint32, keyVertices int, sample func() []EffectKeyVertex) *EffectGeometry {
	if c == nil {
		return nil
	}
	if g, ok := c.entries[id]; ok {
		return g
	}
	if !c.canStore(vertices, indices, keyVertices) || (keyVertices != 0 && !sceneStorageSupported && (!gl.Core33 || keyVertices > coreCrowdTexels/2)) {
		return nil
	}
	keyBytes := keyVertices * int(unsafe.Sizeof(EffectKeyVertex{}))
	if gl.Core33 && keyVertices != 0 {
		keyBytes = vertexTexelRows(keyVertices*2) * vertexTextureWidth * vertexTexelSize
		total := keyBytes + len(vertices)*vertexSize + len(indices)*4
		if c.bytes+uint64(total) > effectGeometryByteLimit {
			return nil
		}
		if s != nil && s.LimitCrowdUploads {
			// A first upload may exceed the soft budget; further cache misses
			// retain the CPU path until the next frame.
			const budget = 384 << 10
			if s.coreEffectUploadBytes != 0 && s.coreEffectUploadBytes+total > budget {
				return nil
			}
			s.coreEffectUploadBytes += total
		}
	}
	g := &EffectGeometry{mesh: NewMesh(vertices, indices), bytes: uint64(keyBytes)}
	if keyVertices != 0 {
		keys := sample()
		if gl.Core33 {
			gl.ActiveTexture(gl.TEXTURE0 + 14)
			g.coreKeys.upload(false, keyVertices*2, unsafe.Pointer(&keys[0]))
		} else {
			gl.CreateBuffers(1, &g.keys)
			gl.NamedBufferStorage(g.keys, keyBytes, unsafe.Pointer(&keys[0]), 0)
			addGPUBytes(g.bytes)
		}
		// The authored topology is shared by poses with different extents.
		// Let the GPU depth test their exact interpolated positions.
		g.mesh.boundsValid = false
	}
	return c.store(id, g, g.mesh.bytes+g.bytes)
}

func (c *EffectGeometryCache) DeleteGL() {
	for _, g := range c.entries {
		g.mesh.Delete()
		g.coreKeys.delete()
		if g.keys != 0 {
			gl.DeleteBuffers(1, &g.keys)
			removeGPUBytes(g.bytes)
		}
	}
	*c = EffectGeometryCache{}
}

func (s *Scene3D) drawEffectKeyInstances(g *EffectGeometry, t *Texture, worlds []M4, colors [][4]float32, poses []EffectPose, src, dst uint32) {
	poseOffset := s.uploadInstanceData(worlds, colors, poses)
	if g.coreKeys.id != 0 {
		gl.ActiveTexture(gl.TEXTURE0 + 14)
		gl.BindTexture(gl.TEXTURE_2D, g.coreKeys.id)
		gl.ActiveTexture(gl.TEXTURE0 + 15)
		s.effectPoseAtlas.upload(false, len(poses), unsafe.Pointer(&poses[0]))
		poseOffset = 1
	} else {
		gl.BindBufferBase(gl.SHADER_STORAGE_BUFFER, 5, g.keys)
	}
	gl.Uniform1i(s.uEffectPoseOffset, poseOffset)
	gl.Uniform1i(s.uInstanced, 1)
	gl.Uniform4f(s.uTint, 1, 1, 1, 1)
	s.effectMaterial(t, src, dst, true)
	s.drawInstances(g.mesh)
	if !s.effectPass.active {
		t.SetWrap(false)
	}
	gl.Uniform1i(s.uEffectPoseOffset, 0)
	gl.Uniform1i(s.uInstanceColorOffset, 0)
}
