package scene

import (
	"testing"

	"github.com/Spelunkern/Shaiya-GX/internal/render"
)

// Medium and Low force one LOD on every static object at any distance;
// High keeps the sub-pixel selection (full mesh up close).
func TestDetailsForcesStaticLODAtAnyDistance(t *testing.T) {
	m := &Model{lodAvailable: [2]bool{true, true}, lodErrors: [2]float32{.05, .2}}
	e := fieldDrawEntry{object: &cellObject{scale: 1}, batch: &fieldModelBatch{model: m}}
	s := &render.Scene3D{StaticObjectLOD: true, View: render.Identity(), Proj: render.PerspectiveFovLH(.8, 1, .1, 500), ViewportW: 1280, ViewportH: 720}
	near := render.V3{0, 0, 3}
	if got := e.chooseLOD(s, near, 1); got != 0 {
		t.Fatalf("High used LOD %d up close", got)
	}
	for _, reduction := range []int{1, 2} {
		s.GeometryReduction = reduction
		for _, at := range []render.V3{near, {0, 0, 400}} {
			if got := e.chooseLOD(s, at, 1); got != reduction {
				t.Fatalf("Details reduction %d at %v chose LOD %d", reduction, at, got)
			}
		}
		s.Shadow = true
		if got := e.chooseLOD(s, near, 1); got != reduction {
			t.Fatalf("shadow pass at reduction %d chose LOD %d", reduction, got)
		}
		s.Shadow = false
	}
	m.lodAvailable[1] = false
	if got := e.chooseLOD(s, near, 1); got != 1 {
		t.Fatalf("missing LOD 2 did not fall back to LOD 1: %d", got)
	}
}
