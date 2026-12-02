package vulkan

import (
	"fmt"
	"unsafe"

	vk "github.com/bbredesen/go-vk"
)

// SkinInstance matches CrowdInstance's std430 layout on both backends.
type SkinInstance struct {
	World, View, Projection [16]float32
	Palette                 [4]int32
}

// AppendSkinPalettes snapshots the shared bone matrices for a batch.
func (f *Frame) AppendSkinPalettes(palettes [][16]float32) int {
	base := len(f.skinPalettes)
	f.skinPalettes = append(f.skinPalettes, palettes...)
	return base
}

// AddSkinInstances queues one mesh with independent poses and transforms.
func (f *Frame) AddSkinInstances(mesh *Mesh, uniforms SceneUniforms, material MeshMaterial, raster MeshRaster, instances []SkinInstance, paletteBase int) {
	if f.err != nil || len(instances) == 0 {
		return
	}
	if mesh == nil || !mesh.skinned || paletteBase < 0 || paletteBase > len(f.skinPalettes) ||
		uint64(len(f.skinInstances))+uint64(len(instances)) > uint64(^uint32(0)) {
		f.err = fmt.Errorf("invalid Vulkan skinned instance draw")
		return
	}
	f.addMesh(mesh, uniforms, material, raster, 0, 0, 0)
	if f.err != nil {
		return
	}
	draw := &f.meshes[len(f.meshes)-1]
	first := len(f.skinInstances)
	draw.instanceFirst, draw.instanceCount = first, uint32(len(instances))
	f.skinInstances = append(f.skinInstances, instances...)
	f.offsetSkinPalettes(first, paletteBase)
}

func (f *Frame) offsetSkinPalettes(first, paletteBase int) {
	available := len(f.skinPalettes) - paletteBase
	for i := first; i < len(f.skinInstances); i++ {
		palette := &f.skinInstances[i].Palette
		offset, count := int(palette[0]), int(palette[1])
		if offset < 0 || count < 0 || count > maxSkinBones || offset > available || count > available-offset {
			f.RecordError(fmt.Errorf("invalid Vulkan skin instance palette range"))
			return
		}
		palette[0] += int32(paletteBase)
	}
}

const SkinBatchGroups = 16

type SkinBatchDraw struct {
	Range     MapMeshRange
	Instances []SkinInstance
	Texture   MapBatchTexture
	AlphaRef  float32
	Unlit     bool
}

// AddSkinBatch submits ordered mesh/material groups using shared pose data.
func (f *Frame) AddSkinBatch(geometry *MapGeometry, groups []SkinBatchDraw, uniforms SceneUniforms, raster MeshRaster, paletteBase int) {
	if f.err != nil || len(groups) == 0 {
		return
	}
	mesh := geometry.packed
	if mesh == nil || !mesh.skinned || len(groups) > min(SkinBatchGroups, f.device.MapBatchLimit()) ||
		paletteBase < 0 || paletteBase > len(f.skinPalettes) {
		f.RecordError(fmt.Errorf("invalid Vulkan skin batch"))
		return
	}
	for i, group := range groups {
		// Skinned draws use the projector's uniform space for alpha cutoffs.
		uniforms.Projector[i] = group.AlphaRef
	}
	f.addMesh(mesh, uniforms, MeshMaterial{}, raster, 0, 0, 0)
	if f.err != nil {
		return
	}
	draw := &f.meshes[len(f.meshes)-1]
	draw.mapTextureFirst, draw.mapTextureCount = len(f.mapTextures), len(groups)
	draw.indirectFirst, draw.indirectCount = len(f.indirect), len(groups)
	for slot, group := range groups {
		first := len(f.skinInstances)
		r := group.Range
		if len(group.Instances) == 0 || uint64(first)+uint64(len(group.Instances)) > uint64(^uint32(0)) ||
			r.indexCount == 0 || r.firstIndex > mesh.indexCount || r.indexCount > mesh.indexCount-r.firstIndex {
			f.RecordError(fmt.Errorf("invalid Vulkan skin batch range"))
			return
		}
		if !f.retainStreamedRange(geometry, r) || !f.retainMapTexture(group.Texture) {
			return
		}
		f.skinInstances = append(f.skinInstances, group.Instances...)
		f.offsetSkinPalettes(first, paletteBase)
		material := int32(slot)
		if group.Unlit {
			// The bit above the 16 texture slots selects full ambient light.
			material |= SkinBatchGroups
		}
		for i := first; i < len(f.skinInstances); i++ {
			f.skinInstances[i].Palette[3] = material
		}
		f.indirect = append(f.indirect, vk.DrawIndexedIndirectCommand{
			IndexCount: r.indexCount, InstanceCount: uint32(len(group.Instances)), FirstIndex: r.firstIndex,
			VertexOffset: r.baseVertex, FirstInstance: uint32(first),
		})
	}
}

type skinCrowdPass struct {
	setLayout                   vk.DescriptorSetLayout
	layout, batchLayout         vk.PipelineLayout
	pool                        vk.DescriptorPool
	set                         vk.DescriptorSet
	instances, palettes         allocation
	instanceBytes, paletteBytes int
}

func (p *skinCrowdPass) close(d *Device) {
	p.instances.close(d)
	p.palettes.close(d)
	if p.pool != 0 {
		vk.DestroyDescriptorPool(d.logical, p.pool, nil)
	}
	if p.batchLayout != 0 {
		vk.DestroyPipelineLayout(d.logical, p.batchLayout, nil)
	}
	if p.layout != 0 {
		vk.DestroyPipelineLayout(d.logical, p.layout, nil)
	}
	if p.setLayout != 0 {
		vk.DestroyDescriptorSetLayout(d.logical, p.setLayout, nil)
	}
	*p = skinCrowdPass{}
}

func (p *skinCrowdPass) init(d *Device, sceneLayout vk.DescriptorSetLayout) (err error) {
	defer func() {
		if err != nil {
			p.close(d)
		}
	}()
	const storage = vk.DESCRIPTOR_TYPE_STORAGE_BUFFER
	bindings := []vk.DescriptorSetLayoutBinding{
		{Binding: 0, DescriptorType: storage, DescriptorCount: 1, StageFlags: vk.SHADER_STAGE_VERTEX_BIT},
		{Binding: 1, DescriptorType: storage, DescriptorCount: 1, StageFlags: vk.SHADER_STAGE_VERTEX_BIT},
	}
	p.setLayout, err = vk.CreateDescriptorSetLayout(d.logical, &vk.DescriptorSetLayoutCreateInfo{PBindings: bindings}, nil)
	if err != nil {
		return err
	}
	p.layout, err = vk.CreatePipelineLayout(d.logical, &vk.PipelineLayoutCreateInfo{
		PSetLayouts: []vk.DescriptorSetLayout{sceneLayout, p.setLayout},
	}, nil)
	if err != nil {
		return err
	}
	p.pool, err = vk.CreateDescriptorPool(d.logical, &vk.DescriptorPoolCreateInfo{
		MaxSets: 1, PPoolSizes: []vk.DescriptorPoolSize{{Typ: storage, DescriptorCount: 2}},
	}, nil)
	if err != nil {
		return err
	}
	sets, err := vk.AllocateDescriptorSets(d.logical, &vk.DescriptorSetAllocateInfo{
		DescriptorPool: p.pool, PSetLayouts: []vk.DescriptorSetLayout{p.setLayout},
	})
	if err != nil {
		return err
	}
	p.set = sets[0]
	return nil
}

func (p *scenePass) prepareSkinCrowd(f *Frame) error {
	crowd := &p.crowd
	if crowd.set == 0 {
		if err := crowd.init(p.device, p.setLayout); err != nil {
			return fmt.Errorf("create Vulkan skin crowd descriptors: %w", err)
		}
	}
	if p.mapDescriptors.layout != 0 && crowd.batchLayout == 0 {
		var err error
		crowd.batchLayout, err = vk.CreatePipelineLayout(p.device.logical, &vk.PipelineLayoutCreateInfo{
			PSetLayouts: []vk.DescriptorSetLayout{p.setLayout, crowd.setLayout, p.mapDescriptors.layout},
		}, nil)
		if err != nil {
			return err
		}
	}
	instances := unsafe.Slice((*byte)(unsafe.Pointer(&f.skinInstances[0])), len(f.skinInstances)*int(unsafe.Sizeof(SkinInstance{})))
	var emptyPalette [64]byte
	palettes := emptyPalette[:]
	if len(f.skinPalettes) > 0 {
		palettes = unsafe.Slice((*byte)(unsafe.Pointer(&f.skinPalettes[0])), len(f.skinPalettes)*64)
	}
	if max(len(instances), len(palettes)) > p.device.maxStorageRange {
		return fmt.Errorf("Vulkan skin crowd exceeds adapter storage range")
	}
	const usage = vk.BUFFER_USAGE_STORAGE_BUFFER_BIT
	if err := p.uploadGeometry(&crowd.instances, &crowd.instanceBytes, usage, instances); err != nil {
		return err
	}
	if err := p.uploadGeometry(&crowd.palettes, &crowd.paletteBytes, usage, palettes); err != nil {
		return err
	}
	const storage = vk.DESCRIPTOR_TYPE_STORAGE_BUFFER
	vk.UpdateDescriptorSets(p.device.logical, []vk.WriteDescriptorSet{
		{DstSet: crowd.set, DstBinding: 0, DescriptorType: storage, PBufferInfo: []vk.DescriptorBufferInfo{
			{Buffer: crowd.instances.buffer, Rang: vk.DeviceSize(len(instances))},
		}},
		{DstSet: crowd.set, DstBinding: 1, DescriptorType: storage, PBufferInfo: []vk.DescriptorBufferInfo{
			{Buffer: crowd.palettes.buffer, Rang: vk.DeviceSize(len(palettes))},
		}},
	}, nil)
	return nil
}
