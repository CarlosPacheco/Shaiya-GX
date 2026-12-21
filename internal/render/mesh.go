package render

import (
	"github.com/Spelunkern/Shaiya-GX/internal/render/gl"
	"github.com/Spelunkern/Shaiya-GX/internal/render/vulkan"
	"math"
	"unsafe"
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
