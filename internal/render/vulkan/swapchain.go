//go:build linux || windows

package vulkan

import (
	"errors"
	"fmt"
	"image"
	"math"
	"slices"
	"time"

	"github.com/Spelunkern/Shaiya-GX/internal/render/shaders"
	vk "github.com/bbredesen/go-vk"
	"github.com/go-gl/glfw/v3.4/glfw"
)

const FramesInFlight = 2

// Window owns a Vulkan device and presentation resources for a GLFW no-API
// window. Close it before destroying the GLFW window.
type Window struct {
	dx          dxPresenter // non-nil when DirectX 11 presents
	uncap       bool
	device      *Device
	chain       swapchain
	framebuffer vk.Extent2D
	stale       bool
	slots       [FramesInFlight]presentSlot
}

type presentSlot struct {
	submission   frameSubmission
	acquired     vk.Semaphore
	presentation windowPresentation
}

type swapchain struct {
	handle vk.SwapchainKHR
	extent vk.Extent2D
	format vk.Format
	images []presentImage
}

type presentImage struct {
	image    vk.Image
	view     vk.ImageView
	rendered vk.Semaphore
}

type windowPresentation struct {
	screen   *screenPass
	pipeline vk.Pipeline
	format   vk.Format
	input    vk.DescriptorSet
}

// OpenWindow initializes Vulkan presentation for a GLFW window.
func OpenWindow(window *glfw.Window, validation bool) (*Window, error) {
	surface, err := windowSurface(window)
	if err != nil {
		return nil, err
	}
	d, err := openDevice(validation, surface)
	if err != nil {
		return nil, err
	}
	w := &Window{device: d}
	for i := range w.slots {
		slot := &w.slots[i]
		slot.submission.device = d
		if err := d.initCommands(&slot.submission.commands); err != nil {
			w.Close()
			return nil, err
		}
		slot.acquired, err = vk.CreateSemaphore(d.logical, &vk.SemaphoreCreateInfo{}, nil)
		if err != nil {
			w.Close()
			return nil, fmt.Errorf("create Vulkan acquisition semaphore: %w", err)
		}
	}
	return w, nil
}

// WaitForSlot makes the slot's submitted resources available for reuse.
func (w *Window) WaitForSlot(slot int) error {
	if w.dx != nil {
		return nil
	}
	if slot < 0 || slot >= len(w.slots) {
		return errors.New("invalid Vulkan presentation slot")
	}
	return w.slots[slot].submission.wait()
}

func (w *Window) Drain() error {
	if w.dx != nil {
		return nil
	}
	for i := range w.slots {
		if err := w.WaitForSlot(i); err != nil {
			return err
		}
	}
	return nil
}

// Close waits for Vulkan work and releases the swapchain and device.
func (w *Window) Close() {
	if w.device == nil {
		return
	}
	if w.dx != nil {
		w.dx.close()
		w.device.Close()
		*w = Window{}
		return
	}
	d := w.device
	_ = w.Drain()
	_ = vk.DeviceWaitIdle(d.logical)
	d.lastPresent = nil
	for i := range w.slots {
		slot := &w.slots[i]
		slot.presentation.close(d)
		d.closeCommands(&slot.submission.commands)
		if slot.acquired != 0 {
			vk.DestroySemaphore(d.logical, slot.acquired, nil)
		}
	}
	w.chain.close(d)
	d.Close()
	*w = Window{}
}

func (s *swapchain) close(d *Device) {
	for _, image := range s.images {
		if image.rendered != 0 {
			vk.DestroySemaphore(d.logical, image.rendered, nil)
		}
		if image.view != 0 {
			vk.DestroyImageView(d.logical, image.view, nil)
		}
	}
	if s.handle != 0 {
		vk.DestroySwapchainKHR(d.logical, s.handle, nil)
	}
	*s = swapchain{}
}

// SetVSync applies the requested presentation pacing at the next frame.
func (w *Window) SetVSync(on bool) {
	if w.dx != nil {
		w.dx.setVSync(on)
		return
	}
	if w.uncap == !on {
		return
	}
	w.uncap, w.stale = !on, true
}

func (w *Window) tryResize(framebuffer vk.Extent2D) error {
	d := w.device
	caps, err := vk.GetPhysicalDeviceSurfaceCapabilitiesKHR(d.physical, d.surface)
	if err != nil {
		return fmt.Errorf("query Vulkan surface capabilities: %w", err)
	}
	extent := caps.CurrentExtent
	if extent.Width == math.MaxUint32 {
		extent.Width = min(max(framebuffer.Width, caps.MinImageExtent.Width), caps.MaxImageExtent.Width)
		extent.Height = min(max(framebuffer.Height, caps.MinImageExtent.Height), caps.MaxImageExtent.Height)
	}
	if extent.Width == 0 || extent.Height == 0 {
		return nil
	}
	if caps.SupportedUsageFlags&vk.IMAGE_USAGE_COLOR_ATTACHMENT_BIT == 0 {
		return errors.New("Vulkan surface cannot be used as a color attachment")
	}
	formats, err := vk.GetPhysicalDeviceSurfaceFormatsKHR(d.physical, d.surface)
	if err != nil {
		return fmt.Errorf("query Vulkan surface color formats: %w", err)
	}
	format, err := presentationFormat(formats)
	if err != nil {
		return err
	}
	imageCount := caps.MinImageCount + 1
	if caps.MaxImageCount != 0 {
		imageCount = min(imageCount, caps.MaxImageCount)
	}
	if w.chain.handle != 0 {
		if err := w.Drain(); err != nil {
			return err
		}
		if err := vk.DeviceWaitIdle(d.logical); err != nil {
			return fmt.Errorf("wait before recreating Vulkan swapchain: %w", err)
		}
	}
	mode := vk.PRESENT_MODE_FIFO_KHR
	if w.uncap {
		modes, err := vk.GetPhysicalDeviceSurfacePresentModesKHR(d.physical, d.surface)
		if err != nil {
			return fmt.Errorf("query Vulkan present modes: %w", err)
		}
		for _, candidate := range []vk.PresentModeKHR{vk.PRESENT_MODE_IMMEDIATE_KHR, vk.PRESENT_MODE_MAILBOX_KHR} {
			if slices.Contains(modes, candidate) {
				mode = candidate
				break
			}
		}
	}
	handle, err := vk.CreateSwapchainKHR(d.logical, &vk.SwapchainCreateInfoKHR{
		Surface: d.surface, OldSwapchain: w.chain.handle,
		MinImageCount: imageCount, ImageFormat: format.Format, ImageColorSpace: format.ColorSpace,
		ImageExtent: extent, ImageArrayLayers: 1, ImageUsage: vk.IMAGE_USAGE_COLOR_ATTACHMENT_BIT,
		ImageSharingMode: vk.SHARING_MODE_EXCLUSIVE, PreTransform: caps.CurrentTransform,
		CompositeAlpha: compositeAlpha(caps.SupportedCompositeAlpha), PresentMode: mode,
		Clipped: true,
	}, nil)
	// Creating a replacement retires oldSwapchain even if creation fails.
	w.chain.close(d)
	if err != nil {
		return fmt.Errorf("create Vulkan swapchain: %w", err)
	}
	next := swapchain{handle: handle, extent: extent, format: format.Format}
	if err := next.openImages(d, format.Format); err != nil {
		next.close(d)
		return err
	}
	w.chain, w.framebuffer, w.stale = next, framebuffer, false
	return nil
}

func presentationFormat(formats []vk.SurfaceFormatKHR) (vk.SurfaceFormatKHR, error) {
	// GX produces display-encoded RGB in RGBA8. A UNORM presentation
	// attachment preserves those values with the usual desktop colorspace.
	for _, want := range []vk.Format{colorFormat, vk.FORMAT_B8G8R8A8_UNORM} {
		for _, format := range formats {
			if format.Format == want && format.ColorSpace == vk.COLOR_SPACE_SRGB_NONLINEAR_KHR {
				return format, nil
			}
		}
	}
	return vk.SurfaceFormatKHR{}, fmt.Errorf("Vulkan surface has no 8-bit UNORM SDR format: %v", formats)
}

func compositeAlpha(supported vk.CompositeAlphaFlagsKHR) vk.CompositeAlphaFlagBitsKHR {
	// Opaque is the lowest bit. Select the first supported bit if the
	// compositor only exposes another mode.
	return vk.CompositeAlphaFlagBitsKHR(supported & -supported)
}

func (s *swapchain) openImages(d *Device, format vk.Format) error {
	images, err := vk.GetSwapchainImagesKHR(d.logical, s.handle)
	if err != nil {
		return fmt.Errorf("get Vulkan swapchain images: %w", err)
	}
	s.images = make([]presentImage, len(images))
	for i, handle := range images {
		image := &s.images[i]
		image.image = handle
		image.view, err = vk.CreateImageView(d.logical, &vk.ImageViewCreateInfo{
			Image: handle, ViewType: vk.IMAGE_VIEW_TYPE_2D, Format: format,
			SubresourceRange: subresources(vk.IMAGE_ASPECT_COLOR_BIT),
		}, nil)
		if err != nil {
			return fmt.Errorf("create Vulkan swapchain image view: %w", err)
		}
		// Acquire is per submitted frame. The presentation wait semaphore
		// is per image because only reacquiring it proves that wait ended.
		image.rendered, err = vk.CreateSemaphore(d.logical, &vk.SemaphoreCreateInfo{}, nil)
		if err != nil {
			return fmt.Errorf("create Vulkan presentation semaphore: %w", err)
		}
	}
	return nil
}

func (w *Window) draw(width, height int, clear [4]float32, draw func(vk.CommandBuffer, vk.Extent2D)) (bool, error) {
	return w.present(width, height, 0, nil, false, nil, func(cmd vk.CommandBuffer, image presentImage, extent vk.Extent2D) {
		image.begin(cmd, extent, clear)
		if draw != nil {
			draw(cmd, extent)
		}
		image.end(cmd)
	})
}

func (w *Window) Device() *Device { return w.device }

// PresentFrame records the scene, UI and postprocess, then presents its GPU
// output. The final sampling pass maps GX's bottom-up coordinates to the window.
func (w *Window) PresentFrame(width, height int, frame *Frame, clear [4]float32) (bool, error) {
	if w.dx != nil {
		ok, _, err := w.dx.present(frame, width, height, clear, false)
		return ok, err
	}
	return w.presentFrame(width, height, 0, frame, clear, false, false)
}

func (w *Window) PresentCapture(width, height int, frame *Frame, clear [4]float32) (*image.NRGBA, error) {
	if w.dx != nil {
		_, shot, err := w.dx.present(frame, width, height, clear, true)
		return shot, err
	}
	presented, err := w.presentFrame(width, height, 0, frame, clear, true, false)
	if err != nil || !presented {
		return nil, err
	}
	return frame.target.readPixels()
}

// PresentAsync enqueues a frame and keeps its resources until its slot fence.
func (w *Window) PresentAsync(width, height, slot int, frame *Frame, clear [4]float32) (bool, error) {
	if w.dx != nil {
		ok, _, err := w.dx.present(frame, width, height, clear, false)
		return ok, err
	}
	return w.presentFrame(width, height, slot, frame, clear, false, true)
}

func (w *Window) presentFrame(width, height, slot int, frame *Frame, clear [4]float32, capture, async bool) (bool, error) {
	if frame == nil || frame.device != w.device {
		return false, errors.New("Vulkan frame belongs to another device or is closed")
	}
	if err := w.WaitForSlot(slot); err != nil {
		return false, err
	}
	if frame.pending != nil {
		if err := frame.pending.wait(); err != nil {
			return false, err
		}
	}
	p := &w.slots[slot].presentation
	return w.present(width, height, slot, frame, async, func() error {
		if err := frame.prepare(); err != nil {
			return err
		}
		return p.prepare(w.device, w.chain.format, frame.output().view)
	}, func(cmd vk.CommandBuffer, image presentImage, extent vk.Extent2D) {
		output := frame.record(cmd, clear)
		if capture {
			frame.target.copyToBuffer(cmd, output.image)
			from := colorAccess{vk.IMAGE_LAYOUT_TRANSFER_SRC_OPTIMAL, vk.PIPELINE_STAGE_2_COPY_BIT, vk.ACCESS_2_TRANSFER_READ_BIT}
			transitionColor(cmd, output.image, from, colorSample)
		} else {
			transitionColor(cmd, output.image, colorTarget, colorSample)
		}
		image.begin(cmd, extent, clear)
		p.screen.draw(cmd, p.pipeline, p.input, extent.Width, extent.Height, [3]uint32{0, 1, 1})
		image.end(cmd)
	})
}

func (p *windowPresentation) prepare(d *Device, format vk.Format, view vk.ImageView) (err error) {
	if p.screen == nil {
		p.screen, err = d.newScreenPass(1)
		if err != nil {
			return err
		}
	}
	if p.pipeline == 0 || p.format != format {
		pipeline, err := p.screen.pipeline(shaders.ToneFragmentSPIRV, format, vk.FORMAT_UNDEFINED, false)
		if err != nil {
			return err
		}
		if p.pipeline != 0 {
			vk.DestroyPipeline(d.logical, p.pipeline, nil)
		}
		p.pipeline, p.format = pipeline, format
	}
	if p.input == 0 {
		p.input, err = p.screen.newInput(view)
		if err != nil {
			return err
		}
	} else {
		p.screen.updateInput(p.input, view)
	}
	return nil
}

func (p *windowPresentation) close(d *Device) {
	if p.pipeline != 0 {
		vk.DestroyPipeline(d.logical, p.pipeline, nil)
	}
	if p.screen != nil {
		p.screen.close()
	}
}

func (w *Window) present(width, height, indexSlot int, frame *Frame, async bool, prepare func() error, record func(vk.CommandBuffer, presentImage, vk.Extent2D)) (bool, error) {
	if width <= 0 || height <= 0 {
		return false, nil
	}
	size := vk.Extent2D{Width: uint32(width), Height: uint32(height)}
	if w.chain.handle == 0 || w.stale || size != w.framebuffer {
		if err := w.tryResize(size); err != nil {
			if errors.Is(err, vk.ERROR_OUT_OF_DATE_KHR) {
				w.stale = true
				return false, nil
			}
			return false, err
		}
		if w.chain.handle == 0 || size != w.framebuffer || w.stale {
			return false, nil
		}
	}
	if prepare != nil {
		if err := prepare(); err != nil {
			return false, err
		}
	}
	slot := &w.slots[indexSlot]
	if err := slot.submission.wait(); err != nil {
		return false, err
	}
	d := w.device
	index, err := vk.AcquireNextImageKHR(d.logical, w.chain.handle, uint64(100*time.Millisecond), slot.acquired, 0)
	switch err {
	case vk.ERROR_OUT_OF_DATE_KHR:
		w.stale = true
		return false, nil
	case vk.NOT_READY, vk.TIMEOUT:
		return false, nil
	case vk.SUBOPTIMAL_KHR:
		w.stale = true
	case nil:
	default:
		return false, fmt.Errorf("acquire Vulkan window image: %w", err)
	}
	image, extent := w.chain.images[index], w.chain.extent
	err = d.submit(&slot.submission.commands, vk.SubmitInfo2{
		PWaitSemaphoreInfos: []vk.SemaphoreSubmitInfo{{
			Semaphore: slot.acquired, StageMask: vk.PIPELINE_STAGE_2_COLOR_ATTACHMENT_OUTPUT_BIT,
		}},
		PSignalSemaphoreInfos: []vk.SemaphoreSubmitInfo{{
			Semaphore: image.rendered, StageMask: vk.PIPELINE_STAGE_2_ALL_COMMANDS_BIT,
		}},
	}, func(cmd vk.CommandBuffer) { record(cmd, image, extent) })
	if err != nil {
		return false, err
	}
	d.lastPresent = &slot.submission.commands
	if frame != nil {
		slot.submission.frame = frame
		frame.markSubmitted(&slot.submission)
	}
	if !async {
		if err := slot.submission.wait(); err != nil {
			return false, err
		}
	}
	err = vk.QueuePresentKHR(d.queue, &vk.PresentInfoKHR{
		PWaitSemaphores: []vk.Semaphore{image.rendered},
		PSwapchains:     []vk.SwapchainKHR{w.chain.handle}, PImageIndices: []uint32{index},
	})
	switch err {
	case vk.ERROR_OUT_OF_DATE_KHR:
		w.stale = true
		return false, nil
	case vk.SUBOPTIMAL_KHR:
		w.stale = true
	case nil:
	default:
		return false, fmt.Errorf("present Vulkan window image: %w", err)
	}
	return true, nil
}

func (image presentImage) begin(cmd vk.CommandBuffer, extent vk.Extent2D, clear [4]float32) {
	vk.CmdPipelineBarrier2(cmd, &vk.DependencyInfo{PImageMemoryBarriers: []vk.ImageMemoryBarrier2{{
		SrcStageMask: vk.PIPELINE_STAGE_2_COLOR_ATTACHMENT_OUTPUT_BIT,
		DstStageMask: vk.PIPELINE_STAGE_2_COLOR_ATTACHMENT_OUTPUT_BIT, DstAccessMask: vk.ACCESS_2_COLOR_ATTACHMENT_WRITE_BIT,
		OldLayout: vk.IMAGE_LAYOUT_UNDEFINED, NewLayout: vk.IMAGE_LAYOUT_COLOR_ATTACHMENT_OPTIMAL,
		SrcQueueFamilyIndex: math.MaxUint32, DstQueueFamilyIndex: math.MaxUint32,
		Image: image.image, SubresourceRange: subresources(vk.IMAGE_ASPECT_COLOR_BIT),
	}}})
	var color vk.ClearColorValue
	color.AsTypeFloat32(clear)
	var value vk.ClearValue
	value.AsColor(color)
	vk.CmdBeginRendering(cmd, &vk.RenderingInfo{
		RenderArea: vk.Rect2D{Extent: extent},
		LayerCount: 1,
		PColorAttachments: []vk.RenderingAttachmentInfo{{
			ImageView: image.view, ImageLayout: vk.IMAGE_LAYOUT_COLOR_ATTACHMENT_OPTIMAL,
			LoadOp: vk.ATTACHMENT_LOAD_OP_CLEAR, StoreOp: vk.ATTACHMENT_STORE_OP_STORE, ClearValue: value,
		}},
	})
}

func (image presentImage) end(cmd vk.CommandBuffer) {
	vk.CmdEndRendering(cmd)
	vk.CmdPipelineBarrier2(cmd, &vk.DependencyInfo{PImageMemoryBarriers: []vk.ImageMemoryBarrier2{{
		SrcStageMask: vk.PIPELINE_STAGE_2_COLOR_ATTACHMENT_OUTPUT_BIT, SrcAccessMask: vk.ACCESS_2_COLOR_ATTACHMENT_WRITE_BIT,
		OldLayout: vk.IMAGE_LAYOUT_COLOR_ATTACHMENT_OPTIMAL, NewLayout: vk.IMAGE_LAYOUT_PRESENT_SRC_KHR,
		SrcQueueFamilyIndex: math.MaxUint32, DstQueueFamilyIndex: math.MaxUint32,
		Image: image.image, SubresourceRange: subresources(vk.IMAGE_ASPECT_COLOR_BIT),
	}}})
}
