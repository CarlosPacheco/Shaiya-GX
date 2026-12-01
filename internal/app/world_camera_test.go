package app

import (
	"math"
	"testing"

	"github.com/Spelunkern/Shaiya-GX/internal/render"
)

func TestVerticalOrbitRecoversInsteadOfLocking(t *testing.T) {
	a := inputApp()
	v := a.wv
	v.facing = render.V3{0, 0, 1}
	v.eye = v.target().Add(render.V3{0, 6, 0}) // straight above
	v.rotateEye(0, .1)
	off := v.eye.Sub(v.target())
	if off[0]*off[0]+off[2]*off[2] < .01 || math.IsNaN(float64(off[1])) {
		t.Fatalf("orbit stayed vertical: %v", off)
	}
}
