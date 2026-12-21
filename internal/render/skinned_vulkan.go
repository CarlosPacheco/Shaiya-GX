package render

import (
	"github.com/Spelunkern/Shaiya-GX/internal/render/vulkan"
	"unsafe"
)

func NewVulkanSkinMesh(d *vulkan.Device, vertices []SkinVertex, indices []uint32) (*SkinMesh, error) {
	mesh := &SkinMesh{vertexCount: len(vertices)}
	if len(vertices) == 0 || len(indices) == 0 {
		return mesh, nil
	}
	data := unsafe.Slice((*byte)(unsafe.Pointer(&vertices[0])), len(vertices)*skinVertexStride)
	native, err := d.NewSkinMesh(data, indices)
	if err != nil {
		return nil, err
	}
	mesh.Count, mesh.vulkan = int32(len(indices)), native
	return mesh, nil
}

func NewVulkanSkinner() *Skinner {
	return &Skinner{}
}
