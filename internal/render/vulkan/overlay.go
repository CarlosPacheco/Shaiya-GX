package vulkan

import vk "github.com/bbredesen/go-vk"

type sceneOverlay struct {
	viewport           vk.Viewport
	scissor            vk.Rect2D
	sprites            int
	firstMesh, endMesh int
}

// InViewport records geometry between previously queued and subsequent UI
// sprites. The geometry uses ordinary depth within its own rectangle.
func (f *Frame) InViewport(x, y, width, height int, draw func()) {
	f.spriteFence = len(f.batches)
	left, bottom := max(0, x), max(0, y)
	right := min(int(f.target.width), x+width)
	top := min(int(f.target.height), y+height)
	if width <= 0 || height <= 0 || right <= left || top <= bottom {
		first := len(f.meshes)
		draw()
		f.overlays = append(f.overlays, sceneOverlay{
			sprites: len(f.batches), firstMesh: first, endMesh: len(f.meshes),
		})
		return
	}
	overlay := sceneOverlay{
		viewport: vk.Viewport{X: float32(x), Y: float32(y), Width: float32(width), Height: float32(height), MaxDepth: 1},
		scissor: vk.Rect2D{
			Offset: vk.Offset2D{X: int32(left), Y: int32(bottom)},
			Extent: vk.Extent2D{Width: uint32(right - left), Height: uint32(top - bottom)},
		},
		sprites: len(f.batches), firstMesh: len(f.meshes),
	}
	draw()
	overlay.endMesh = len(f.meshes)
	f.overlays = append(f.overlays, overlay)
}

func (f *Frame) drawOverlays(cmd vk.CommandBuffer) {
	first := 0
	for _, overlay := range f.overlays {
		f.pass.draw(cmd, f.batches[first:overlay.sprites], first)
		first = overlay.sprites
		if overlay.scissor.Extent.Width == 0 {
			continue
		}
		var clear vk.ClearValue
		clear.AsDepthStencil(vk.ClearDepthStencilValue{Depth: 1})
		vk.CmdClearAttachments(cmd, []vk.ClearAttachment{{
			AspectMask: vk.IMAGE_ASPECT_DEPTH_BIT, ClearValue: clear,
		}}, []vk.ClearRect{{Rect: overlay.scissor, LayerCount: 1}})
		if overlay.endMesh > overlay.firstMesh {
			vk.CmdSetViewport(cmd, 0, []vk.Viewport{overlay.viewport})
			vk.CmdSetScissor(cmd, 0, []vk.Rect2D{overlay.scissor})
			f.scene.draw(cmd, f.meshes[overlay.firstMesh:overlay.endMesh], overlay.firstMesh)
			viewport(cmd, f.target.width, f.target.height)
		}
	}
	f.pass.draw(cmd, f.batches[first:], first)
}
