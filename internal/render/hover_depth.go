package render

import ()

// NameHoverVisibleAt reads completed depth transfers without waiting on the GPU.
// Copy a small region so the next frame can test the exact pointer pixel even
// after a short move. Clicks use NameVisibleAt for the current frame's depth.
func (s *Sprites) NameHoverVisibleAt(x, y, width, height int, depth float32) bool {
	if s != nil && s.dx11Hover != nil {
		value, valid := s.dx11Hover(x, y, width, height)
		return s.depthValid && valid && value+.000001 >= depth
	}
	if s == nil {
		return false
	}
	s.vulkanHoverX, s.vulkanHoverY, s.vulkanHoverRequested = x, y, true
	if !s.depthValid {
		return false
	}
	if value, ok := s.vulkanFrame.HoverDepthAt(x, y, width, height); ok {
		s.vulkanHoverLast.remember(x, y, value, s.depthFrame)
		return value+.000001 >= depth
	}
	// The cursor is chosen right after the last present, while both
	// frames in flight are usually still on the GPU, so a non-blocking
	// read of the previous one failed almost every frame and the attack
	// and pickup cursors never stayed. With two frames in flight that
	// previous frame is the slot the next draw waits for first.
	if previous := s.vulkanHoverPrevious; previous != nil {
		if value, ok := previous.SettledHoverDepthAt(x, y, width, height); ok {
			s.vulkanHoverLast.remember(x, y, value, s.depthFrame)
			return value+.000001 >= depth
		}
	}
	// A pointer that moved past the sampled neighborhood has no sample
	// yet; the last nearby one keeps the cursor from blinking to the
	// arrow for a frame. Clicks still validate against exact depth.
	if value, ok := s.vulkanHoverLast.recall(x, y, s.depthFrame); ok {
		return value+.000001 >= depth
	}
	return false
}

// ResetHoverDepth drops samples across map changes, resizes and shutdown.
func (s *Sprites) ResetHoverDepth() {
	if s == nil {
		return
	}
	if s.dx11ResetHover != nil {
		s.dx11ResetHover()
	}
	s.vulkanHoverPrevious, s.vulkanHoverRequested = nil, false
	s.vulkanHoverLast = hoverMemory{}
}

// hoverMemory keeps the last hover depth sample for a few frames so a moving
// pointer keeps its hover result until the next sample arrives.
type hoverMemory struct {
	valid bool
	x, y  int
	value float32
	frame uint64
}

const (
	hoverMemoryPixels = 32 // framebuffer pixels the pointer may travel
	hoverMemoryFrames = 6  // depth captures a sample stays usable
)

func (m *hoverMemory) remember(x, y int, value float32, frame uint64) {
	*m = hoverMemory{valid: true, x: x, y: y, value: value, frame: frame}
}

func (m *hoverMemory) recall(x, y int, frame uint64) (float32, bool) {
	if !m.valid || frame < m.frame || frame-m.frame > hoverMemoryFrames {
		return 0, false
	}
	if dx, dy := x-m.x, y-m.y; dx*dx+dy*dy > hoverMemoryPixels*hoverMemoryPixels {
		return 0, false
	}
	return m.value, true
}
