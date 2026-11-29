package app

import (
	"log"
	"math"

	"github.com/Spelunkern/Shaiya-GX/internal/data/world"
	"github.com/Spelunkern/Shaiya-GX/internal/render"
)

type layoutRegion struct {
	box    world.Box
	center render.V3
	radius float32
	sphere bool
}

func (a *App) visitLayoutRegions(visit func(int, layoutRegion)) {
	w := a.wv.world.WLD
	switch a.editorRegionKind {
	case 1:
		for i, sound := range w.Sounds {
			visit(i, layoutRegion{center: render.V3(sound.Center), radius: sound.Radius, sphere: true})
		}
	case 2:
		for i, music := range w.MusicZones {
			visit(i, layoutRegion{box: music.Box})
		}
	case 3:
		for i, sound := range w.SoundZones {
			visit(i, layoutRegion{box: sound.Box})
		}
	case 4:
		for i, label := range w.NamedAreas {
			visit(i, layoutRegion{box: label.Box})
		}
	}
}

func (r layoutRegion) bounds() (lo, hi render.V3) {
	for axis := range 3 {
		lo[axis], hi[axis] = min(r.box.Min[axis], r.box.Max[axis]), max(r.box.Min[axis], r.box.Max[axis])
	}
	return
}

func (a *App) drawLayoutRegions() {
	if a.editorRegionKind == 0 {
		return
	}
	if a.collisionLines == nil {
		var err error
		a.collisionLines, err = render.NewDebugLines()
		if err != nil {
			log.Printf("layout region overlay: %v", err)
			a.editorRegionKind = 0
			return
		}
	}
	vertices := a.collisionVertices[:0]
	a.visitLayoutRegions(func(i int, region layoutRegion) {
		color := [4]float32{.25, .8, 1, .68}
		if i == a.editorRegionIndex {
			color = [4]float32{1, .68, .12, 1}
		}
		line := func(a, b render.V3) {
			vertices = append(vertices, render.DebugLineVertex{Position: a, Color: color}, render.DebugLineVertex{Position: b, Color: color})
		}
		if region.sphere {
			if region.radius <= 0 {
				return
			}
			for axis := range 3 {
				point := func(i int) render.V3 {
					angle := float64(i) * math.Pi / 16
					p := region.center
					p[(axis+1)%3] += region.radius * float32(math.Cos(angle))
					p[(axis+2)%3] += region.radius * float32(math.Sin(angle))
					return p
				}
				for i := range 32 {
					line(point(i), point(i+1))
				}
			}
			return
		}
		lo, hi := region.bounds()
		for corner := range 8 {
			for axis := range 3 {
				if corner&(1<<axis) != 0 {
					continue
				}
				start := lo
				for i := range 3 {
					if corner&(1<<i) != 0 {
						start[i] = hi[i]
					}
				}
				end := start
				end[axis] = hi[axis]
				line(start, end)
			}
		}
	})
	a.collisionVertices = vertices
	a.collisionLines.Draw(a.scene3d, vertices)
}

func (a *App) PickWorldLayoutRegion(eye, direction render.V3, nx, ny float64, w, h int) (int, bool) {
	if a.editorRegionKind == 0 {
		return -1, false
	}
	ray := layoutRay(direction, nx, ny, w, h)
	selected, best := -1, float32(2000)
	a.visitLayoutRegions(func(i int, region layoutRegion) {
		distance, hit := region.pick(eye, ray)
		if hit && distance < best {
			selected, best = i, distance
		}
	})
	return selected, true
}

func (r layoutRegion) pick(eye, ray render.V3) (float32, bool) {
	if r.sphere {
		p := eye.Sub(r.center)
		b := p.Dot(ray)
		d := b*b - p.Dot(p) + r.radius*r.radius
		if d < 0 || r.radius <= 0 {
			return 0, false
		}
		root := float32(math.Sqrt(float64(d)))
		distance := -b - root
		if distance < 0 {
			distance = -b + root
		}
		return distance, distance >= 0
	}
	lo, hi := r.bounds()
	distance, hit := rayBox(eye, ray, lo, hi)
	if !hit || distance != 0 {
		return distance, hit
	}
	// A volume containing the camera competes by its exit face, so it
	// cannot eclipse every smaller region in front of the user.
	distance = float32(math.MaxFloat32)
	for axis := range 3 {
		dir := ray[axis]
		if dir > 0 {
			distance = min(distance, (hi[axis]-eye[axis])/dir)
		} else if dir < 0 {
			distance = min(distance, (lo[axis]-eye[axis])/dir)
		}
	}
	return distance, true
}
