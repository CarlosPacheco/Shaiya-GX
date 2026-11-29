package app

import (
	"fmt"
	"math"
	"time"

	"github.com/Spelunkern/Shaiya-GX/internal/data/text"
	"github.com/Spelunkern/Shaiya-GX/internal/data/world"

	"github.com/Spelunkern/Shaiya-GX/internal/game"
	"github.com/Spelunkern/Shaiya-GX/internal/render"
	"github.com/Spelunkern/Shaiya-GX/internal/scene"
)

// LoadWorldLayout installs a draft without connecting to a game server or
// spawning characters. A failed reload leaves the previous scene intact.
func (a *App) LoadWorldLayout(stem string, raw []byte, masks map[string][]byte) (render.V3, error) {
	if a.editorPreview && a.wv != nil {
		applied, err := a.wv.world.UpdateLayoutEnvironment(a.assets, raw, masks)
		if applied || err != nil {
			if applied {
				a.wv.waterCapture = reflectionCapture{}
			}
			return render.V3{}, err
		}
	}
	w, err := scene.LoadWorldLayout(a.assets, stem, raw, masks)
	if err != nil {
		return render.V3{}, err
	}
	a.releaseWorld()
	a.editorPreview = true
	a.editorLabelText = text.SysMsg{}
	if localized, err := a.arc.ReadFile("world/" + stem + ".txt"); err == nil {
		a.editorLabelText = text.ParseSysMsg(localized)
	}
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
	now := time.Now()
	if a.editorFPSStart.IsZero() {
		a.editorFPSStart = now
	} else {
		a.editorFPSFrames++
		if elapsed := now.Sub(a.editorFPSStart).Seconds(); elapsed >= .35 {
			a.editorFPS = int(math.Round(float64(a.editorFPSFrames) / elapsed))
			a.editorFPSStart, a.editorFPSFrames = now, 0
		}
	}
	a.frameDT = dt
	a.clock += dt
	a.wv.cameraEye, a.wv.cameraTarget = eye, eye.Add(direction)
	a.wv.cameraReady = true
	if a.sound != nil {
		a.audioError("device", a.sound.Update())
		a.updateMapAudio()
	}
	a.Draw(w, h)
}

// PickWorldLayoutTerrain projects the normalized pointer through the world camera.
func (a *App) PickWorldLayoutTerrain(eye, direction render.V3, nx, ny float64, w, h int) (int, int, bool) {
	return a.wv.world.PickTerrainSample(eye, layoutRay(direction, nx, ny, w, h))
}

func layoutRay(direction render.V3, nx, ny float64, w, h int) render.V3 {
	right := (render.V3{0, 1, 0}).Cross(direction).Norm()
	up := direction.Cross(right)
	tangent := math.Tan(nativeWorldFOV / 2)
	ray := direction.Add(right.Scale(float32(nx*tangent) * projectionAspect(w, h))).Add(up.Scale(float32(ny * tangent)))
	return ray.Norm()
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

func (a *App) SetWorldLayoutTools(sound, music bool, kind, index int) {
	if kind != a.editorRegionKind {
		a.editorActors = layoutActors{}
	}
	a.editorRegionKind, a.editorRegionIndex = kind, index
	if a.sound != nil {
		a.sound.SetMix(float64(boolInt(music)), 0, float64(boolInt(sound))*.55)
	}
}

func boolInt(value bool) int {
	if value {
		return 1
	}
	return 0
}

func (a *App) drawLayoutFPS(width int) {
	label := "— FPS"
	if a.editorFPS > 0 {
		label = fmt.Sprintf("%d FPS", a.editorFPS)
	}
	font := a.chatTextFont
	if font == nil {
		return
	}
	const scale = float32(1.15)
	textWidth := scale * float32(font.Width(label))
	x := float32(width) - textWidth - 14
	a.sprites.DrawFlat(a.white, x-6, 8, textWidth+12, scale*float32(font.Height)+8, [4]float32{0, 0, 0, .56})
	font.DrawScaled(a.sprites, label, x, 12, scale, white, 0)
}

func (a *App) WorldLayoutAudioPosition(eye render.V3) render.V3 {
	return a.wv.world.LayoutAudioListener(eye)
}

func (a *App) TerrainBrushPoint(eye, direction render.V3, nx, ny float64, w, h int) (render.V3, bool) {
	return a.wv.world.PickTerrainPoint(eye, layoutRay(direction, nx, ny, w, h))
}

func (a *App) SetTerrainBrush(point render.V3, radius float32, hit bool) {
	a.editorBrushPoint, a.editorBrushRadius, a.editorBrushHit = point, radius, hit
}

// PortalPlacementPoint picks the field surface or authored dungeon collision.
func (a *App) PortalPlacementPoint(eye, direction render.V3, nx, ny float64, width, height int) (render.V3, bool) {
	world := a.wv.world
	ray := layoutRay(direction, nx, ny, width, height)
	if world.WLD.Dungeon {
		return world.CameraIntersection(eye, eye.Add(ray.Scale(2000)))
	}
	return world.PickTerrainPoint(eye, ray)
}

func (a *App) SetPortalPreview(lo, hi render.V3, active bool) {
	if active {
		if a.editorPortalBox == nil {
			a.editorPortalBox = new(world.Box)
		}
		*a.editorPortalBox = world.Box{Min: world.Vec3(lo), Max: world.Vec3(hi)}
	} else {
		a.editorPortalBox = nil
	}
}

func (a *App) LoadLayoutEffectPreview(library string, sequence int) error {
	a.editorEffect, a.editorEffectVisible = nil, false
	if library == "" || sequence < 0 {
		return nil
	}
	preview, err := a.assets.BuildMapEffectPreview(library, sequence)
	if err == nil {
		a.editorEffect = preview
	}
	return err
}

func (a *App) PlaceLayoutEffectPreview(pos, forward, up render.V3, visible bool) {
	a.editorEffectVisible = visible && a.editorEffect != nil
	if a.editorEffectVisible {
		a.editorEffect.SetTransform(render.Basis(pos, forward, up))
	}
}
