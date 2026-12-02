//go:build gx_bgfx && cgo && (windows || darwin || (linux && !x11 && !wayland))

package bgfxgpu

import (
	"math"
	"testing"

	"github.com/Spelunkern/Shaiya-GX/internal/render"
)

func TestWaterCopyRegionClipsAndPadsVisiblePlane(t *testing.T) {
	proj := render.PerspectiveFovLH(math.Pi/4, 4.0/3, .1, 400)
	eye := render.V3{600, 3, 620}
	up := render.V3{0, 1, 0}
	view := render.LookAtLH(eye, render.V3{600, 1, 635}, up)
	region, visible := waterSurfaceRegion(2048, view.Mul(proj), waterRefractionOffset)
	if !visible || region.X0 != 0 || region.X1 != 1 || region.Y0 != 0 || region.Y1 < .62 || region.Y1 > .78 {
		t.Fatalf("expected a cropped copy below the shoreline: %+v, visible=%t", region, visible)
	}
	reflection, visible := waterSurfaceRegion(2048, view.Mul(proj), waterReflectionOffset)
	if !visible || reflection.Y1 <= region.Y1 || reflection.Y1 >= 1 {
		t.Fatalf("reflected samples need a wider but still cropped region: %+v", reflection)
	}
	reflection = reflection.Expand(2.0/512, 2.0/384)
	_, _, width, height := reflection.Pixels(512, 384)
	t.Logf("half-resolution reflection covers %.1f%% of the target", float64(width*height)*100/(512*384))
	away := render.LookAtLH(eye, render.V3{600, 60, 635}, up)
	if region, visible := waterSurfaceRegion(2048, away.Mul(proj), waterRefractionOffset); visible {
		t.Fatalf("water behind the camera requires no copy: %+v", region)
	}
}
