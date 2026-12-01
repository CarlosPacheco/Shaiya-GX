package render

import (
	"unsafe"

	"github.com/Spelunkern/Shaiya-GX/internal/render/gl"
)

// EffectKeyVertex stores the original position and UV of one 3DE key vertex.
// Two vec4s keep the same std430 stride in Go and GLSL.
type EffectKeyVertex struct {
	Position [4]float32
	UV       [4]float32
}

// EffectPose selects two exact mesh key ranges and the authored interpolation.
type EffectPose [4]float32

// effectFlatMesh expands the authored index order into two triangles.
type effectFlatMesh struct {
	positions [6]V3
	uv        [6][4]float32
}

type EffectGeometry struct {
	flat        *effectFlatMesh
	mesh        *Mesh
	keys        uint32
	coreKeys    vertexTexels
	coreTexture uint32
	bytes       uint64
}

// EffectGeometryCache owns GPU topology and key vertices for one asset owner.
// Once full, other geometries retain the ordinary sampled-stream path.
type EffectGeometryCache struct {
	entries map[uint64]*EffectGeometry
	bytes   uint64
}

func (c *EffectGeometryCache) Geometry(id uint64, vertices []Vertex, indices []uint32, keyVertices int, sample func() []EffectKeyVertex) *EffectGeometry {
	const byteLimit = 32 << 20
	const maxGeometries = 256
	coreKeyLimit := coreTextureBufferTexels / 2
	if coreVertexAtlas {
		coreKeyLimit = vertexTextureWidth * vertexTextureWidth / 2
	}
	if c == nil || len(vertices) == 0 || len(indices) == 0 || keyVertices != 0 && !sceneStorageSupported && (!core33 || keyVertices > coreKeyLimit) {
		return nil
	}
	if g, ok := c.entries[id]; ok {
		return g
	}
	if len(c.entries) >= maxGeometries {
		return nil
	}
	keyBytes := keyVertices * int(unsafe.Sizeof(EffectKeyVertex{}))
	if coreVertexAtlas && keyVertices != 0 {
		keyBytes = vertexTexelRows(keyVertices*2) * vertexTextureWidth * vertexTexelSize
	}
	if c.bytes+uint64(keyBytes+len(vertices)*vertexSize+len(indices)*4) > byteLimit {
		return nil
	}
	g := &EffectGeometry{mesh: NewMesh(vertices, indices), bytes: uint64(keyBytes)}
	if core33 && keyVertices == 0 && len(vertices) == 4 && len(indices) == 6 {
		flat := &effectFlatMesh{}
		valid := true
		for i, index := range indices {
			if index >= uint32(len(vertices)) {
				valid = false
				break
			}
			flat.positions[i] = vertices[index].Pos
			copy(flat.uv[i][:], vertices[index].UV[:])
		}
		if valid {
			g.flat = flat
		}
	}
	if keyVertices != 0 {
		keys := sample()
		if coreVertexAtlas {
			gl.ActiveTexture(gl.TEXTURE0 + 9)
			g.coreKeys.upload(false, len(keys)*2, unsafe.Pointer(&keys[0]))
		} else {
			gl.CreateBuffers(1, &g.keys)
			gl.NamedBufferStorage(g.keys, keyBytes, unsafe.Pointer(&keys[0]), 0)
			addGPUBytes(g.bytes)
		}
		// The authored topology is shared by poses with different extents.
		// Let the GPU depth test their exact interpolated positions.
		g.mesh.boundsValid = false
	}
	if c.entries == nil {
		c.entries = make(map[uint64]*EffectGeometry)
	}
	c.entries[id] = g
	c.bytes += g.mesh.bytes + g.bytes
	return g
}

func (c *EffectGeometryCache) Delete() {
	for _, g := range c.entries {
		g.mesh.Delete()
		g.coreKeys.delete()
		if g.coreTexture != 0 {
			gl.DeleteTextures(1, &g.coreTexture)
		}
		if g.keys != 0 {
			gl.DeleteBuffers(1, &g.keys)
			removeGPUBytes(g.bytes)
		}
	}
	*c = EffectGeometryCache{}
}

func (s *Scene3D) DrawEffectGeometry(g *EffectGeometry, t *Texture, worlds []M4, colors [][4]float32, poses []EffectPose, source, destination int32) {
	if g.keys == 0 && g.coreKeys.id == 0 {
		if g.flat != nil && s.effectPass.active && core33 {
			src, dst, ok := EFTBlend(source, destination)
			if !ok || t == nil || len(worlds) == 0 || len(worlds) != len(colors) {
				return
			}
			worlds, colors = s.visibleEffectInstances(g.mesh, worlds, colors)
			if len(worlds) != 0 {
				s.queueCoreEffectMode(s.coreEffects.billboardMesh(), t, worlds, colors, nil, nil, src, dst, true, 3*effectTextureCount, g.flat)
			}
			return
		}

		if len(worlds) == 1 {
			s.DrawEffect(g.mesh, t, worlds[0], colors[0], source, destination)
		} else {
			s.DrawEffectBatch(g.mesh, t, worlds, colors, source, destination)
		}
		return
	}
	src, dst, ok := EFTBlend(source, destination)
	if !ok || t == nil || len(worlds) == 0 || len(poses) != len(worlds) || len(colors) != len(worlds) {
		return
	}
	if s.queueEffect(g.mesh, t, worlds, colors, poses, g, src, dst, true) {
		return
	}
	if core33 {
		s.drawCoreEffectsDirect(g.mesh, t, worlds, colors, poses, g, src, dst, true)
		return
	}
	s.flushEffectQueue()
	poseOffset := s.uploadInstanceData(worlds, colors, poses)
	gl.Uniform1i(s.uEffectPoseOffset, poseOffset)
	gl.BindBufferBase(gl.SHADER_STORAGE_BUFFER, 5, g.keys)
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
