package vulkan

import (
	"math"

	"github.com/Spelunkern/Shaiya-GX/internal/render/shaders"
	vk "github.com/bbredesen/go-vk"
)

var depthSample = colorAccess{vk.IMAGE_LAYOUT_SHADER_READ_ONLY_OPTIMAL, vk.PIPELINE_STAGE_2_FRAGMENT_SHADER_BIT, vk.ACCESS_2_SHADER_SAMPLED_READ_BIT}

// SetCinematic grades the 3D scene before the interface is drawn. near is the
// near plane of the frame's camera, which turns depth into distance; zero
// turns the pass off.
func (f *Frame) SetCinematic(near float32) { f.cinematic = near }

func (p *postEffects) initCinematic() (err error) {
	t := p.target
	d := t.device
	p.cinematicColor, err = d.newAttachment(vk.Extent3D{Width: t.width, Height: t.height, Depth: 1}, colorFormat,
		vk.IMAGE_USAGE_COLOR_ATTACHMENT_BIT|vk.IMAGE_USAGE_TRANSFER_SRC_BIT, vk.IMAGE_ASPECT_COLOR_BIT)
	if err == nil {
		p.cinematicScreen, err = d.newScreenPassBindings(1, 2)
	}
	if err == nil {
		p.cinematicFilter, err = p.cinematicScreen.pipeline(shaders.CinematicFragmentSPIRV, colorFormat, vk.FORMAT_UNDEFINED, false)
	}
	if err == nil {
		p.cinematicInput, err = p.cinematicScreen.newInput(t.color.view)
	}
	if err == nil {
		vk.UpdateDescriptorSets(d.logical, []vk.WriteDescriptorSet{{
			DstSet: p.cinematicInput, DstBinding: 1, DescriptorType: vk.DESCRIPTOR_TYPE_COMBINED_IMAGE_SAMPLER,
			PImageInfo: []vk.DescriptorImageInfo{{
				Sampler: p.cinematicScreen.sampler, ImageView: t.depth.view, ImageLayout: depthSample.layout,
			}},
		}}, nil)
	}
	return err
}

func (p *postEffects) cinematic(cmd vk.CommandBuffer, near float32) {
	t := p.target
	vk.CmdEndRendering(cmd)
	transitionColor(cmd, t.color.image, colorTarget, colorSample)
	transitionDepth(cmd, t.depth.image, depthTarget, depthSample)
	transitionColor(cmd, p.cinematicColor.image, colorUndefined, colorTarget)
	beginColor(cmd, p.cinematicColor.view, t.width, t.height)
	p.cinematicScreen.draw(cmd, p.cinematicFilter, p.cinematicInput, t.width, t.height, [3]uint32{math.Float32bits(near)})
	vk.CmdEndRendering(cmd)
	transitionDepth(cmd, t.depth.image, depthSample, depthTarget)
	copyPostColor(cmd, t, p.cinematicColor)
	t.resume(cmd)
}
