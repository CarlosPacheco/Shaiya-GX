//go:build gx_bgfx && cgo && (windows || darwin || (linux && !x11 && !wayland))

package bgfxgpu

import "github.com/Spelunkern/Shaiya-GX/internal/render"

const (
	waterRefractionOffset = .7 * .07
	waterReflectionOffset = .95 * .128
)

// waterSurfaceRegion clips the plane before projection, then pads its bounds
// for the maximum normal-map displacement at the nearest visible point.
func waterSurfaceRegion(size float32, vp render.M4, maxOffset float32) (render.ScreenRegion, bool) {
	var a, b [10][4]float32
	for i, point := range [4][2]float32{{0, 0}, {size, 0}, {size, size}, {0, size}} {
		for j := range a[i] {
			a[i][j] = point[0]*vp[j] + point[1]*vp[8+j] + vp[12+j]
		}
	}
	planes := [6][4]float32{{1, 0, 0, 1}, {-1, 0, 0, 1}, {0, 1, 0, 1}, {0, -1, 0, 1}, {0, 0, 1, 0}, {0, 0, -1, 1}}
	input, output := &a, &b
	n := 4
	for _, plane := range planes {
		dist := func(p [4]float32) float32 {
			return p[0]*plane[0] + p[1]*plane[1] + p[2]*plane[2] + p[3]*plane[3]
		}
		count := 0
		prev := input[n-1]
		dPrev := dist(prev)
		for _, curr := range input[:n] {
			dCurr := dist(curr)
			if (dPrev < 0) != (dCurr < 0) {
				t := dPrev / (dPrev - dCurr)
				for axis := range output[count] {
					output[count][axis] = prev[axis] + (curr[axis]-prev[axis])*t
				}
				count++
			}
			if dCurr >= 0 {
				output[count] = curr
				count++
			}
			prev, dPrev = curr, dCurr
		}
		if count == 0 {
			return render.ScreenRegion{}, false
		}
		n, input, output = count, output, input
	}
	rect := render.ScreenRegion{X0: 1, Y0: 1}
	minDepth := input[0][3]
	for _, p := range input[:n] {
		if p[3] <= 0 {
			return render.FullScreenRegion, true
		}
		minDepth = min(minDepth, p[3])
		x, y := (p[0]/p[3]+1)*.5, (p[1]/p[3]+1)*.5
		rect.X0, rect.X1 = min(rect.X0, x), max(rect.X1, x)
		rect.Y0, rect.Y1 = min(rect.Y0, y), max(rect.Y1, y)
	}
	margin := maxOffset / max(minDepth, .1)
	return rect.Expand(margin, margin), true
}
