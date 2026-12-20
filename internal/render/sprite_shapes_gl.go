package render

import (
	"github.com/Spelunkern/Shaiya-GX/internal/render/gl"
)

func (s *Sprites) setCircleGL(x, y, radius float32) {

	gl.Uniform3f(s.uCircle, x, y, radius)
}
