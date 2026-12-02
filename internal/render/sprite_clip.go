package render

// ClipRect clips queued axis-aligned quads in CPU space, including glyph UVs.
// It adds no draw calls or GL state changes. Restore before drawing other UI.
func (s *Sprites) ClipRect(x, y, w, h float32) func() {
	if s.backend != nil {
		return s.backend.ClipRect(x, y, w, h)
	}
	return s.clip.Push(x, y, w, h)
}

// QuadClip clips geometry and interpolates texture coordinates before batching.
type QuadClip struct {
	rect    [4]float32
	enabled bool
}

func (c *QuadClip) Reset() { c.enabled = false }

func (c *QuadClip) Push(x, y, w, h float32) func() {
	previous := *c
	rect := [4]float32{x, y, x + w, y + h}
	if c.enabled {
		r := c.rect
		rect = [4]float32{max(rect[0], r[0]), max(rect[1], r[1]), min(rect[2], r[2]), min(rect[3], r[3])}
	}
	c.rect, c.enabled = rect, true
	return func() { *c = previous }
}

func (c *QuadClip) Apply(x, y, w, h, u0, v0, u1, v1 float32) (float32, float32, float32, float32, float32, float32, float32, float32, bool) {
	if !c.enabled {
		return x, y, w, h, u0, v0, u1, v1, true
	}
	left, top := max(x, c.rect[0]), max(y, c.rect[1])
	right, bottom := min(x+w, c.rect[2]), min(y+h, c.rect[3])
	if right <= left || bottom <= top {
		return 0, 0, 0, 0, 0, 0, 0, 0, false
	}
	du, dv := u1-u0, v1-v0
	return left, top, right - left, bottom - top,
		u0 + du*(left-x)/w, v0 + dv*(top-y)/h, u0 + du*(right-x)/w, v0 + dv*(bottom-y)/h, true
}
