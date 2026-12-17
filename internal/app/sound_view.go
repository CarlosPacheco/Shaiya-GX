package app

import (
	"fmt"
	"math"
	"strings"

	"github.com/Spelunkern/Shaiya-GX/internal/render"
)

func (a *App) soundViewCommand(text string) bool {
	fields := strings.Fields(text)
	if len(fields) == 0 || !strings.EqualFold(fields[0], "/soundview") {
		return false
	}
	if a.state == nil || !a.state.Self.IsGM {
		a.questMessageID(12026)
		return true
	}
	if a.wv == nil {
		return true
	}
	switch {
	case len(fields) == 1:
		a.wv.soundView = !a.wv.soundView
	case len(fields) == 2 && strings.EqualFold(fields[1], "on"):
		a.wv.soundView = true
	case len(fields) == 2 && strings.EqualFold(fields[1], "off"):
		a.wv.soundView = false
	default:
		a.questMessageID(12432)
		return true
	}
	if a.wv.soundView {
		a.questMessageID(12433)
	} else {
		a.questMessageID(12434)
	}
	return true
}

type soundViewRegion struct {
	layoutRegion
	fade  float32
	color [4]float32
}

func (a *App) soundViewActive() bool {
	v := a.wv
	if v == nil || !v.soundView {
		return false
	}
	if a.state == nil || !a.state.Self.IsGM {
		v.soundView = false
		return false
	}
	return v.world != nil && v.world.WLD != nil
}

func (a *App) visitSoundViewRegions(visit func(soundViewRegion)) {
	w := a.wv.world.WLD
	for _, z := range w.MusicZones {
		if name := layoutFileName(w.MusicAssets, z.Asset); name != "" {
			fade := float32(musicZoneRadius(z))
			visit(soundViewRegion{
				layoutRegion: layoutRegion{box: z.Box, label: fmt.Sprintf("%s (+%g)", name, fade)},
				fade:         fade, color: [4]float32{1, .72, .2, .88},
			})
		}
	}
	for _, z := range w.SoundZones {
		var files []string
		for _, asset := range z.Assets {
			if name := layoutFileName(w.SoundAssets, asset); name != "" {
				files = append(files, name)
			}
		}
		if len(files) != 0 {
			visit(soundViewRegion{
				layoutRegion: layoutRegion{box: z.Box, label: strings.Join(files, ", ")},
				color:        [4]float32{.18, .9, 1, .85},
			})
		}
	}
	for _, e := range w.Sounds {
		if name := layoutFileName(w.SoundAssets, e.Asset); name != "" && e.Radius > 0 {
			radius := float32(soundEmitterRadius(w.SoundAssets[e.Asset], e.Radius, a.editorPreview))
			visit(soundViewRegion{
				layoutRegion: layoutRegion{center: render.V3(e.Center), radius: radius, sphere: true,
					label: fmt.Sprintf("%s (%.1f)", name, radius)},
				color: [4]float32{.52, 1, .3, .82},
			})
		}
	}
}

func (a *App) drawSoundView() {
	if !a.soundViewActive() {
		return
	}
	vertices := a.collisionVertices[:0]
	frustum := render.ViewFrustum(a.scene3d.View, a.scene3d.Proj)
	a.visitSoundViewRegions(func(region soundViewRegion) {
		if region.sphere {
			if !frustum.SphereVisible(region.center, region.radius) {
				return
			}
		} else {
			lo, hi := region.bounds()
			pad := render.V3{region.fade, region.fade, region.fade}
			if !frustum.BoxVisible(lo.Sub(pad), hi.Add(pad)) {
				return
			}
		}
		vertices = region.appendLines(vertices, region.color)
		if region.fade > 0 {
			vertices = region.appendFadeLines(vertices)
		}
	})
	listener := a.wv.pos
	if a.editorPreview {
		listener = a.wv.world.LayoutAudioListener(a.wv.cameraEye)
	}
	for axis := range 3 {
		from, to := listener, listener
		from[axis] -= .45
		to[axis] += .45
		color := [4]float32{1, .28, .85, 1}
		vertices = append(vertices, render.DebugLineVertex{Position: from, Color: color}, render.DebugLineVertex{Position: to, Color: color})
	}
	a.collisionVertices = vertices
	if a.collisionLines == nil {
		a.collisionLines, _ = a.scene3d.NewDebugLines()
	}
	a.collisionLines.Draw(a.scene3d, vertices)
}

// Each face traces the outer limit measured from the nearest point on the
// music box. Curved corners reflect the same Euclidean distance as audio.
func (r soundViewRegion) appendFadeLines(vertices []render.DebugLineVertex) []render.DebugLineVertex {
	lo, hi := r.bounds()
	color := r.color
	color[3] *= .48
	for axis := range 3 {
		u, v := (axis+1)%3, (axis+2)%3
		corners := [4][2]float32{{hi[u], hi[v]}, {lo[u], hi[v]}, {lo[u], lo[v]}, {hi[u], lo[v]}}
		for _, plane := range [2]float32{lo[axis], hi[axis]} {
			var first, previous render.V3
			for corner, uv := range corners {
				for step := range 9 {
					angle := (float64(corner) + float64(step)/8) * (math.Pi / 2)
					var p render.V3
					p[axis] = plane
					p[u] = uv[0] + r.fade*float32(math.Cos(angle))
					p[v] = uv[1] + r.fade*float32(math.Sin(angle))
					if corner == 0 && step == 0 {
						first = p
					} else {
						vertices = append(vertices, render.DebugLineVertex{Position: previous, Color: color}, render.DebugLineVertex{Position: p, Color: color})
					}
					previous = p
				}
			}
			vertices = append(vertices, render.DebugLineVertex{Position: previous, Color: color}, render.DebugLineVertex{Position: first, Color: color})
		}
	}
	return vertices
}

func (a *App) drawSoundViewNames(w, h int) {
	if a.soundViewActive() {
		a.drawRegionNames(w, h, -1, func(visit func(int, layoutRegion)) {
			a.visitSoundViewRegions(func(region soundViewRegion) { visit(0, region.layoutRegion) })
		})
	}
}
