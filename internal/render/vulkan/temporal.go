package vulkan

import (
	"fmt"
	"unsafe"

	"github.com/Spelunkern/Shaiya-GX/internal/render/shaders"
	vk "github.com/bbredesen/go-vk"
)

type temporalParams struct {
	reprojection [16]float32
	jitter       [2]float32
	historyValid int32
	infinity     float32
}

type temporalFrame struct {
	view, projection [16]float32
	params           temporalParams
}

type temporalSurface struct {
	color, depth attachment
}

type temporalAA struct {
	target       *offscreen
	layout       vk.PipelineLayout
	setLayout    vk.DescriptorSetLayout
	pool         vk.DescriptorPool
	set          vk.DescriptorSet
	color, depth vk.Sampler
	pipeline     vk.Pipeline
	history      [2]temporalSurface
	last         temporalFrame
	index        int
	valid        bool
}

func newTemporalAA(t *offscreen) (*temporalAA, error) {
	tp := &temporalAA{target: t}
	d := t.device
	const kind = vk.DESCRIPTOR_TYPE_COMBINED_IMAGE_SAMPLER
	bindings := make([]vk.DescriptorSetLayoutBinding, 4)
	for i := range bindings {
		bindings[i] = vk.DescriptorSetLayoutBinding{
			Binding: uint32(i), DescriptorType: kind, DescriptorCount: 1, StageFlags: vk.SHADER_STAGE_FRAGMENT_BIT,
		}
	}
	var err error
	tp.setLayout, err = vk.CreateDescriptorSetLayout(d.logical, &vk.DescriptorSetLayoutCreateInfo{PBindings: bindings}, nil)
	if err == nil {
		tp.layout, err = vk.CreatePipelineLayout(d.logical, &vk.PipelineLayoutCreateInfo{
			PSetLayouts: []vk.DescriptorSetLayout{tp.setLayout}, PPushConstantRanges: []vk.PushConstantRange{{
				StageFlags: vk.SHADER_STAGE_FRAGMENT_BIT, Size: uint32(unsafe.Sizeof(temporalParams{})),
			}},
		}, nil)
	}
	if err == nil {
		tp.pool, err = vk.CreateDescriptorPool(d.logical, &vk.DescriptorPoolCreateInfo{
			MaxSets: 1, PPoolSizes: []vk.DescriptorPoolSize{{Typ: kind, DescriptorCount: 4}},
		}, nil)
	}
	if err == nil {
		var sets []vk.DescriptorSet
		sets, err = vk.AllocateDescriptorSets(d.logical, &vk.DescriptorSetAllocateInfo{
			DescriptorPool: tp.pool, PSetLayouts: []vk.DescriptorSetLayout{tp.setLayout},
		})
		if err == nil {
			tp.set = sets[0]
		}
	}
	if err == nil {
		tp.color, err = tp.sampler(vk.FILTER_LINEAR)
	}
	if err == nil {
		tp.depth, err = tp.sampler(vk.FILTER_NEAREST)
	}
	if err == nil {
		tp.pipeline, err = d.newGraphicsPipeline(graphicsPipeline{
			vertex: shaders.FullscreenVertexSPIRV, fragment: shaders.TemporalFragmentSPIRV,
			assembly: vk.PipelineInputAssemblyStateCreateInfo{Topology: vk.PRIMITIVE_TOPOLOGY_TRIANGLE_LIST},
			raster:   vk.PipelineRasterizationStateCreateInfo{LineWidth: 1},
			depth: vk.PipelineDepthStencilStateCreateInfo{
				DepthTestEnable: true, DepthWriteEnable: true, DepthCompareOp: vk.COMPARE_OP_ALWAYS,
			},
			blend: []vk.PipelineColorBlendAttachmentState{{
				ColorWriteMask: vk.COLOR_COMPONENT_R_BIT | vk.COLOR_COMPONENT_G_BIT | vk.COLOR_COMPONENT_B_BIT | vk.COLOR_COMPONENT_A_BIT,
			}},
			colorFormats: []vk.Format{colorFormat}, depthFormat: t.depthFormat, samples: vk.SAMPLE_COUNT_1_BIT, layout: tp.layout,
		})
	}
	if err == nil {
		for i := range tp.history {
			if err = tp.createHistory(&tp.history[i]); err != nil {
				break
			}
		}
	}
	if err != nil {
		tp.close()
		return nil, fmt.Errorf("initialize Vulkan temporal antialiasing: %w", err)
	}
	return tp, nil
}

func (p *temporalAA) sampler(filter vk.Filter) (vk.Sampler, error) {
	return vk.CreateSampler(p.target.device.logical, &vk.SamplerCreateInfo{
		MagFilter: filter, MinFilter: filter, AddressModeU: vk.SAMPLER_ADDRESS_MODE_CLAMP_TO_EDGE,
		AddressModeV: vk.SAMPLER_ADDRESS_MODE_CLAMP_TO_EDGE, AddressModeW: vk.SAMPLER_ADDRESS_MODE_CLAMP_TO_EDGE,
	}, nil)
}

func (p *temporalAA) createHistory(s *temporalSurface) (err error) {
	t := p.target
	extent := vk.Extent3D{Width: t.width, Height: t.height, Depth: 1}
	const usage = vk.IMAGE_USAGE_SAMPLED_BIT | vk.IMAGE_USAGE_TRANSFER_SRC_BIT
	s.color, err = t.device.newAttachment(extent, colorFormat, usage|vk.IMAGE_USAGE_COLOR_ATTACHMENT_BIT, vk.IMAGE_ASPECT_COLOR_BIT)
	if err == nil {
		s.depth, err = t.device.newAttachment(extent, t.depthFormat, usage|vk.IMAGE_USAGE_DEPTH_STENCIL_ATTACHMENT_BIT, vk.IMAGE_ASPECT_DEPTH_BIT)
	}
	return err
}

func (p *temporalAA) close() {
	d := p.target.device
	vk.DestroyPipeline(d.logical, p.pipeline, nil)
	vk.DestroyDescriptorPool(d.logical, p.pool, nil)
	vk.DestroySampler(d.logical, p.color, nil)
	vk.DestroySampler(d.logical, p.depth, nil)
	vk.DestroyPipelineLayout(d.logical, p.layout, nil)
	vk.DestroyDescriptorSetLayout(d.logical, p.setLayout, nil)
	for _, s := range p.history {
		s.depth.close(d)
		s.color.close(d)
	}
}

func (p *temporalAA) prepare(frame *temporalFrame) {
	t := p.target
	last := temporalSurface{t.color, t.depth}
	if p.valid && frame.params.historyValid != 0 {
		last = p.history[1-p.index]
	} else {
		frame.params.historyValid = 0
	}
	views := [4]vk.ImageView{t.color.view, t.depth.view, last.color.view, last.depth.view}
	samplers := [4]vk.Sampler{p.color, p.depth, p.color, p.depth}
	writes := make([]vk.WriteDescriptorSet, len(views))
	for i, view := range views {
		writes[i] = vk.WriteDescriptorSet{
			DstSet: p.set, DstBinding: uint32(i), DescriptorType: vk.DESCRIPTOR_TYPE_COMBINED_IMAGE_SAMPLER,
			PImageInfo: []vk.DescriptorImageInfo{{Sampler: samplers[i], ImageView: view, ImageLayout: colorSample.layout}},
		}
	}
	vk.UpdateDescriptorSets(t.device.logical, writes, nil)
}

func (p *temporalAA) resolve(cmd vk.CommandBuffer, frame temporalFrame) {
	t := p.target
	next := p.history[p.index]
	vk.CmdEndRendering(cmd)
	transitionColor(cmd, t.color.image, colorTarget, colorSample)
	transitionDepth(cmd, t.depth.image, depthTarget, colorSample)
	transitionColor(cmd, next.color.image, colorUndefined, colorTarget)
	transitionDepth(cmd, next.depth.image, colorUndefined, depthTarget)
	vk.CmdBeginRendering(cmd, &vk.RenderingInfo{
		RenderArea: vk.Rect2D{Extent: vk.Extent2D{Width: t.width, Height: t.height}},
		LayerCount: 1,
		PColorAttachments: []vk.RenderingAttachmentInfo{{
			ImageView: next.color.view, ImageLayout: colorTarget.layout,
			LoadOp: vk.ATTACHMENT_LOAD_OP_DONT_CARE, StoreOp: vk.ATTACHMENT_STORE_OP_STORE,
		}},
		PDepthAttachment: &vk.RenderingAttachmentInfo{
			ImageView: next.depth.view, ImageLayout: depthTarget.layout,
			LoadOp: vk.ATTACHMENT_LOAD_OP_DONT_CARE, StoreOp: vk.ATTACHMENT_STORE_OP_STORE,
		},
	})
	viewport(cmd, t.width, t.height)
	vk.CmdBindPipeline(cmd, vk.PIPELINE_BIND_POINT_GRAPHICS, p.pipeline)
	vk.CmdBindDescriptorSets(cmd, vk.PIPELINE_BIND_POINT_GRAPHICS, p.layout, 0, []vk.DescriptorSet{p.set}, nil)
	data := unsafe.Slice((*byte)(unsafe.Pointer(&frame.params)), unsafe.Sizeof(frame.params))
	vk.CmdPushConstants(cmd, p.layout, vk.SHADER_STAGE_FRAGMENT_BIT, 0, data)
	vk.CmdDraw(cmd, 3, 1, 0, 0)
	vk.CmdEndRendering(cmd)
	copyPostColor(cmd, t, next.color)
	transitionColor(cmd, next.color.image, colorCopySrc, colorSample)
	transitionDepth(cmd, next.depth.image, depthTarget, depthCopySrc)
	transitionDepth(cmd, t.depth.image, colorSample, depthCopyDst)
	layers := vk.ImageSubresourceLayers{AspectMask: vk.IMAGE_ASPECT_DEPTH_BIT, LayerCount: 1}
	vk.CmdCopyImage(cmd, next.depth.image, depthCopySrc.layout, t.depth.image, depthCopyDst.layout, []vk.ImageCopy{{
		SrcSubresource: layers, DstSubresource: layers,
		Extent: vk.Extent3D{Width: t.width, Height: t.height, Depth: 1},
	}})
	transitionDepth(cmd, next.depth.image, depthCopySrc, colorSample)
	transitionDepth(cmd, t.depth.image, depthCopyDst, depthTarget)
	t.beginRendering(cmd, vk.ATTACHMENT_LOAD_OP_LOAD, [4]float32{}, 0, false)
	p.last, p.valid, p.index = frame, true, 1-p.index
}
