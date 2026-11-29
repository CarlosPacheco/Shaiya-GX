package app

import (
	"math"

	"github.com/Spelunkern/Shaiya-GX/internal/game"
	"github.com/Spelunkern/Shaiya-GX/internal/render"
	"github.com/Spelunkern/Shaiya-GX/internal/scene"
)

// LoadWorldLayout installs a draft without connecting to a game server or
// spawning characters. A failed reload leaves the previous scene intact.
func (a *App) LoadWorldLayout(stem string, raw []byte) (render.V3, error) {
	if a.editorPreview && a.wv != nil {
		applied, err := a.wv.world.UpdateLayoutEnvironment(a.assets, raw)
		if applied || err != nil {
			if applied {
				a.wv.waterCapture = reflectionCapture{}
			}
			return render.V3{}, err
		}
	}
	w, err := scene.LoadWorldLayout(a.assets, stem, raw)
	if err != nil {
		return render.V3{}, err
	}
	a.releaseWorld()
	a.editorPreview = true
	a.state = game.New()
	a.state.Phase = game.PhaseInWorld
	a.screen = screenWorld
	a.wv = &worldView{world: w}
	center := float32(w.WLD.MapSize) / 2
	eye := render.V3{center, w.Height(center, center) + 28, center}
	if w.WLD.Dungeon {
		eye = w.DungeonPreviewEye()
	}
	return eye, nil
}

// DrawWorldLayout uses the normal world passes with an editor camera.
func (a *App) DrawWorldLayout(eye, direction render.V3, w, h int, dt float64) {
	a.frameDT = dt
	a.clock += dt
	a.wv.cameraEye, a.wv.cameraTarget = eye, eye.Add(direction)
	a.wv.cameraReady = true
	a.Draw(w, h)
}

// PickWorldLayoutTerrain projects the normalized pointer through the world camera.
func (a *App) PickWorldLayoutTerrain(eye, direction render.V3, nx, ny float64, w, h int) (int, int, bool) {
	right := (render.V3{0, 1, 0}).Cross(direction).Norm()
	up := direction.Cross(right)
	tangent := math.Tan(nativeWorldFOV / 2)
	ray := direction.Add(right.Scale(float32(nx*tangent) * projectionAspect(w, h))).Add(up.Scale(float32(ny * tangent)))
	return a.wv.world.PickTerrainSample(eye, ray.Norm())
}

// SetWorldLayoutView applies the canonical game settings only to the preview.
func (a *App) SetWorldLayoutView(distance, glow, brightness int, reflections bool) {
	if !a.editorPreview || a.gameMenu == nil {
		return
	}
	settings := a.gameMenu.Settings
	settings.VisualDistance, settings.Glow, settings.Brightness = distance, glow, brightness
	settings.Water = reflections
	if settings.Valid() {
		a.gameMenu.Settings = settings
	}
}

func (a *App) MoveWorldLayoutCamera(eye, delta render.V3) render.V3 {
	return a.wv.world.MoveLayoutCamera(eye, delta)
}
