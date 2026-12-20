package render

import "github.com/Spelunkern/Shaiya-GX/internal/render/gl"
import (
	"math"
	"unsafe"

	"github.com/Spelunkern/Shaiya-GX/internal/render/vulkan"
)

// Vertex is the common 3D vertex: position, normal, two UV sets.
type Vertex struct {
	Pos, Normal V3
	UV, UV2     [2]float32
}

const vertexSize = int(unsafe.Sizeof(Vertex{}))

// Mesh is an indexed triangle list on the GPU.
type Mesh struct {
	CullBack         bool // World mesh contains authored coincident front/back faces.
	minimum, maximum V3
	boundsValid      bool
	Count            int32
	immutable        bool
	vulkan           *vulkan.Mesh

	// OpenGL 3.3 state.
	alternate        interface{ Close() }
	instanceBuffer   uint32
	instanceStart    int
	bytes            uint64
	vao              uint32
	vbo              uint32
	ebo              uint32
	indexType        uint32
	indexBytes       uintptr
	vertexCapacity   int
	streamIndexCount int
}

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

// Delete releases owned GPU storage; meshes referenced by shared assets must
// only be deleted after their last resident world cell is gone.
func (m *Mesh) Delete() {
	if gl.Active() {
		m.DeleteGL()
		return
	}
	if m == nil {
		return
	}
	if m.vulkan != nil {
		m.vulkan.Close()
	}
	m.Count = 0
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

func (m *Mesh) updateBounds(v []Vertex) {
	m.boundsValid = false
	if len(v) == 0 {
		return
	}
	lo, hi := v[0].Pos, v[0].Pos
	for _, p := range v {
		for axis, x := range p.Pos {
			if math.IsNaN(float64(x)) || math.IsInf(float64(x), 0) {
				return
			}
			lo[axis] = min(lo[axis], x)
			hi[axis] = max(hi[axis], x)
		}
	}
	m.minimum, m.maximum, m.boundsValid = lo, hi, true
}

// Bounds is conservative and includes unused vertices, matching the uploaded mesh.
func (m *Mesh) Bounds() (V3, V3, bool) {
	if m == nil {
		return V3{}, V3{}, false
	}
	return m.minimum, m.maximum, m.boundsValid
}
