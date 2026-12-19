package scene

import "github.com/Spelunkern/Shaiya-GX/internal/render"

// Horizontal effect quads (aura rings, skill circles) follow the ground under them:
// they are clipped to the terrain's own triangles, so each piece lies on the
// surface below it instead of cutting into a slope or floating off it.
const (
	groundLift = .005 // above the terrain, against depth flicker
	groundNear = .3   // feet this close to the terrain attach fully
	groundFar  = .6   // and from here on (bridges, jumps) not at all
	groundFlat = .03  // deviation that still draws as the plain quad
	groundStep = .3   // reach above and below a quad for an asset floor
	groundSpan = 24   // wider quads stay plain: too many cells to clip
)

type groundVertex struct{ u, v, y float32 } // quad coordinates and terrain height

// effectGround is the world whose ground flat effect quads follow. The world
// view sets it for its frame; other scenes draw their effects as authored.
var effectGround *World

// SetEffectGround chooses that world; nil leaves effects flat. Only effects
// marked Grounded use it.
func SetEffectGround(w *World) { effectGround = w }

// groundWeight is how much a quad centred there follows the terrain under it.
func (w *World) groundWeight(at render.V3) float32 {
	if w == nil || w.side < 2 {
		return 0
	}
	gap := abs32(at[1] - w.Height(at[0], at[2]))
	return min(1, max(0, (groundFar-gap)/(groundFar-groundNear)))
}

// onAsset reports a floor, bridge or step there, above the terrain: lowered to
// the terrain, a quad would hide under it.
func (w *World) onAsset(at render.V3) bool {
	floor, ok := w.RayFloor(render.V3{at[0], at[1] + groundStep, at[2]}, render.V3{0, -1, 0}, 2*groundStep)
	return ok && floor[1] > w.Height(at[0], at[2])+groundFlat
}

// ownGround is the ground of a marked effect, nil for every other one.
func (x *Effect) ownGround() *World {
	if x.Grounded {
		return effectGround
	}
	return nil
}

// layOnGround takes the flat quads over uneven ground out of the prepared
// batches, as clipped meshes: one per color, shared by all its quads.
func (x *Effect) layOnGround(w *World) {
	x.groundPieces = x.groundPieces[:0]
	if w == nil || w.side < 2 {
		return
	}
	for i := range x.draws {
		d := &x.draws[i]
		if !d.flat {
			continue
		}
		d.ground0 = len(x.groundPieces)
		kept := d.start
		for k := d.start; k < d.end; k++ {
			m, color := x.batchWorld[k], x.batchColor[k]
			center := render.V3{m[12], m[13], m[14]}
			if weight := w.groundWeight(center); weight > 0 {
				piece := x.groundPiece(d.ground0, color)
				height := w.Height(center[0], center[2])
				if piece.add(w, m, height, weight, d.clamp) {
					continue
				}
				if len(piece.indices) == 0 {
					x.groundPieces = x.groundPieces[:len(x.groundPieces)-1]
				}
			}
			x.batchWorld[kept], x.batchColor[kept] = m, color
			kept++
		}
		d.end, d.ground1 = kept, len(x.groundPieces)
	}
}

type groundPiece struct {
	groundMesh
	color [4]float32
}

// groundPiece is the mesh of that color among those from first on, or a new one.
func (x *Effect) groundPiece(first int, color [4]float32) *groundPiece {
	for i := first; i < len(x.groundPieces); i++ {
		if x.groundPieces[i].color == color {
			return &x.groundPieces[i]
		}
	}
	if len(x.groundPieces) == cap(x.groundPieces) {
		x.groundPieces = append(x.groundPieces, groundPiece{})
	} else {
		x.groundPieces = x.groundPieces[:len(x.groundPieces)+1]
	}
	piece := &x.groundPieces[len(x.groundPieces)-1]
	piece.reset()
	piece.color = color
	return piece
}

// groundMesh accumulates the clipped pieces of one particle for all wearers,
// in world space.
type groundMesh struct {
	vertices []render.Vertex
	indices  []uint32
}

func (g *groundMesh) reset() { g.vertices, g.indices = g.vertices[:0], g.indices[:0] }

// add projects the horizontal quad placed by m onto the terrain and reports
// false, adding nothing, when the plain quad already lies on it or on an asset.
// height is that of the terrain under its centre.
func (g *groundMesh) add(w *World, m render.M4, height, weight float32, mirror bool) bool {
	ax, az, bx, bz := m[0], m[2], m[4], m[6]
	det := ax*bz - az*bx
	if abs32(det) < 1e-6 || abs32(m[1])+abs32(m[5]) > 1e-3 {
		return false
	}
	cx, y, cz := m[12], m[13], m[14]
	rx, rz := (abs32(ax)+abs32(bx))/2, (abs32(az)+abs32(bz))/2
	if max(rx, rz) > groundSpan/2 {
		return false
	}
	cell := 1
	if w.terrainFan {
		cell = 4
	}
	last := (w.side-1)/cell - 1
	span := w.step * float32(cell)
	clampCell := func(v float32) int { return min(max(int(v/span), 0), last) * cell }
	lift := max(y-height, groundLift)
	start, startIndex, uneven := len(g.vertices), len(g.indices), false

	emit := func(p [3][2]int) {
		var whole [3]groundVertex
		for i, s := range p {
			dx, dz := float32(s[0])*w.step-cx, float32(s[1])*w.step-cz
			whole[i] = groundVertex{(dx*bz - dz*bx) / det, (dz*ax - dx*az) / det, w.heights[s[1]*w.side+s[0]]}
		}
		// Bounds in quad coordinates: most triangles miss a piece entirely,
		// and most edges cut none of the ones that do not.
		low := [2]float32{min(whole[0].u, whole[1].u, whole[2].u), min(whole[0].v, whole[1].v, whole[2].v)}
		high := [2]float32{max(whole[0].u, whole[1].u, whole[2].u), max(whole[0].v, whole[1].v, whole[2].v)}
		// A mirrored quad has its UV folded at the middle lines.
		pieces := 1
		if mirror {
			pieces = 4
		}
		for piece := range pieces {
			lo, hi := [2]float32{-.5, -.5}, [2]float32{.5, .5}
			if mirror {
				lo = [2]float32{float32(piece&1)*.5 - .5, float32(piece>>1)*.5 - .5}
				hi = [2]float32{lo[0] + .5, lo[1] + .5}
			}
			if low[0] >= hi[0] || high[0] <= lo[0] || low[1] >= hi[1] || high[1] <= lo[1] {
				continue
			}
			var buffers [2][10]groundVertex
			poly, next := &buffers[0], &buffers[1]
			copy(poly[:], whole[:])
			n := 3
			for edge := 0; edge < 4 && n > 0; edge++ {
				axis := edge & 1
				sign, limit := float32(1), lo[axis]
				if edge >= 2 {
					sign, limit = -1, hi[axis]
					if high[axis] <= limit {
						continue
					}
				} else if low[axis] >= limit {
					continue
				}
				k := 0
				previous := poly[n-1]
				pd := sign * (previous.u - limit)
				if axis == 1 {
					pd = sign * (previous.v - limit)
				}
				for i := range n {
					b := poly[i]
					d := sign * (b.u - limit)
					if axis == 1 {
						d = sign * (b.v - limit)
					}
					if (pd >= 0) != (d >= 0) {
						t := pd / (pd - d)
						next[k] = groundVertex{previous.u + (b.u-previous.u)*t, previous.v + (b.v-previous.v)*t, previous.y + (b.y-previous.y)*t}
						k++
					}
					if d >= 0 {
						next[k] = b
						k++
					}
					previous, pd = b, d
				}
				poly, next, n = next, poly, k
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
	if w.groundLevel(x0, z0, x1, z1, cell, y-lift, weight) || w.onAsset(render.V3{cx, y, cz}) {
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
