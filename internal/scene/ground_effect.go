package scene

import "github.com/Spelunkern/Shaiya-GX/internal/render"

// Horizontal effect quads (aura rings) follow the ground under their wearer:
// they are clipped to the terrain's own triangles, so each piece lies on the
// surface below it instead of cutting into a slope or floating off it.
const (
	groundLift = .005 // above the terrain, against depth flicker
	groundNear = .3   // feet this close to the terrain attach fully
	groundFar  = .6   // and from here on (bridges, jumps) not at all
	groundFlat = .03  // deviation that still draws as the plain quad
	groundStep = .3   // reach above and below the feet for an asset floor
)

type groundVertex struct{ u, v, y float32 } // quad coordinates and terrain height

// groundWeight is how much a wearer's effect follows the terrain under it.
func (w *World) groundWeight(feet render.V3) float32 {
	if w == nil || w.side < 2 {
		return 0
	}
	ground := w.Height(feet[0], feet[2])
	// A wearer standing on a floor, bridge or step keeps the ring at its feet:
	// lowered to the terrain it would hide under that asset.
	if floor, ok := w.RayFloor(render.V3{feet[0], feet[1] + groundStep, feet[2]}, render.V3{0, -1, 0}, 2*groundStep); ok && floor[1] > ground+groundFlat {
		return 0
	}
	gap := abs32(feet[1] - ground)
	return min(1, max(0, (groundFar-gap)/(groundFar-groundNear)))
}

// groundMesh accumulates the clipped pieces of one particle for all wearers,
// in world space.
type groundMesh struct {
	vertices []render.Vertex
	indices  []uint32
}

func (g *groundMesh) reset() { g.vertices, g.indices = g.vertices[:0], g.indices[:0] }

// add projects the horizontal quad placed by m onto the terrain and reports
// false, adding nothing, when the plain quad already lies on it.
func (g *groundMesh) add(w *World, m render.M4, feetY, weight float32, mirror bool) bool {
	ax, az, bx, bz := m[0], m[2], m[4], m[6]
	det := ax*bz - az*bx
	if abs32(det) < 1e-6 || abs32(m[1])+abs32(m[5]) > 1e-3 {
		return false
	}
	cx, y, cz := m[12], m[13], m[14]
	rx, rz := (abs32(ax)+abs32(bx))/2, (abs32(az)+abs32(bz))/2
	cell := 1
	if w.terrainFan {
		cell = 4
	}
	last := (w.side-1)/cell - 1
	span := w.step * float32(cell)
	clampCell := func(v float32) int { return min(max(int(v/span), 0), last) * cell }
	lift := max(y-feetY, groundLift)
	start, startIndex, uneven := len(g.vertices), len(g.indices), false

	emit := func(p [3][2]int) {
		var poly, next [10]groundVertex
		for i, s := range p {
			dx, dz := float32(s[0])*w.step-cx, float32(s[1])*w.step-cz
			poly[i] = groundVertex{(dx*bz - dz*bx) / det, (dz*ax - dx*az) / det, w.heights[s[1]*w.side+s[0]]}
		}
		n := 3
		// A mirrored quad has its UV folded at the middle lines.
		pieces := 1
		if mirror {
			pieces = 4
		}
		whole := poly
		for piece := range pieces {
			lo, hi := [2]float32{-.5, -.5}, [2]float32{.5, .5}
			if mirror {
				lo = [2]float32{float32(piece&1)*.5 - .5, float32(piece>>1)*.5 - .5}
				hi = [2]float32{lo[0] + .5, lo[1] + .5}
			}
			poly, n = whole, 3
			for edge := 0; edge < 4 && n > 0; edge++ {
				axis, sign, limit := edge&1, float32(1), lo[edge&1]
				if edge >= 2 {
					sign, limit = -1, hi[axis]
				}
				inside := func(q groundVertex) float32 {
					if axis == 0 {
						return sign * (q.u - limit)
					}
					return sign * (q.v - limit)
				}
				k := 0
				for i := range n {
					a, b := poly[i], poly[(i+1)%n]
					da, db := inside(a), inside(b)
					if da >= 0 {
						next[k] = a
						k++
					}
					if (da >= 0) != (db >= 0) {
						t := da / (da - db)
						next[k] = groundVertex{a.u + (b.u-a.u)*t, a.v + (b.v-a.v)*t, a.y + (b.y-a.y)*t}
						k++
					}
				}
				poly, n = next, k
			}
			if n < 3 {
				continue
			}
			base := uint32(len(g.vertices))
			for _, q := range poly[:n] {
				height := y + weight*(q.y+lift-y)
				uneven = uneven || abs32(height-y) > groundFlat
				uv := [2]float32{q.u + .5, .5 - q.v}
				if mirror {
					uv = [2]float32{2 * abs32(q.u), 1 - 2*abs32(q.v)}
				}
				g.vertices = append(g.vertices, render.Vertex{Pos: render.V3{cx + q.u*ax + q.v*bx, height, cz + q.u*az + q.v*bz}, UV: uv})
			}
			for i := uint32(2); i < uint32(n); i++ {
				g.indices = append(g.indices, base, base+i-1, base+i)
			}
		}
	}

	z0, z1 := clampCell(cz-rz), clampCell(cz+rz)
	x0, x1 := clampCell(cx-rx), clampCell(cx+rx)
	if w.groundLevel(x0, z0, x1, z1, cell, y-lift, weight) {
		return false
	}
	for z := z0; z <= z1; z += cell {
		for x := x0; x <= x1; x += cell {
			a, b := [2]int{x, z}, [2]int{x + cell, z}
			c, d := [2]int{x, z + cell}, [2]int{x + cell, z + cell}
			if !w.terrainFan {
				emit([3][2]int{a, b, c})
				emit([3][2]int{b, d, c})
				continue
			}
			mid := [2]int{x + 2, z + 2}
			emit([3][2]int{a, b, mid})
			emit([3][2]int{b, d, mid})
			emit([3][2]int{d, c, mid})
			emit([3][2]int{c, a, mid})
		}
	}
	if !uneven {
		g.vertices, g.indices = g.vertices[:start], g.indices[:startIndex]
	}
	return uneven
}

// groundLevel reports that every terrain vertex of those cells is close enough
// to base for the plain quad, which skips the clipping on level ground.
func (w *World) groundLevel(x0, z0, x1, z1, cell int, base, weight float32) bool {
	// Fan cells have vertices at their corners and centres only.
	step := 1
	if w.terrainFan {
		step = cell / 2
	}
	for z := z0; z <= z1+cell; z += step {
		for x := x0; x <= x1+cell; x += step {
			if w.terrainFan && (x/step+z/step)%2 != 0 {
				continue
			}
			if weight*abs32(w.heights[z*w.side+x]-base) > groundFlat {
				return false
			}
		}
	}
	return true
}

func abs32(v float32) float32 { return max(v, -v) }
