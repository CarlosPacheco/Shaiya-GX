package app

import (
	"math"
	"testing"

	"github.com/Spelunkern/Shaiya-GX/internal/render"
)

func TestTransformWorldKeepsPositionScaleAndFacing(t *testing.T) {
	world := render.Basis(render.V3{3, 4, 5}, render.V3{1, 0, 1}, render.V3{0, 1, 0})
	for i := range 11 {
		world[i] *= 1.5
	}
	got := transformWorld(world, render.V3{world[8], 0, world[10]}.Norm())
	for i := range got {
		if math.Abs(float64(got[i]-world[i])) > 1e-5 {
			t.Fatalf("own facing changed the matrix: %v vs %v", got, world)
		}
	}
	back := transformWorld(world, render.V3{-1, 0, -1}.Norm())
	if back[12] != 3 || back[13] != 4 || back[14] != 5 || math.Abs(float64(render.V3{back[0], back[1], back[2]}.Len()-1.5)) > 1e-5 {
		t.Fatal("turning lost position or scale")
	}
	if back[8] >= 0 || back[10] >= 0 {
		t.Fatal("transformWorld did not use the requested third row")
	}
}

func TestTurnTowardTakesTheShortWay(t *testing.T) {
	// From almost +pi to almost -pi is a small step across the seam.
	got := turnToward(3.1, -3.1, .5)
	if math.Abs(math.Remainder(got-math.Pi, 2*math.Pi)) > .05 {
		t.Fatalf("turned the long way: %v", got)
	}
	if turnToward(0, 1, 2) != 1 {
		t.Fatal("rate above one overshot the target")
	}
}
