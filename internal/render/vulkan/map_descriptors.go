package vulkan

import (
	"fmt"
	"slices"

	vk "github.com/bbredesen/go-vk"
)

type mapDescriptors struct {
	pipelineLayout vk.PipelineLayout
	layout         vk.DescriptorSetLayout
	pool           vk.DescriptorPool
	capacity       int
	setsByDraw     []vk.DescriptorSet
	layouts        []vk.DescriptorSetLayout
	images         []vk.DescriptorImageInfo
	writes         []vk.WriteDescriptorSet
}

func (m *mapDescriptors) close(d *Device) {
	if m.pool != 0 {
		vk.DestroyDescriptorPool(d.logical, m.pool, nil)
	}
	if m.pipelineLayout != 0 {
		vk.DestroyPipelineLayout(d.logical, m.pipelineLayout, nil)
	}
	if m.layout != 0 {
		vk.DestroyDescriptorSetLayout(d.logical, m.layout, nil)
	}
}

func (p *scenePass) prepareMapDescriptors(frame *Frame) error {
	m, d := &p.mapDescriptors, p.device
	const kind = vk.DESCRIPTOR_TYPE_COMBINED_IMAGE_SAMPLER
	if m.pipelineLayout == 0 {
		var err error
		m.layout, err = vk.CreateDescriptorSetLayout(d.logical, &vk.DescriptorSetLayoutCreateInfo{
			PBindings: []vk.DescriptorSetLayoutBinding{{
				Binding: 0, DescriptorType: kind, DescriptorCount: MapBatchTextures, StageFlags: vk.SHADER_STAGE_FRAGMENT_BIT,
			}},
		}, nil)
		if err != nil {
			return fmt.Errorf("create Vulkan map set layout: %w", err)
		}
		m.pipelineLayout, err = vk.CreatePipelineLayout(d.logical,
			&vk.PipelineLayoutCreateInfo{PSetLayouts: []vk.DescriptorSetLayout{p.setLayout, m.layout}}, nil)
		if err != nil {
			vk.DestroyDescriptorSetLayout(d.logical, m.layout, nil)
			m.layout = 0
			return fmt.Errorf("create Vulkan map pipeline layout: %w", err)
		}
	}
	m.layouts = m.layouts[:0]
	for _, draw := range frame.meshes {
		if draw.mapTextureCount != 0 {
			m.layouts = append(m.layouts, m.layout)
		}
	}
	count := len(m.layouts)
	if count > m.capacity {
		capacity := max(count, 16, 2*m.capacity)
		pool, err := vk.CreateDescriptorPool(d.logical, &vk.DescriptorPoolCreateInfo{
			MaxSets:    uint32(capacity),
			PPoolSizes: []vk.DescriptorPoolSize{{Typ: kind, DescriptorCount: uint32(capacity * MapBatchTextures)}},
		}, nil)
		if err != nil {
			return fmt.Errorf("create Vulkan map descriptor pool: %w", err)
		}
		if m.pool != 0 {
			vk.DestroyDescriptorPool(d.logical, m.pool, nil)
		}
		m.pool, m.capacity = pool, capacity
	} else if err := vk.ResetDescriptorPool(d.logical, m.pool, 0); err != nil {
		return fmt.Errorf("reset Vulkan map descriptor pool: %w", err)
	}
	sets, err := vk.AllocateDescriptorSets(d.logical,
		&vk.DescriptorSetAllocateInfo{DescriptorPool: m.pool, PSetLayouts: m.layouts})
	if err != nil {
		return fmt.Errorf("allocate Vulkan map descriptor sets: %w", err)
	}
	m.setsByDraw = slices.Grow(m.setsByDraw[:0], len(frame.meshes))[:len(frame.meshes)]
	m.images = slices.Grow(m.images[:0], count*MapBatchTextures)[:count*MapBatchTextures]
	writes := m.writes[:0]
	setIndex := 0
	for i, draw := range frame.meshes {
		if draw.mapTextureCount == 0 {
			continue
		}
		at := draw.mapTextureFirst
		slots := m.images[setIndex*MapBatchTextures : (setIndex+1)*MapBatchTextures]
		for slot := range slots {
			var texture MapBatchTexture
			if slot < draw.mapTextureCount {
				texture = frame.mapTextures[at+slot]
			}
			image := frame.fallback
			if texture.Image != nil {
				image = texture.Image
			}
			var sampler int
			if texture.Repeat {
				sampler |= 1
			}
			if texture.NearestMip {
				sampler |= 2
			}
			slots[slot] = vk.DescriptorImageInfo{
				Sampler: p.samplers[sampler], ImageView: image.image.view, ImageLayout: vk.IMAGE_LAYOUT_SHADER_READ_ONLY_OPTIMAL,
			}
		}
		set := sets[setIndex]
		m.setsByDraw[i] = set
		writes = append(writes, vk.WriteDescriptorSet{DstSet: set, DstBinding: 0, DescriptorType: kind, PImageInfo: slots})
		setIndex++
	}
	vk.UpdateDescriptorSets(d.logical, writes, nil)
	clear(writes)
	m.writes = writes[:0]
	return nil
}
