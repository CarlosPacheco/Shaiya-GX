package app

import (
	"fmt"
	"math"
	"path"
	"strings"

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

func layoutObjectOffset(index, count int, radius float64) (float32, float32) {
	angle := float64(index) * (math.Pi * (3 - math.Sqrt(5)))
	distance := radius * math.Sqrt((float64(index)+.5)/float64(count))
	s, c := math.Sincos(angle)
	return float32(c * distance), float32(s * distance)
}

// LayoutObjectPoints reprojects each offset onto the map surface. A group
// stays atomic when an offset would fall outside the field or over a void.
func (a *App) LayoutObjectPoints(points []render.V3, anchor render.V3, count int, radius float64, height float32) []render.V3 {
	w := a.wv.world
	points = points[:0]
	if count == 1 {
		return append(points, anchor.Add(render.V3{0, height, 0}))
	}
	for i := range count {
		dx, dz := layoutObjectOffset(i, count, radius)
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
		point[1] += height
		points = append(points, point)
	}
	return points
}

func (a *App) SetLayoutObjectPoints(points []render.V3) {
	a.editorObjectPoints = points
}

func (a *App) LoadLayoutObjectPreview(kind int, name string) error {
	a.editorObjectModel = nil
	if kind < 11 || kind > 14 || name == "" {
		return nil
	}
	if path.Base(name) != name || !strings.EqualFold(path.Ext(name), ".smod") {
		return fmt.Errorf("invalid model filename")
	}
	dir := [...]string{"Shape", "Building", "Tree", "Grass"}[kind-11]
	model, err := a.assets.SMOD("Entity/" + dir + "/" + name)
	if err == nil {
		a.editorObjectModel = model
	}
	return err
}

func (a *App) SetLayoutObjectTransforms(points []render.V3, forward, up render.V3, yaw float64, stagger bool) {
	a.editorObjectTransforms = a.editorObjectTransforms[:0]
	if a.editorObjectModel == nil {
		return
	}
	for i, p := range points {
		angle := LayoutPlacementYaw(i, yaw, stagger)
		a.editorObjectTransforms = append(a.editorObjectTransforms,
			render.Basis(p, RotateLayoutYaw(forward, angle), RotateLayoutYaw(up, angle)))
	}
}

func LayoutPlacementYaw(index int, yaw float64, stagger bool) float64 {
	if stagger {
		yaw += float64(index) * (180 * (3 - math.Sqrt(5)))
	}
	return math.Mod(yaw, 360)
}

func RotateLayoutYaw(vector render.V3, degrees float64) render.V3 {
	sin, cos := math.Sincos(degrees * math.Pi / 180)
	return render.V3{float32(cos)*vector[0] + float32(sin)*vector[2], vector[1],
		float32(cos)*vector[2] - float32(sin)*vector[0]}
}

func (a *App) drawLayoutObjectPreview() {
	if a.editorObjectModel == nil || a.scene3d.ClipPlane != [4]float32{} {
		return
	}
	for _, transform := range a.editorObjectTransforms {
		for _, part := range a.editorObjectModel.Parts {
			a.scene3d.DrawVisibleWorldModel(part.Mesh, part.Tex, transform, render.NativeWorldAlphaRef(part.Alpha))
		}
	}
}
