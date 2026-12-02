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

func (s *SpriteDepth) NameVisibleAt(x, y, w, h int, depth float32) bool {
	if !s.valid || s.picker == nil || w <= 0 || h <= 0 || x < 0 || y < 0 || x >= w || y >= h {
		return false
	}
	// Queue target pixels using the viewport that reported the pointer.
	// CaptureNameDepth may use a different viewport (physical framebuffer).
	tw, th := s.target.Size()
	tx, ty := x*tw/w, y*th/h
	s.x, s.y, s.queued = tx, ty, true
	if region, ok := s.picker.Poll(); ok && int32(region.Frame-s.start) >= 0 {
		s.sample, s.sampled = region, true
	}
	if !s.sampled || s.sample.Width != tw || s.sample.Height != th || s.picker.device.frame-s.sample.Frame > 3 {
		return false
	}
	value, ok := s.sample.Depth(tx, ty)
	return ok && value+.000001 >= depth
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
