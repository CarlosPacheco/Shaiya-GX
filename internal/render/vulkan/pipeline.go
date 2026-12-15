package vulkan

import (
	"encoding/binary"
	"fmt"
	"unsafe"

	vk "github.com/bbredesen/go-vk"
)

type graphicsPipeline struct {
	vertex, fragment []byte
	input            vk.PipelineVertexInputStateCreateInfo
	assembly         vk.PipelineInputAssemblyStateCreateInfo
	raster           vk.PipelineRasterizationStateCreateInfo
	depth            vk.PipelineDepthStencilStateCreateInfo
	blend            []vk.PipelineColorBlendAttachmentState
	colorFormats     []vk.Format
	depthFormat      vk.Format
	samples          vk.SampleCountFlagBits
	layout           vk.PipelineLayout
}

func (d *Device) newShaderModule(code []byte) (vk.ShaderModule, error) {
	const spirvMagic = 0x07230203
	if len(code) < 20 || len(code)%4 != 0 || binary.LittleEndian.Uint32(code) != spirvMagic {
		return 0, fmt.Errorf("invalid SPIR-V module")
	}
	// Read the file encoding into an aligned array of native words.
	words := make([]uint32, len(code)/4)
	for i := range words {
		words[i] = binary.LittleEndian.Uint32(code[i*4:])
	}
	return vk.CreateShaderModule(d.logical, &vk.ShaderModuleCreateInfo{
		CodeSize: uintptr(len(code)), PCode: &words[0],
	}, nil)
}

func (d *Device) newGraphicsPipeline(config graphicsPipeline) (vk.Pipeline, error) {
	vertex, err := d.newShaderModule(config.vertex)
	if err != nil {
		return 0, fmt.Errorf("create Vulkan vertex module: %w", err)
	}
	defer vk.DestroyShaderModule(d.logical, vertex, nil)
	fragment, err := d.newShaderModule(config.fragment)
	if err != nil {
		return 0, fmt.Errorf("create Vulkan fragment module: %w", err)
	}
	defer vk.DestroyShaderModule(d.logical, fragment, nil)
	rendering := (&vk.PipelineRenderingCreateInfo{
		PColorAttachmentFormats: config.colorFormats,
		DepthAttachmentFormat:   config.depthFormat,
	}).Vulkanize()
	if d.pipelineCache == 0 {
		// Cache driver compilation shared by scene, sprite and post pipelines.
		// A failed cache allocation still permits compiling the pipeline.
		d.makePipelineCache()
	}
	pipelines, err := vk.CreateGraphicsPipelines(d.logical, d.pipelineCache, []vk.GraphicsPipelineCreateInfo{{
		PNext: unsafe.Pointer(rendering),
		PStages: []vk.PipelineShaderStageCreateInfo{
			{Stage: vk.SHADER_STAGE_VERTEX_BIT, Module: vertex, PName: "main"},
			{Stage: vk.SHADER_STAGE_FRAGMENT_BIT, Module: fragment, PName: "main"},
		},
		PVertexInputState:   &config.input,
		PInputAssemblyState: &config.assembly,
		PViewportState: &vk.PipelineViewportStateCreateInfo{
			PViewports: []vk.Viewport{{}},
			PScissors:  []vk.Rect2D{{}},
		},
		PRasterizationState: &config.raster,
		PMultisampleState: &vk.PipelineMultisampleStateCreateInfo{
			RasterizationSamples: config.samples,
		},
		PDepthStencilState: &config.depth,
		PColorBlendState: &vk.PipelineColorBlendStateCreateInfo{
			PAttachments: config.blend,
		},
		PDynamicState: &vk.PipelineDynamicStateCreateInfo{
			PDynamicStates: []vk.DynamicState{vk.DYNAMIC_STATE_VIEWPORT, vk.DYNAMIC_STATE_SCISSOR},
		},
		Layout: config.layout,
	}}, nil)
	if err != nil {
		for _, pipeline := range pipelines {
			if pipeline != 0 {
				vk.DestroyPipeline(d.logical, pipeline, nil)
			}
		}
		return 0, fmt.Errorf("create Vulkan graphics pipeline: %w", err)
	}
	return pipelines[0], nil
}

func viewport(cmd vk.CommandBuffer, width, height uint32) {
	vk.CmdSetViewport(cmd, 0, []vk.Viewport{{
		Width: float32(width), Height: float32(height), MaxDepth: 1,
	}})
	vk.CmdSetScissor(cmd, 0, []vk.Rect2D{{Extent: vk.Extent2D{Width: width, Height: height}}})
}
