package vulkan

import (
	"fmt"
	"unsafe"

	vk "github.com/bbredesen/go-vk"
)

// EffectKeyVertex uses two vec4s to match the shader's storage layout.
type EffectKeyVertex struct {
	Position, UV [4]float32
}

func (d *Device) initEffectKeys() error {
	if d.effectKeyPool != 0 {
		return nil
	}
	const kind = vk.DESCRIPTOR_TYPE_STORAGE_BUFFER
	layout, err := vk.CreateDescriptorSetLayout(d.logical, &vk.DescriptorSetLayoutCreateInfo{
		PBindings: []vk.DescriptorSetLayoutBinding{{Binding: 0, DescriptorType: kind, DescriptorCount: 1, StageFlags: vk.SHADER_STAGE_VERTEX_BIT}},
	}, nil)
	if err != nil {
		return err
	}
	const maxMeshes = 512
	pool, err := vk.CreateDescriptorPool(d.logical, &vk.DescriptorPoolCreateInfo{
		Flags: vk.DESCRIPTOR_POOL_CREATE_FREE_DESCRIPTOR_SET_BIT, MaxSets: maxMeshes,
		PPoolSizes: []vk.DescriptorPoolSize{{Typ: kind, DescriptorCount: maxMeshes}},
	}, nil)
	if err != nil {
		vk.DestroyDescriptorSetLayout(d.logical, layout, nil)
		return err
	}
	d.effectKeyLayout, d.effectKeyPool = layout, pool
	return nil
}

// SetEffectKeys attaches the authored geometry frames once, before any draws.
func (m *Mesh) SetEffectKeys(keys []EffectKeyVertex) error {
	d := m.device
	const stride = int(unsafe.Sizeof(EffectKeyVertex{}))
	if m.closed || m.skinned || m.effectSet != 0 || m.references != 0 || !d.SupportsEffectKeyframes() ||
		len(keys) == 0 || len(keys)%(m.vertexSize/meshStride) != 0 || len(keys) > d.maxStorageRange/stride {
		return fmt.Errorf("invalid Vulkan effect keyframes")
	}
	if err := d.initEffectKeys(); err != nil {
		return err
	}
	data := unsafe.Slice((*byte)(unsafe.Pointer(&keys[0])), len(keys)*stride)
	buffer, err := d.initHostBuffer(data, vk.BUFFER_USAGE_STORAGE_BUFFER_BIT)
	if err != nil {
		return err
	}
	sets, err := vk.AllocateDescriptorSets(d.logical, &vk.DescriptorSetAllocateInfo{
		DescriptorPool: d.effectKeyPool, PSetLayouts: []vk.DescriptorSetLayout{d.effectKeyLayout},
	})
	if err != nil {
		buffer.close(d)
		return err
	}
	vk.UpdateDescriptorSets(d.logical, []vk.WriteDescriptorSet{{
		DstSet: sets[0], DescriptorType: vk.DESCRIPTOR_TYPE_STORAGE_BUFFER,
		PBufferInfo: []vk.DescriptorBufferInfo{{Buffer: buffer.buffer, Rang: vk.DeviceSize(len(data))}},
	}}, nil)
	m.effectKeys, m.effectSet = buffer, sets[0]
	return nil
}
