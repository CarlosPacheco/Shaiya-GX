package vulkan

import vk "github.com/bbredesen/go-vk"

// sceneLayouts are shared by every scene pass. Scene pipelines are cached on
// the device and the NVIDIA driver keeps using the layouts they were built with,
// so destroying one with its frame crashes later draws. Each is created on first
// use and lives until the pipelines are destroyed.
type sceneLayouts struct {
	set, mapSet, crowdSet       vk.DescriptorSetLayout
	scene, mapped, crowd, batch vk.PipelineLayout
	effect, packedEffect        vk.PipelineLayout
}

func (d *Device) descriptorSetLayout(slot *vk.DescriptorSetLayout, bindings []vk.DescriptorSetLayoutBinding) (vk.DescriptorSetLayout, error) {
	if *slot == 0 {
		layout, err := vk.CreateDescriptorSetLayout(d.logical, &vk.DescriptorSetLayoutCreateInfo{PBindings: bindings}, nil)
		if err != nil {
			return 0, err
		}
		*slot = layout
	}
	return *slot, nil
}

func (d *Device) pipelineLayout(slot *vk.PipelineLayout, sets ...vk.DescriptorSetLayout) (vk.PipelineLayout, error) {
	if *slot == 0 {
		layout, err := vk.CreatePipelineLayout(d.logical, &vk.PipelineLayoutCreateInfo{PSetLayouts: sets}, nil)
		if err != nil {
			return 0, err
		}
		*slot = layout
	}
	return *slot, nil
}

func (l *sceneLayouts) close(d *Device) {
	for _, layout := range []vk.PipelineLayout{l.scene, l.mapped, l.crowd, l.batch, l.effect, l.packedEffect} {
		if layout != 0 {
			vk.DestroyPipelineLayout(d.logical, layout, nil)
		}
	}
	for _, layout := range []vk.DescriptorSetLayout{l.set, l.mapSet, l.crowdSet} {
		if layout != 0 {
			vk.DestroyDescriptorSetLayout(d.logical, layout, nil)
		}
	}
	*l = sceneLayouts{}
}
