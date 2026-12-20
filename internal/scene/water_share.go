package scene

import "github.com/Spelunkern/Shaiya-GX/internal/render"

// waterPatchSamples is the side, in terrain samples, of the pieces the water
// plane is tested in. A wet terrain cell holds up to sixteen of them.
const waterPatchSamples = 8

// waterArea is one wet terrain cell: the bounds of its water and its patches.
type waterArea struct {
	lo, hi  render.V3
	patches []waterBox
}

type waterBox struct{ lo, hi render.V3 }

// indexWaterAreas bounds the terrain quads that reach the water plane.
func indexWaterAreas(heights []float32, side int, step float32) []waterArea {
	var areas []waterArea
	for cz := 0; cz < side-1; cz += terrainCellSamples {
		for cx := 0; cx < side-1; cx += terrainCellSamples {
			var area waterArea
			for pz := cz; pz < min(cz+terrainCellSamples, side-1); pz += waterPatchSamples {
				for px := cx; px < min(cx+terrainCellSamples, side-1); px += waterPatchSamples {
					x0, z0, x1, z1 := side, side, -1, -1
					for z := pz; z < min(pz+waterPatchSamples, side-1); z++ {
						for x := px; x < min(px+waterPatchSamples, side-1); x++ {
							i := z*side + x
							if heights[i] <= waterSurfaceY || heights[i+1] <= waterSurfaceY ||
								heights[i+side] <= waterSurfaceY || heights[i+side+1] <= waterSurfaceY {
								x0, z0, x1, z1 = min(x0, x), min(z0, z), max(x1, x+1), max(z1, z+1)
							}
						}
					}
					if x1 < 0 {
						continue
					}
					box := waterBox{
						render.V3{float32(x0) * step, waterSurfaceY - .01, float32(z0) * step},
						render.V3{float32(x1) * step, waterSurfaceY + .01, float32(z1) * step},
					}
					if len(area.patches) == 0 {
						area.lo, area.hi = box.lo, box.hi
					}
					for a := range 3 {
						area.lo[a], area.hi[a] = min(area.lo[a], box.lo[a]), max(area.hi[a], box.hi[a])
					}
					area.patches = append(area.patches, box)
				}
			}
			if len(area.patches) != 0 {
				areas = append(areas, area)
			}
		}
	}
	return areas
}

// WaterShare estimates the fraction of the screen showing water that loaded
// terrain does not cover. It is 0 only when every water patch in view is
// certainly hidden, and 1 when nothing is known. It overestimates, and stops
// counting once it reaches limit.
func (w *World) WaterShare(s *render.Scene3D, limit float32) float32 {
	if w == nil || w.water == nil || len(w.water.areas) == 0 {
		return 1
	}
	return waterShare(w.water.areas, s.Occlusion, s.View, s.Proj, limit)
}

func waterShare(areas []waterArea, occlusion *render.TerrainOcclusion, view, projection render.M4, limit float32) float32 {
	frustum := render.ViewFrustum(view, projection)
	vp := view.Mul(projection)
	share := float32(0)
	for _, area := range areas {
		if !frustum.BoxVisible(area.lo, area.hi) || occlusion.BoxHidden(area.lo, area.hi) {
			continue
		}
		for _, p := range area.patches {
			if !frustum.BoxVisible(p.lo, p.hi) || occlusion.BoxHidden(p.lo, p.hi) {
				continue
			}
			x0, y0, x1, y1 := float32(1), float32(1), float32(-1), float32(-1)
			for i := range 4 {
				x, z := p.lo[0], p.lo[2]
				if i&1 != 0 {
					x = p.hi[0]
				}
				if i&2 != 0 {
					z = p.hi[2]
				}
				depth := x*vp[3] + z*vp[11] + vp[15]
				if depth <= .1 {
					return 1 // reaches behind the eye: no screen bound
				}
				u, v := (x*vp[0]+z*vp[8]+vp[12])/depth, (x*vp[1]+z*vp[9]+vp[13])/depth
				x0, y0, x1, y1 = min(x0, u), min(y0, v), max(x1, u), max(y1, v)
			}
			// Never 0 for a patch that was not proven hidden.
			share += max((min(x1, 1)-max(x0, -1))*(min(y1, 1)-max(y0, -1))/4, 1e-6)
			if share >= limit {
				return min(share, 1)
			}
		}
	}
	return share
}
