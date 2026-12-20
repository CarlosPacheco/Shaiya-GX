package render

import "github.com/Spelunkern/Shaiya-GX/internal/render/gl"
import (
	"unsafe"

	"github.com/Spelunkern/Shaiya-GX/internal/render/vulkan"
)

// EffectKeyVertex stores the original position and UV of one 3DE key vertex.
// Two vec4s keep the same std430 stride in Go and GLSL.
type EffectKeyVertex = vulkan.EffectKeyVertex

// EffectPose selects two exact mesh key ranges and the authored interpolation.
type EffectPose [4]float32

type EffectGeometry struct {
	mesh     *Mesh
	animated bool

	// OpenGL 3.3 state.
	keys     uint32
	coreKeys vertexTexels
	bytes    uint64
}

const effectGeometryByteLimit = 32 << 20

// EffectGeometryCache owns GPU topology and key vertices for one asset owner.
// Once full, other geometries retain the ordinary sampled-stream path.
type EffectGeometryCache struct {
	entries map[uint64]*EffectGeometry
	bytes   uint64
}

func (c *EffectGeometryCache) canStore(vertices []Vertex, indices []uint32, keyVertices int) bool {
	const maxGeometries = 256
	size := keyVertices*int(unsafe.Sizeof(EffectKeyVertex{})) + len(vertices)*vertexSize + len(indices)*4
	return c != nil && len(vertices) != 0 && len(indices) != 0 && len(c.entries) < maxGeometries && c.bytes+uint64(size) <= effectGeometryByteLimit
}

func (c *EffectGeometryCache) store(id uint64, g *EffectGeometry, size uint64) *EffectGeometry {
	if c.entries == nil {
		c.entries = make(map[uint64]*EffectGeometry)
	}
	c.entries[id] = g
	c.bytes += size
	return g
}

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

func (c *EffectGeometryCache) Delete() {
	if gl.Active() {
		c.DeleteGL()
		return
	}
	for _, g := range c.entries {
		g.mesh.Delete()
	}
	*c = EffectGeometryCache{}
}

func (s *Scene3D) DrawEffectGeometry(g *EffectGeometry, t *Texture, worlds []M4, colors [][4]float32, poses []EffectPose, source, destination int32) {
	if gl.Active() {
		s.DrawEffectGeometryGL(g, t, worlds, colors, poses, source, destination)
		return
	}
	if !g.animated {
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

	s.drawVulkanEffectKeys(g.mesh, t, worlds, colors, poses, src, dst)
}
