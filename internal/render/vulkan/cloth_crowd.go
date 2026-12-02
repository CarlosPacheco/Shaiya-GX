package vulkan

import (
	"fmt"
	"slices"
)

// Limit the per-frame pose buffer to 16 MiB. The caller can still submit
// individual streamed meshes if the frame runs out of pose space.
const maxClothPositions = 1 << 20

// ReserveClothPose returns storage the caller must fill before rendering.
func (f *Frame) ReserveClothPose(count int) (uint32, [][4]float32) {
	first := len(f.clothPositions)
	if count <= 0 || count > maxClothPositions-first || f.err != nil {
		return 0, nil
	}
	f.clothPositions = slices.Grow(f.clothPositions, count)[:first+count]
	return uint32(first), f.clothPositions[first:]
}

// AddClothInstances draws shared topology using the pose offset carried in
// each instance's TextureIndex field.
func (f *Frame) AddClothInstances(mesh *Mesh, uniforms SceneUniforms, material MeshMaterial, raster MeshRaster, instances []MeshInstance) {
	if len(instances) == 0 || f.err != nil {
		return
	}
	if mesh == nil || mesh.skinned {
		f.err = fmt.Errorf("invalid Vulkan cloth mesh")
		return
	}
	lastOffset := len(f.clothPositions) - mesh.vertexSize/meshStride
	for _, instance := range instances {
		if lastOffset < 0 || instance.TextureIndex > uint32(lastOffset) {
			f.err = fmt.Errorf("Vulkan cloth pose exceeds the position buffer")
			return
		}
	}
	raster.ClothInstanced = true
	f.AddMeshInstances(mesh, uniforms, material, raster, instances)
}
