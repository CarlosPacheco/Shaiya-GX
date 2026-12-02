package render

// DrawCooldown follows the native 0x4a27d0 eight-triangle square sweep. The
// dark remaining sector unwinds clockwise from the top; no extra art is needed.
func (s *Sprites) DrawCooldown(t *Texture, x, y, size, remaining float32, rgba [4]float32) {
	if s.backend != nil {
		s.backend.DrawCooldown(t, x, y, size, remaining, rgba)
		return
	}
	CooldownTriangles(remaining, func(triangle [3][2]float32) {
		s.reserve(t, 3)
		for _, v := range triangle {
			s.verts = append(s.verts, spriteVertex{x + v[0]*size, y + v[1]*size, .5, .5, rgba, s.nameDepth, 0})
		}
	})
}

// CooldownTriangles emits the remaining sector of the native square sweep.
func CooldownTriangles(remaining float32, emit func([3][2]float32)) {
	remaining = min(1, max(0, remaining))
	if remaining == 0 {
		return
	}
	boundary := [9][2]float32{{.5, 0}, {1, 0}, {1, .5}, {1, 1}, {.5, 1}, {0, 1}, {0, .5}, {0, 0}, {.5, 0}}
	progress := (1 - remaining) * 8
	first := int(progress)
	for i := first; i < 8; i++ {
		a, b := boundary[i], boundary[i+1]
		if i == first {
			f := progress - float32(first)
			a[0] += (b[0] - a[0]) * f
			a[1] += (b[1] - a[1]) * f
		}
		emit([3][2]float32{{.5, .5}, a, b})
	}
}
