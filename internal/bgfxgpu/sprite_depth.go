//go:build gx_bgfx && cgo && (windows || darwin || (linux && !x11 && !wayland))

package bgfxgpu

import "github.com/Spelunkern/Shaiya-GX/internal/render"

// SpriteDepth supplies the canonical overlays with the rendered scene depth.
type SpriteDepth struct {
	ui                     *UI
	picker                 *DepthPicker
	target                 *RenderTarget
	sample                 DepthRegion
	valid, sampled, queued bool
	start                  uint32
	x, y                   int
}

var _ render.SpriteDepth = (*SpriteDepth)(nil)

func NewSpriteDepth(ui *UI, picker *DepthPicker) *SpriteDepth {
	return &SpriteDepth{ui: ui, picker: picker}
}

func (s *SpriteDepth) SetWorldTarget(t *RenderTarget) {
	if t != s.target {
		s.target = t
		s.ResetHoverDepth()
	}
}

func (s *SpriteDepth) CaptureNameDepth(w, h int) {
	tw, th := s.target.Size()
	s.valid = tw > 0 && th > 0 && w > 0 && h > 0
	if !s.valid || s.picker == nil {
		return
	}
	s.pollSample()
	if s.queued {
		_, err := s.picker.Request(s.target, s.x, s.y)
		if err != nil {
			s.ui.err = err
		}
	}
}

func (s *SpriteDepth) InvalidateNameDepth() {
	s.valid = false
	s.ui.SetNameDepth(nil, -1)
}

func (s *SpriteDepth) NameDepth(depth float32) {
	if s.valid {
		s.ui.SetNameDepth(s.target, depth)
	}
}

// QueuePointer primes the asynchronous readback before the first pick test.
// Pointer and viewport may be expressed in either physical or UI units.
func (s *SpriteDepth) QueuePointer(x, y, w, h int) {
	tw, th := s.target.Size()
	s.queued = s.picker != nil && tw > 0 && th > 0 && w > 0 && h > 0 && x >= 0 && y >= 0 && x < w && y < h
	if s.queued {
		s.x, s.y = x*tw/w, y*th/h
	}
}

func (s *SpriteDepth) NameVisibleAt(x, y, w, h int, depth float32) bool {
	if !s.valid {
		return false
	}
	s.QueuePointer(x, y, w, h)
	if !s.queued {
		return false
	}
	tw, th := s.target.Size()
	s.pollSample()
	if !s.sampled || s.sample.Width != tw || s.sample.Height != th || s.picker.device.frame-s.sample.Frame > 3 {
		return false
	}
	value, ok := s.sample.Depth(s.x, s.y)
	return ok && value+.000001 >= depth
}

func (s *SpriteDepth) pollSample() {
	if region, ok := s.picker.Poll(); ok && int32(region.Frame-s.start) >= 0 {
		s.sample, s.sampled = region, true
	}
}

func (s *SpriteDepth) NameHoverVisibleAt(x, y, w, h int, depth float32) bool {
	return s.NameVisibleAt(x, y, w, h, depth)
}

func (s *SpriteDepth) NameAttackHoverVisibleAt(x, y, w, h int, depth float32) bool {
	return s.NameVisibleAt(x, y, w, h, depth)
}

func (s *SpriteDepth) ResetHoverDepth() {
	s.sampled, s.queued = false, false
	if s.picker != nil {
		s.start = s.picker.device.frame
	}
	s.InvalidateNameDepth()
}
