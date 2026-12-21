package render

func (s *Sprites) vulkanNameVisibleAt(x, y, width, height int, depth float32) bool {
	if !s.depthValid || x < 0 || y < 0 || x >= width || y >= height {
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
