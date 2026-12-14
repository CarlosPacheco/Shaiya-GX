package render

var uiPixelScale = 1.0

// SetUIScale tells InViewport how many framebuffer pixels one UI unit is.
func SetUIScale(k float64) { uiPixelScale = k }

// ClearBackground replaces only the colour buffer; world depth and later UI
// passes keep their state.
func (s *Scene3D) ClearBackground(color V3) {
	if s.UsesDX11() {
		if s.dx11Error == nil {
			s.dx11Error = s.dx11Clear([4]float32{color[0], color[1], color[2], 1})
		}
		return
	}
	s.vulkanFrame.SetBackground([4]float32{color[0], color[1], color[2], 1})
}

// InViewport draws a 3D UI region without clearing its background or changing
// the enclosing viewport/scissor. Coordinates are framebuffer pixels from top left.
//
// When the UI is drawn in a virtual window (SetUIScale < 1), x, y, w, h and
// screenHeight are virtual units and are converted to framebuffer pixels.
func (s *Scene3D) InViewport(x, y, w, h, screenHeight int, draw func()) {
	if s.UsesDX11() {
		if s.dx11Error != nil || w <= 0 || h <= 0 {
			return
		}
		x, y, w, h = topLeftViewportRect(x, y, w, h)
		if err := s.dx11Viewport(x, y, w, h, draw); err != nil {
			s.dx11Error = err
		}
		return
	}
	x, y, w, h = viewportRect(x, y, w, h, screenHeight)
	s.vulkanFrame.InViewport(x, y, w, h, draw)
}

func viewportRect(x, y, w, h, screenHeight int) (int, int, int, int) {
	if k := uiPixelScale; k != 1 {
		x0, y0 := int(float64(x)*k+.5), int(float64(y)*k+.5)
		x1, y1 := int(float64(x+w)*k+.5), int(float64(y+h)*k+.5)
		x, y, w, h, screenHeight = x0, y0, max(1, x1-x0), max(1, y1-y0), int(float64(screenHeight)*k+.5)
	}
	return x, screenHeight - y - h, w, h
}

// topLeftViewportRect scales a UI rectangle to physical pixels for Direct3D 11.
func topLeftViewportRect(x, y, w, h int) (int, int, int, int) {
	k := uiPixelScale
	x0, y0 := int(float64(x)*k+.5), int(float64(y)*k+.5)
	x1, y1 := int(float64(x+w)*k+.5), int(float64(y+h)*k+.5)
	return x0, y0, max(1, x1-x0), max(1, y1-y0)
}
