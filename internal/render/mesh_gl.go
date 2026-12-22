package render

import (
	"github.com/Spelunkern/Shaiya-GX/internal/render/gl"
	"unsafe"
)

func NewMesh(v []Vertex, idx []uint32) *Mesh {
	m := &Mesh{Count: int32(len(idx))}
	m.updateBounds(v)
	if len(v) == 0 || len(idx) == 0 {
		return m
	}
	gl.CreateBuffers(1, &m.vbo)
	gl.NamedBufferStorage(m.vbo, len(v)*vertexSize, unsafe.Pointer(&v[0]), 0)
	gl.CreateBuffers(1, &m.ebo)
	m.indexType, m.indexBytes = uploadMeshIndices(m.ebo, idx)
	m.bindLayout()
	m.bytes = uint64(len(v)*vertexSize + len(idx)*int(m.indexBytes))
	m.immutable = true
	addGPUBytes(m.bytes)
	return m
}

// NewAnimatedMesh stores the topology once and reserves a fixed vertex
// buffer for successive poses of the same mesh.
func NewAnimatedMesh(vertices int, idx []uint32) *Mesh {
	m := &Mesh{Count: int32(len(idx)), vertexCapacity: vertices}
	if vertices <= 0 || len(idx) == 0 {
		m.Count = 0
		return m
	}
	gl.CreateBuffers(1, &m.vbo)
	gl.NamedBufferStorage(m.vbo, vertices*vertexSize, nil, gl.DYNAMIC_STORAGE_BIT)
	gl.CreateBuffers(1, &m.ebo)
	m.indexType, m.indexBytes = uploadMeshIndices(m.ebo, idx)
	m.bindLayout()
	m.bytes = uint64(vertices*vertexSize + len(idx)*int(m.indexBytes))
	addGPUBytes(m.bytes)
	return m
}

// UpdateVertices changes only the pose; indices and storage remain intact.
func (m *Mesh) UpdateVertices(v []Vertex) {
	if m == nil || m.vbo == 0 || len(v) != m.vertexCapacity || len(v) == 0 {
		return
	}
	m.updateBounds(v)
	gl.NamedBufferSubData(m.vbo, 0, len(v)*vertexSize, unsafe.Pointer(&v[0]))
}

func (m *Mesh) bindLayout() {
	gl.CreateVertexArrays(1, &m.vao)
	bindMeshLayout(m.vao, m.vbo, m.ebo)
}

func bindMeshLayout(vao, vbo, ebo uint32) {
	gl.VertexArrayVertexBuffer(vao, 0, vbo, 0, int32(vertexSize))
	gl.VertexArrayElementBuffer(vao, ebo)
	attrs := []struct {
		n   int32
		off uint32
	}{{3, 0}, {3, 12}, {2, 24}, {2, 32}}
	for i, a := range attrs {
		gl.EnableVertexArrayAttrib(vao, uint32(i))
		gl.VertexArrayAttribFormat(vao, uint32(i), a.n, gl.FLOAT, false, a.off)
		gl.VertexArrayAttribBinding(vao, uint32(i), 0)
	}
}

// NewStreamMesh creates a reusable triangle stream; it owns no immutable storage.
func NewStreamMesh() *Mesh {
	m := &Mesh{}
	gl.CreateBuffers(1, &m.vbo)
	gl.CreateBuffers(1, &m.ebo)
	m.bindLayout()
	return m
}

// Stream replaces the buffers of a mesh created by NewStreamMesh.
func (m *Mesh) Stream(v []Vertex, idx []uint32) {
	m.streamIndexCount = 0
	m.indexType, m.indexBytes = gl.UNSIGNED_INT, 4
	m.updateBounds(v)
	m.Count = int32(len(idx))
	if len(v) == 0 || len(idx) == 0 {
		m.Count = 0
		return
	}
	gl.NamedBufferData(m.vbo, len(v)*vertexSize, unsafe.Pointer(&v[0]), gl.STREAM_DRAW)
	gl.NamedBufferData(m.ebo, len(idx)*4, unsafe.Pointer(&idx[0]), gl.STREAM_DRAW)
	removeGPUBytes(m.bytes)
	m.bytes = uint64(len(v)*vertexSize + len(idx)*4)
	addGPUBytes(m.bytes)
}

// StreamSharedIndices reuses an index buffer whose existing prefix stays
// identical as the number of vertices grows or shrinks.
func (m *Mesh) StreamSharedIndices(vertices []Vertex, indices []uint32) {
	m.indexType, m.indexBytes = gl.UNSIGNED_INT, 4
	m.updateBounds(vertices)
	m.Count = int32(len(indices))
	if len(vertices) == 0 || len(indices) == 0 {
		m.Count = 0
		return
	}
	if len(indices) > m.streamIndexCount {
		gl.NamedBufferData(m.ebo, len(indices)*4, unsafe.Pointer(&indices[0]), gl.STATIC_DRAW)
		m.streamIndexCount = len(indices)
	}
	gl.NamedBufferData(m.vbo, len(vertices)*vertexSize, unsafe.Pointer(&vertices[0]), gl.STREAM_DRAW)
	removeGPUBytes(m.bytes)
	m.bytes = uint64(len(vertices)*vertexSize + m.streamIndexCount*4)
	addGPUBytes(m.bytes)
}

func (m *Mesh) Draw() {
	if m.Count == 0 {
		return
	}
	gl.BindVertexArray(m.vao)
	gl.DrawElements(gl.TRIANGLES, m.Count, m.indexType, nil)
	drawCalls++
}

func (m *Mesh) DeleteGL() {
	if m == nil {
		return
	}
	if m.alternate != nil {
		m.alternate.Close()
		m.alternate = nil
		m.Count = 0
		return
	}
	if m.vulkan != nil {
		m.vulkan.Close()
		m.Count = 0
		return
	}
	if m.vao == 0 {
		m.Count = 0
		return
	}
	gl.DeleteVertexArrays(1, &m.vao)
	gl.DeleteBuffers(1, &m.vbo)
	gl.DeleteBuffers(1, &m.ebo)
	removeGPUBytes(m.bytes)
	m.bytes = 0
	m.streamIndexCount = 0
	m.vao, m.vbo, m.ebo, m.Count = 0, 0, 0, 0
}

// Preserve exact topology while halving index storage/bandwidth when its range
// fits uint16. Large meshes retain uint32; streamed buffers remain unchanged.
func uploadMeshIndices(buffer uint32, idx []uint32) (uint32, uintptr) {
	narrow := true
	for _, i := range idx {
		if i > 65535 {
			narrow = false
			break
		}
	}
	if narrow {
		indices := make([]uint16, len(idx))
		for i, v := range idx {
			indices[i] = uint16(v)
		}
		gl.NamedBufferStorage(buffer, len(indices)*2, unsafe.Pointer(&indices[0]), 0)
		return gl.UNSIGNED_SHORT, 2
	}
	gl.NamedBufferStorage(buffer, len(idx)*4, unsafe.Pointer(&idx[0]), 0)
	return gl.UNSIGNED_INT, 4
}

// meshGL is the OpenGL state of a Mesh.
type meshGL struct {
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
