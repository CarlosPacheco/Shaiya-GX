package scene

import (
	"slices"

	"github.com/Spelunkern/Shaiya-GX/internal/render"
)

type cloakFace struct {
	points [3]render.V3
	lo, hi render.V3
}

func cloakFaceFor(a, b, c render.V3) cloakFace {
	face := cloakFace{points: [3]render.V3{a, b, c}}
	for axis := range 3 {
		face.lo[axis] = min(a[axis], b[axis], c[axis])
		face.hi[axis] = max(a[axis], b[axis], c[axis])
	}
	return face
}

func cloakSurfaceIntersects(a, b cloakFace) bool {
	for axis := range 3 {
		if a.lo[axis] > b.hi[axis] || b.lo[axis] > a.hi[axis] {
			return false
		}
	}
	return cloakSegmentsHit(a.points, b.points) || cloakSegmentsHit(b.points, a.points)
}

func cloakSegmentsHit(edges, tri [3]render.V3) bool {
	e1, e2 := tri[1].Sub(tri[0]), tri[2].Sub(tri[0])
	for i, at := range edges {
		if cloakSegmentHits(at, edges[(i+1)%3], tri[0], e1, e2) {
			return true
		}
	}
	return false
}

func cloakSegmentHits(at, end, origin, e1, e2 render.V3) bool {
	ray := end.Sub(at)
	cross := ray.Cross(e2)
	det := e1.Dot(cross)
	if det > -1e-8 && det < 1e-8 {
		return false
	}
	delta := at.Sub(origin)
	u := delta.Dot(cross) / det
	if u <= .0001 || u >= .9999 {
		return false
	}
	cross = delta.Cross(e1)
	v := ray.Dot(cross) / det
	if v <= .0001 || u+v >= .9999 {
		return false
	}
	t := e2.Dot(cross) / det
	return t > .0001 && t < .9999
}

// The posed body mesh complements the coarser bone spheres. Only intersecting
// cloth triangles request an offset from the authored exterior surface.
type cloakSurface struct {
	faces            [][3]int
	body             []cloakSurfaceFace
	shifts, vertices []render.V3
}

type cloakSurfaceFace struct {
	cloakFace
	normal render.V3
}

func (q *cloakSurface) poseBody(s *cloakProjection) {
	s.actor.preparePose()
	q.body = q.body[:0]
	for _, part := range s.actor.parts {
		if !part.cloakCollider {
			continue
		}
		q.vertices = skinCloakCollider(q.vertices, part, s.world)
		for i := 0; i < len(part.clothIndices); i += 3 {
			a, b, c := part.clothIndices[i], part.clothIndices[i+1], part.clothIndices[i+2]
			original := part.vertices[b].Pos.Sub(part.vertices[a].Pos).Cross(part.vertices[c].Pos.Sub(part.vertices[a].Pos))
			authored := part.vertices[a].Normal.Add(part.vertices[b].Normal).Add(part.vertices[c].Normal)
			x, y, z := q.vertices[a], q.vertices[b], q.vertices[c]
			normal := y.Sub(x).Cross(z.Sub(x)).Norm()
			if original.Dot(authored) < 0 {
				normal = normal.Scale(-1)
			}
			q.body = append(q.body, cloakSurfaceFace{cloakFaceFor(x, y, z), normal})
		}
	}
}

func skinCloakCollider(vertices []render.V3, part *skinPart, world render.M4) []render.V3 {
	vertices = slices.Grow(vertices[:0], len(part.vertices))[:len(part.vertices)]
	matrix := func(bone float32) render.M4 {
		if i := int(bone); i >= 0 && i < len(part.pose) {
			return part.pose[i]
		}
		return render.Identity()
	}
	for i, v := range part.vertices {
		a := transformPoint(v.Pos, matrix(v.Bone0))
		b := transformPoint(v.Pos, matrix(v.Bone1))
		vertices[i] = transformPoint(a.Scale(v.Weight).Add(b.Scale(1-v.Weight)), world)
	}
	return vertices
}

func (q *cloakSurface) collide(p *clothPhysics, s *cloakProjection) {
	q.poseBody(s)
	const clearance = float32(.003)
	const passes = 6
	for pass := range passes {
		clear(q.shifts)
		hit := false
		for _, tri := range q.faces {
			face := cloakFaceFor(s.displayed[tri[0]], s.displayed[tri[1]], s.displayed[tri[2]])
			for _, wall := range q.body {
				if !cloakSurfaceIntersects(face, wall.cloakFace) {
					continue
				}
				for _, i := range tri {
					if p.pins[i] {
						continue
					}
					gap := s.displayed[i].Sub(wall.points[0]).Dot(wall.normal)
					move := min(.030, clearance-gap)
					if move <= 0 || move*move <= q.shifts[i].Dot(q.shifts[i]) {
						continue
					}
					q.shifts[i] = wall.normal.Scale(move)
					hit = true
				}
			}
		}
		if !hit {
			return
		}
		for i, d := range q.shifts {
			s.displayed[i] = s.displayed[i].Add(d)
		}
		if pass+1 < passes {
			s.constrain(s.displayed)
		}
	}
}
