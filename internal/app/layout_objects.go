package app

import (
	"fmt"
	"math"

	"github.com/Spelunkern/Shaiya-GX/internal/data/world"
	"github.com/Spelunkern/Shaiya-GX/internal/render"
)

func (a *App) visitLayoutObjects(visit func(int, layoutRegion)) {
	w := a.wv.world.WLD
	group := [...]world.Group{w.Shapes, w.Buildings, w.Trees, w.Grass}[a.editorRegionKind-11]
	eye := a.wv.cameraEye
	for i, entry := range group.Instances {
		pos := render.V3(entry.Pos)
		delta := pos.Sub(eye)
		if i != a.editorRegionIndex && delta[0]*delta[0]+delta[2]*delta[2] > 120*120 {
			continue
		}
		var name string
		if i == a.editorRegionIndex {
			name = fmt.Sprintf("%d · %s", i, layoutFileName(group.Assets, entry.Asset))
		}
		visit(i, layoutRegion{center: pos.Add(render.V3{0, .65, 0}), radius: .9, sphere: true, label: name})
	}
	for _, point := range a.editorObjectPoints {
		visit(a.editorRegionIndex, layoutRegion{center: point.Add(render.V3{0, .45, 0}), radius: .55, sphere: true})
	}
	if a.editorPortalBox != nil {
		visit(a.editorRegionIndex, layoutRegion{box: *a.editorPortalBox, label: "Placement"})
	}
}

func layoutObjectOffset(index int, spacing float64) (float32, float32) {
	angle := float64(index) * (math.Pi * (3 - math.Sqrt(5)))
	distance := spacing * math.Sqrt(float64(index))
	s, c := math.Sincos(angle)
	return float32(c * distance), float32(s * distance)
}

// LayoutObjectPoints reprojects each offset onto the map surface. A group
// stays atomic when an offset would fall outside the field or over a void.
func (a *App) LayoutObjectPoints(points []render.V3, anchor render.V3, count int, spacing float64) []render.V3 {
	w := a.wv.world
	points = append(points[:0], anchor)
	for i := 1; i < count; i++ {
		dx, dz := layoutObjectOffset(i, spacing)
		point := anchor.Add(render.V3{dx, 0, dz})
		if w.WLD.Dungeon {
			hit, ok := w.RayFloor(point.Add(render.V3{0, 2, 0}), render.V3{0, -1, 0}, 10)
			if !ok {
				return points[:0]
			}
			point = hit
		} else {
			size := float32(w.WLD.MapSize)
			if point[0] < 0 || point[2] < 0 || point[0] > size || point[2] > size {
				return points[:0]
			}
			point[1] = w.Height(point[0], point[2])
		}
		points = append(points, point)
	}
	return points
}

func (a *App) SetLayoutObjectPoints(points []render.V3) {
	a.editorObjectPoints = points
}
