//go:build gx_bgfx && cgo && (windows || darwin || (linux && !x11 && !wayland))

package bgfxgpu

import (
	"math"
	"slices"
	"testing"

	"github.com/Spelunkern/Shaiya-GX/internal/render"
)

func TestPlacedVisibilityMatchesFlatScan(t *testing.T) {
	var placements []placedInstance
	for z := -32; z <= 64; z += 4 {
		for x := -32; x <= 32; x += 4 {
			lo := render.V3{float32(x), -2, float32(z)}
			hi := lo.Add(render.V3{2, float32(1 + (x/4)&3), 2})
			placements = append(placements, placedInstance{bounds: []placedBounds{{lo, hi}}})
		}
	}
	placements = append(placements, placedInstance{speed: 1})
	var index placedVisibility
	index.build(len(placements), func(i int) (placedBounds, bool) {
		if placements[i].speed != 0 {
			return placedBounds{}, false
		}
		return placements[i].bounds[0], true
	})
	frustum := render.ViewFrustum(render.Identity(), render.PerspectiveFovLH(math.Pi/4, 1, .1, 48))
	moved := render.ViewFrustum(render.LookAtLH(render.V3{10, 0, 0}, render.V3{10, 0, 1}, render.V3{0, 1, 0}), render.PerspectiveFovLH(math.Pi/4, 1, .1, 48))
	for _, camera := range []render.Frustum{frustum, frustum, moved, moved, frustum} {
		for _, clip := range []bool{false, true} {
			var want []int
			for i, inst := range placements {
				if inst.speed != 0 || inst.bounds[0].visible(camera, clip) {
					want = append(want, i)
				}
			}
			got := index.visible(camera, clip)
			if len(want) < 2 || !slices.Equal(got, want) {
				t.Fatalf("aboveWater=%t: got %d placements, want %d", clip, len(got), len(want))
			}
		}
	}
}

func TestPlacedDrawCacheKeepsPartOrderAndAnimatedEntries(t *testing.T) {
	visible := placedBounds{lo: render.V3{-1, 0, 4}, hi: render.V3{1, 1, 6}}
	submerged := placedBounds{lo: render.V3{-1, -1, 4}, hi: render.V3{1, -.5, 6}}
	offscreen := placedBounds{lo: render.V3{50, 0, 4}, hi: render.V3{51, 1, 6}}
	models := PlacedModels{instances: []placedInstance{
		{bounds: []placedBounds{visible, offscreen, submerged}},
		{speed: 1},
		{bounds: []placedBounds{visible}},
	}}
	models.visibility.build(len(models.instances), func(i int) (placedBounds, bool) {
		parts := models.instances[i].bounds
		if len(parts) == 0 {
			return placedBounds{}, false
		}
		bounds := parts[0]
		for _, part := range parts[1:] {
			bounds.include(part)
		}
		return bounds, true
	})
	camera := render.ViewFrustum(render.Identity(), render.PerspectiveFovLH(math.Pi/4, 1, .1, 48))
	away := render.ViewFrustum(render.LookAtLH(render.V3{0, 0, 0}, render.V3{0, 0, -1}, render.V3{0, 1, 0}), render.PerspectiveFovLH(math.Pi/4, 1, .1, 48))
	for _, tc := range []struct {
		frustum render.Frustum
		reflect bool
		want    []placedDraw
	}{
		{camera, false, []placedDraw{{0, 0}, {0, 2}, {1, -1}, {2, 0}}},
		{camera, true, []placedDraw{{0, 0}, {1, -1}, {2, 0}}},
		{camera, false, []placedDraw{{0, 0}, {0, 2}, {1, -1}, {2, 0}}},
		{away, false, []placedDraw{{1, -1}}},
		{camera, true, []placedDraw{{0, 0}, {1, -1}, {2, 0}}},
	} {
		if got := models.visibleParts(tc.frustum, tc.reflect); !slices.Equal(got, tc.want) {
			t.Fatalf("reflection=%v got %v, want %v", tc.reflect, got, tc.want)
		}
	}
}
