package render

import (
	"github.com/Spelunkern/Shaiya-GX/internal/render/gl"
)

func (s *Sprites) setCircleGL(x, y, radius float32) {
	if s.dx11Draw != nil || s.vulkanFrame != nil {
		s.vulkanOptions.Circle = [3]float32{x, y, radius}
		return
	}
	gl.Uniform3f(s.uCircle, x, y, radius)
}
