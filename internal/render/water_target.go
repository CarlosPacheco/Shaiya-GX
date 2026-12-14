package render

import "github.com/Spelunkern/Shaiya-GX/internal/render/vulkan"

// WaterTarget owns a reusable color/depth target for the reflected scene.
type WaterTarget struct {
	dx11Capture   func([4]float32, bool, func()) error
	dx11Close     func()
	dx11Ready     bool
	native        *vulkan.Frame
	spare, last   *vulkan.Frame
	nativeTexture *Texture
	width, height int32
}

func (s *Scene3D) NewWaterTarget(width, height int) (*WaterTarget, error) {

	if s.UsesDX11() {
		return s.dx11NewWater(width, height)
	}
	frame, err := s.vulkanFrame.Device().NewFrame(uint32(width), uint32(height), false)
	if err != nil {
		return nil, err
	}
	return &WaterTarget{native: frame, width: int32(width), height: int32(height)}, nil
}

// CaptureWaterTarget redirects the scene and skinning draws through the
// requested camera target while preserving the parent frame.
func (s *Scene3D) CaptureWaterTarget(target *WaterTarget, clear V3, region ScreenRegion, draw func()) {

	if target.dx11Capture != nil {
		err := target.dx11Capture([4]float32{clear[0], clear[1], clear[2], 1}, s.ReverseDepth && !s.Shadow, draw)
		target.dx11Ready = err == nil && s.dx11Error == nil
		if err != nil {
			s.dx11Error = err
		}
		return
	}
	current := s.vulkanFrame
	frame := target.native
	if s.vulkanSlot != 0 {
		if target.spare == nil {
			var err error
			target.spare, err = current.Device().NewFrame(uint32(target.width), uint32(target.height), false)
			if err != nil {
				current.RecordError(err)
				return
			}
		}
		frame = target.spare
	}
	s.vulkanFrame = frame
	defer func() { s.vulkanFrame = current }()
	frame.Reset()
	frame.SetSunShadow(current.SunShadow())
	if s.ReverseDepth && !s.Shadow {
		frame.SetDepthClear(0)
	}
	if region != FullScreenRegion {
		x, y, w, h := region.Pixels(target.width, target.height)
		frame.SetSceneScissor(x, y, w, h)
	}
	draw()
	image, err := current.QueueTexture(frame, [4]float32{clear[0], clear[1], clear[2], 1})
	if err != nil {
		current.RecordError(err)
		return
	}
	target.last = frame
	if target.nativeTexture == nil || target.nativeTexture.vulkan != image {
		target.nativeTexture = &Texture{W: int(target.width), H: int(target.height), vulkan: image}
	}
}

// Ready reports whether a native parent has submitted the last capture.
func (t *WaterTarget) Ready() bool {

	if t.dx11Capture != nil {
		return t.dx11Ready
	}
	return t.native == nil || (t.last != nil && t.last.TextureReady())
}

func (t *WaterTarget) Delete() {
	if t == nil {
		return
	}
	if t.dx11Close != nil {
		t.dx11Close()
		*t = WaterTarget{}
		return
	}
	if t.native != nil {
		t.native.Close()
		if t.spare != nil {
			t.spare.Close()
		}
	}
	*t = WaterTarget{}
}
