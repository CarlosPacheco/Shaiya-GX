package render

import "github.com/Spelunkern/Shaiya-GX/internal/render/gl"

// CaptureNameDepth copies the current frame's depth once before annotations,
// like Phoenix's classic overlay. No per-label CPU readback or raycasts.
func (s *Sprites) CaptureNameDepth(w, h int) {
	if gl.Active() {
		s.CaptureNameDepthGL(w, h)
		return
	}
	s.InvalidateNameDepth()
	if w <= 0 || h <= 0 {
		return
	}
	s.Flush()

	s.depthReversed, s.depthValid = s.vulkanFrame.RequestNameDepth(w, h)
	s.vulkanOptions.NameDepth, s.vulkanOptions.ReverseDepth = s.depthValid, s.depthReversed
	if s.depthValid {
		s.depthFrame++
		if s.vulkanHoverRequested {
			s.vulkanFrame.RequestHoverDepth(s.vulkanHoverX, s.vulkanHoverY)
		}
	}
	s.vulkanHoverRequested = false
}

// InvalidateNameDepth prevents clicks from using a previous frame when no
// depth copy was needed in the current one.
func (s *Sprites) InvalidateNameDepth() {
	if s != nil {
		s.depthValid, s.depthReadValid = false, false

	}
}

// NameDepth scopes depth-tested text; all ordinary HUD sprites stay in 2D.
func (s *Sprites) NameDepth(depth float32) {
	s.nameDepth = depth
}

// NameVisibleAt samples one pixel only on a click, using the same depth and
// tolerance as the label shader. It avoids allowing clicks through walls.
func (s *Sprites) NameVisibleAt(x, y, width, height int, depth float32) bool {
	if gl.Active() {
		return s.NameVisibleAtGL(x, y, width, height, depth)
	}
	if s == nil || !s.depthValid || x < 0 || y < 0 || x >= width || y >= height {
		return false
	}
	if !s.depthReadValid || s.depthReadX != x || s.depthReadY != y {
		value, valid := s.vulkanFrame.DepthAt(x, y, width, height)
		if !valid {
			return false
		}
		if s.depthReversed {
			value = 1 - value
		}
		s.depthReadValue, s.depthReadX, s.depthReadY, s.depthReadValid = value, x, y, true
	}
	return s.depthReadValue+.000001 >= depth
}
