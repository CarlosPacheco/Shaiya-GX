package render

import "github.com/Spelunkern/Shaiya-GX/internal/render/gl"

import ()

// CaptureTexture renders a snapshot with its own depth buffer, following
// Phoenix PlayerFrameHud.
func (s *Scene3D) CaptureTexture(w, h int, draw func()) (*Texture, error) {
	if gl.Active() {
		return CaptureTexture(w, h, draw)
	}
	frame, err := s.vulkanFrame.Device().NewPortraitFrame(uint32(w), uint32(h))
	if err != nil {
		return nil, err
	}
	defer frame.Close()
	parent := s.vulkanFrame
	s.vulkanFrame = frame
	defer func() { s.vulkanFrame = parent }()
	draw()
	if _, err = frame.RenderTexture([4]float32{0, 0, 0, 1}); err != nil {
		return nil, err
	}
	return &Texture{W: w, H: h, vulkan: frame.DetachTexture()}, nil
}
