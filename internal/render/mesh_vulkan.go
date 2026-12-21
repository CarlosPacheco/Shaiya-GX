package render

import (
	"github.com/Spelunkern/Shaiya-GX/internal/render/vulkan"
	"unsafe"
)

// NewVulkanMesh uploads canonical indexed geometry through the Vulkan device.
func NewVulkanMesh(d *vulkan.Device, vertices []Vertex, indices []uint32) (*Mesh, error) {
	return newVulkanMesh(d.NewMesh, vertices, indices)
}

func NewPooledVulkanMesh(pool *vulkan.MeshBufferPool, vertices []Vertex, indices []uint32) (*Mesh, error) {
	return newVulkanMesh(pool.NewMesh, vertices, indices)
}

func newVulkanMesh(upload func([]byte, []uint32) (*vulkan.Mesh, error), vertices []Vertex, indices []uint32) (*Mesh, error) {
	m := &Mesh{Count: int32(len(indices)), immutable: true}
	m.updateBounds(vertices)
	if len(vertices) == 0 || len(indices) == 0 {
		m.Count = 0
		return m, nil
	}
	data := unsafe.Slice((*byte)(unsafe.Pointer(&vertices[0])), len(vertices)*vertexSize)
	native, err := upload(data, indices)
	if err != nil {
		return nil, err
	}
	m.vulkan = native
	return m, nil
}

// UpdateVulkanVertices preserves earlier poses when the mesh is used more
// than once in the recorded frame.
func (m *Mesh) UpdateVulkanVertices(vertices []Vertex, indices []uint32) error {
	if len(vertices) == 0 || m.vulkan == nil {
		return nil
	}
	data := unsafe.Slice((*byte)(unsafe.Pointer(&vertices[0])), len(vertices)*vertexSize)
	native, err := m.vulkan.WithVertices(data, indices)
	if err != nil {
		return err
	}
	m.vulkan = native
	m.immutable = false
	m.updateBounds(vertices)
	return nil
}

// meshVulkan is the Vulkan state of a Mesh.
type meshVulkan struct {
	vulkan *vulkan.Mesh
}
