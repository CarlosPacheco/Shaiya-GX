package vulkan

import (
	"fmt"

	vk "github.com/bbredesen/go-vk"
)

type colorCopy struct {
	texture *SpriteTexture
	before  int
	region  vk.Rect2D
}

// NewSceneColorTexture creates a color snapshot that can be sampled after
// CopySceneColor. The caller keeps it across frames of the same size.
func (f *Frame) NewSceneColorTexture() (*SpriteTexture, error) {
	if f.device.dx != nil {
		return f.device.dx.newSceneColor(f)
	}
	t := f.sceneTarget()
	image, err := f.device.newAttachment(vk.Extent3D{Width: t.width, Height: t.height, Depth: 1},
		colorFormat, vk.IMAGE_USAGE_TRANSFER_DST_BIT|vk.IMAGE_USAGE_SAMPLED_BIT, vk.IMAGE_ASPECT_COLOR_BIT)
	if err != nil {
		return nil, err
	}
	return &SpriteTexture{device: f.device, image: image}, nil
}

// CopySceneColor records a snapshot at the current position in the scene
// draw list. Geometry submitted afterward can sample it.
func (f *Frame) CopySceneColor(texture *SpriteTexture, x, y, width, height int32) {
	if texture == nil || texture.device != f.device || texture.closed {
		f.RecordError(fmt.Errorf("invalid Vulkan scene snapshot texture"))
		return
	}
	texture.users++
	f.retained = append(f.retained, texture)
	f.colorCopies = append(f.colorCopies, colorCopy{
		texture: texture,
		before:  len(f.meshes),
		region: vk.Rect2D{
			Offset: vk.Offset2D{X: x, Y: y},
			Extent: vk.Extent2D{Width: uint32(width), Height: uint32(height)},
		},
	})
}

func (c colorCopy) record(cmd vk.CommandBuffer, target *offscreen) {
	src := colorAccess{vk.IMAGE_LAYOUT_TRANSFER_SRC_OPTIMAL, vk.PIPELINE_STAGE_2_COPY_BIT, vk.ACCESS_2_TRANSFER_READ_BIT}
	dst := colorAccess{vk.IMAGE_LAYOUT_TRANSFER_DST_OPTIMAL, vk.PIPELINE_STAGE_2_COPY_BIT, vk.ACCESS_2_TRANSFER_WRITE_BIT}
	vk.CmdEndRendering(cmd)
	transitionColor(cmd, target.color.image, colorTarget, src)
	discard := colorAccess{vk.IMAGE_LAYOUT_UNDEFINED, vk.PIPELINE_STAGE_2_COPY_BIT | vk.PIPELINE_STAGE_2_FRAGMENT_SHADER_BIT,
		vk.ACCESS_2_TRANSFER_WRITE_BIT | vk.ACCESS_2_SHADER_SAMPLED_READ_BIT}
	transitionColor(cmd, c.texture.image.image, discard, dst)
	layout := vk.ImageSubresourceLayers{AspectMask: vk.IMAGE_ASPECT_COLOR_BIT, LayerCount: 1}
	offset := vk.Offset3D{X: c.region.Offset.X, Y: c.region.Offset.Y}
	vk.CmdCopyImage(cmd, target.color.image, src.layout, c.texture.image.image, dst.layout, []vk.ImageCopy{{
		SrcSubresource: layout, DstSubresource: layout, SrcOffset: offset, DstOffset: offset,
		Extent: vk.Extent3D{Width: c.region.Extent.Width, Height: c.region.Extent.Height, Depth: 1},
	}})
	transitionColor(cmd, c.texture.image.image, dst, colorSample)
	transitionColor(cmd, target.color.image, src, colorTarget)
	target.resumeScene(cmd)
}
