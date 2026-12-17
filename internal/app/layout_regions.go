package app

import (
	"fmt"
	"log"
	"math"
	"path"
	"sort"
	"strings"

	"github.com/Spelunkern/Shaiya-GX/internal/data/world"
	"github.com/Spelunkern/Shaiya-GX/internal/render"
)

type layoutRegion struct {
	box    world.Box
	center render.V3
	radius float32
	yaw    float32
	sphere bool
	label  string
}

func (a *App) visitLayoutRegions(visit func(int, layoutRegion)) {
	w := a.wv.world.WLD
	switch a.editorRegionKind {
	case 1:
		for i, sound := range w.Sounds {
			visit(i, layoutRegion{center: render.V3(sound.Center), radius: sound.Radius, sphere: true, label: layoutFileName(w.SoundAssets, sound.Asset)})
		}
	case 2:
		for i, music := range w.MusicZones {
			visit(i, layoutRegion{box: music.Box, yaw: music.Yaw, label: layoutFileName(w.MusicAssets, music.Asset)})
		}
	case 3:
		for i, sound := range w.SoundZones {
			var files []string
			for _, index := range sound.Assets {
				if name := layoutFileName(w.SoundAssets, index); name != "" {
					files = append(files, name)
				}
			}
			visit(i, layoutRegion{box: sound.Box, label: strings.Join(files, ", ")})
		}
	case 4:
		for i, label := range w.NamedAreas {
			name := label.Text
			if label.Mode == 0 {
				if localized := a.editorLabelText.Get(label.TextID); localized != "" {
					name = localized
				}
			} else if label.Mode == 2 {
				name = layoutBaseName(name)
			}
			visit(i, layoutRegion{box: label.Box, label: name})
		}
	case 6:
		for i, box := range w.Portals {
			if a.editorPortalBox == nil || i != a.editorRegionIndex {
				visit(i, layoutRegion{box: box, label: fmt.Sprintf("Portal %d", i)})
			}
		}
		if a.editorPortalBox != nil {
			visit(a.editorRegionIndex, layoutRegion{box: *a.editorPortalBox, label: "Placement"})
		}
	case 7, 8, 9:
		a.visitLayoutActorRegions(visit)
		if a.editorPortalBox != nil {
			visit(a.editorRegionIndex, layoutRegion{box: *a.editorPortalBox, label: "Placement"})
		}
	case 10:
		for i, entry := range w.Effects {
			visit(i, layoutRegion{center: render.V3(entry.Pos), radius: 1.25, sphere: true,
				label: fmt.Sprintf("Effect %d · #%d", i, entry.Effect)})
		}
		if a.editorPortalBox != nil {
			visit(a.editorRegionIndex, layoutRegion{box: *a.editorPortalBox, label: "Placement"})
		}
	case 11, 12, 13, 14, 15, 16, 17, 18, LayoutObjectLadders:
		a.visitLayoutObjects(visit)
	}
}

func layoutBaseName(name string) string {
	if name == "" {
		return ""
	}
	return path.Base(strings.ReplaceAll(name, `\`, "/"))
}

func layoutFileName(assets []string, index int32) string {
	if index < 0 || int(index) >= len(assets) {
		return ""
	}
	return layoutBaseName(assets[index])
}

func (r layoutRegion) bounds() (lo, hi render.V3) {
	for axis := range 3 {
		lo[axis], hi[axis] = min(r.box.Min[axis], r.box.Max[axis]), max(r.box.Min[axis], r.box.Max[axis])
	}
	return
}

func (a *App) drawLayoutRegions() {
	if a.editorRegionKind == 0 || (a.editorRegionKind == 5 || a.editorRegionKind == 19) && !a.editorBrushHit {
		return
	}
	if a.collisionLines == nil {
		var err error
		a.collisionLines, err = a.scene3d.NewDebugLines()
		if err != nil {
			log.Printf("layout region overlay: %v", err)
			a.editorRegionKind = 0
			return
		}
	}
	vertices := a.collisionVertices[:0]
	if a.editorRegionKind == 5 || a.editorRegionKind == 19 {
		center, radius := a.editorBrushPoint, a.editorBrushRadius
		point := func(i int) render.V3 {
			angle := float64(i) * math.Pi / 32
			x := center[0] + radius*float32(math.Cos(angle))
			z := center[2] + radius*float32(math.Sin(angle))
			return render.V3{x, a.wv.world.Height(x, z) + .18, z}
		}
		color := [4]float32{1, .72, .16, 1}
		for i := range 64 {
			vertices = append(vertices, render.DebugLineVertex{Position: point(i), Color: color},
				render.DebugLineVertex{Position: point(i + 1), Color: color})
		}
	}
	a.visitLayoutRegions(func(i int, region layoutRegion) {
		color := [4]float32{.25, .8, 1, .68}
		if i == a.editorRegionIndex {
			color = [4]float32{1, .68, .12, 1}
		}
		vertices = region.appendLines(vertices, color)
	})
	if a.editorRegionKind == LayoutObjectLadders && a.editorObjectModel != nil {
		for _, transform := range a.editorObjectTransforms {
			vertices = appendLadderFace(vertices, transform, a.editorObjectModel.BoundMin, a.editorObjectModel.BoundMax)
		}
	}
	vertices = a.appendLayoutPatrol(vertices)
	a.collisionVertices = vertices
	a.collisionLines.Draw(a.scene3d, vertices)
}

func (r layoutRegion) boxPosition(p render.V3) render.V3 {
	if r.yaw == 0 {
		return p
	}
	return musicZonePosition(p, world.MusicZone{Box: r.box, Yaw: r.yaw}, false)
}

func (r layoutRegion) appendLines(vertices []render.DebugLineVertex, color [4]float32) []render.DebugLineVertex {
	line := func(a, b render.V3) {
		vertices = append(vertices, render.DebugLineVertex{Position: a, Color: color}, render.DebugLineVertex{Position: b, Color: color})
	}
	if r.sphere {
		if r.radius <= 0 {
			return vertices
		}
		for axis := range 3 {
			point := func(i int) render.V3 {
				angle := float64(i) * math.Pi / 16
				p := r.center
				p[(axis+1)%3] += r.radius * float32(math.Cos(angle))
				p[(axis+2)%3] += r.radius * float32(math.Sin(angle))
				return p
			}
			for i := range 32 {
				line(point(i), point(i+1))
			}
		}
		return vertices
	}
	lo, hi := r.bounds()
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
			line(r.boxPosition(start), r.boxPosition(end))
		}
	}
	return vertices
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

func (a *App) drawLayoutRegionNames(w, h int) {
	if a.editorRegionKind == 0 {
		return
	}
	a.drawRegionNames(w, h, a.editorRegionIndex, a.visitLayoutRegions)
}

func (a *App) drawRegionNames(w, h, selected int, visit func(func(int, layoutRegion))) {
	type caption struct {
		text        string
		x, y, width int
		depth       float32
		selected    bool
	}
	vp := a.scene3d.View.Mul(a.scene3d.Proj)
	font := a.font
	var labels []caption
	visit(func(i int, region layoutRegion) {
		if region.label == "" {
			return
		}
		center := region.center
		if !region.sphere {
			lo, hi := region.bounds()
			center = region.boxPosition(lo.Add(hi).Scale(.5))
		}
		x, y, depth, visible := projectLabel(center, vp, w, h)
		if !visible {
			return
		}
		label := strings.Join(strings.Fields(region.label), " ")
		if label == "" {
			return
		}
		maxWidth := min(320, 2*min(x, w-x)-12)
		if maxWidth < 30 {
			return
		}
		width := font.Width(label)
		if width > maxWidth {
			runes := []rune(label)
			for width > maxWidth && len(runes) > 0 {
				runes = runes[:len(runes)-1]
				label = string(runes) + "…"
				width = font.Width(label)
			}
		}
		labels = append(labels, caption{label, x - width/2, y - font.Height/2, width, depth, i == selected})
	})
	sort.SliceStable(labels, func(i, j int) bool {
		if labels[i].selected != labels[j].selected {
			return labels[i].selected
		}
		return labels[i].depth < labels[j].depth
	})
	shown := labels[:0]
	for _, name := range labels {
		blocked := false
		for _, prior := range shown {
			if name.x <= prior.x+prior.width+8 && prior.x <= name.x+name.width+8 &&
				name.y <= prior.y+font.Height+4 && prior.y <= name.y+font.Height+4 {
				blocked = true
				break
			}
		}
		if blocked {
			continue
		}
		a.sprites.DrawFlat(a.white, float32(name.x-4), float32(name.y-2), float32(name.width+8), float32(font.Height+4), [4]float32{0, 0, 0, .66})
		color := white
		if name.selected {
			color = [4]float32{1, .79, .36, 1}
		}
		font.DrawOutlined(a.sprites, name.text, name.x, name.y, color)
		shown = append(shown, name)
	}
}
