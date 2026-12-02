package vulkan

import (
	"fmt"
	"math"
	"unsafe"

	vk "github.com/bbredesen/go-vk"
)

const meshStride = 40 // position float3, normal float3, UV float2, UV2 float2
const skinStride = 48 // position, normal, UV, three weights and three byte bone indices

// Mesh owns GPU buffers for the shared GX triangle-list vertex layout.
type Mesh struct {
	skinned        bool
	device         *Device
	vertex         allocation
	index          allocation
	indexType      vk.IndexType
	indexCount     uint32
	vertexSize     int
	references     int
	closed         bool
	effectKeys     allocation
	effectKeyBytes int
	effectKeyBound vk.Buffer
	effectSet      vk.DescriptorSet
}

func (d *Device) NewMesh(vertices []byte, indices []uint32) (*Mesh, error) {
	return d.newMesh(vertices, indices, meshStride, false)
}

func (d *Device) NewSkinMesh(vertices []byte, indices []uint32) (*Mesh, error) {
	return d.newMesh(vertices, indices, skinStride, true)
}

func (d *Device) newMesh(vertices []byte, indices []uint32, stride int, skinned bool) (*Mesh, error) {
	if len(vertices) == 0 || len(vertices)%stride != 0 || len(indices) == 0 || uint64(len(indices)) > math.MaxUint32 {
		return nil, fmt.Errorf("invalid Vulkan mesh (%d vertex bytes, %d indices)", len(vertices), len(indices))
	}
	maxIndex := uint32(0)
	for _, index := range indices {
		maxIndex = max(maxIndex, index)
	}
	if uint64(maxIndex) >= uint64(len(vertices)/stride) {
		return nil, fmt.Errorf("Vulkan mesh index %d is outside its vertex buffer", maxIndex)
	}
	mesh := &Mesh{device: d, indexCount: uint32(len(indices)), indexType: vk.INDEX_TYPE_UINT32, skinned: skinned, vertexSize: len(vertices)}
	var indexBytes []byte
	if maxIndex <= math.MaxUint16 {
		narrow := make([]uint16, len(indices))
		for i, index := range indices {
			narrow[i] = uint16(index)
		}
		indexBytes = unsafe.Slice((*byte)(unsafe.Pointer(&narrow[0])), 2*len(narrow))
		mesh.indexType = vk.INDEX_TYPE_UINT16
	} else {
		indexBytes = unsafe.Slice((*byte)(unsafe.Pointer(&indices[0])), 4*len(indices))
	}
	var err error
	mesh.vertex, err = d.initHostBuffer(vertices, vk.BUFFER_USAGE_VERTEX_BUFFER_BIT)
	if err == nil {
		mesh.index, err = d.initHostBuffer(indexBytes, vk.BUFFER_USAGE_INDEX_BUFFER_BIT)
	}
	if err != nil {
		mesh.Close()
		return nil, err
	}
	return mesh, nil
}

func (m *Mesh) WithVertices(vertices []byte, indices []uint32) (*Mesh, error) {
	if m.closed || len(vertices) != m.vertexSize {
		return nil, fmt.Errorf("cannot update Vulkan mesh vertex storage")
	}
	if m.references != 0 {
		next, err := m.device.NewMesh(vertices, indices)
		if err == nil {
			m.Close()
		}
		return next, err
	}
	mapped, err := vk.MapMemory(m.device.logical, m.vertex.memory, 0, vk.DeviceSize(len(vertices)), 0)
	if err != nil {
		return nil, fmt.Errorf("map Vulkan pose buffer: %w", err)
	}
	copy(unsafe.Slice(mapped, len(vertices)), vertices)
	vk.UnmapMemory(m.device.logical, m.vertex.memory)
	return m, nil
}

func (d *Device) initHostBuffer(data []byte, usage vk.BufferUsageFlags) (allocation, error) {
	a, err := d.newBuffer(vk.DeviceSize(len(data)), usage, vk.MEMORY_PROPERTY_HOST_VISIBLE_BIT|vk.MEMORY_PROPERTY_HOST_COHERENT_BIT)
	if err != nil {
		return allocation{}, err
	}
	mapped, err := vk.MapMemory(d.logical, a.memory, 0, vk.DeviceSize(len(data)), 0)
	if err != nil {
		a.close(d)
		return allocation{}, fmt.Errorf("map Vulkan mesh buffer: %w", err)
	}
	copy(unsafe.Slice(mapped, len(data)), data)
	vk.UnmapMemory(d.logical, a.memory)
	return a, nil
}

func (m *Mesh) Close() {
	if m == nil || m.closed {
		return
	}
	m.closed = true
	m.destroyIfUnused()
}

func (m *Mesh) destroyIfUnused() {
	if m.closed && m.references == 0 && m.device != nil {
		if m.effectSet != 0 {
			_ = vk.FreeDescriptorSets(m.device.logical, m.device.effectKeyPool, []vk.DescriptorSet{m.effectSet})
		}
		m.effectKeys.close(m.device)
		m.index.close(m.device)
		m.vertex.close(m.device)
		m.device = nil
	}
}
