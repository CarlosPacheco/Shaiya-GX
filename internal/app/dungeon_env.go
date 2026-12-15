package app

import (
	"math"

	"github.com/Spelunkern/Shaiya-GX/internal/render"
	"github.com/Spelunkern/Shaiya-GX/internal/render/vulkan"
)

// Dungeon Environments: dungeons have no day, so they are always dim and cool,
// and their map effects and the enchantments light them as they do at night.
var (
	dungeonLight = [4]float32{.54, .56, .66, 1} // scenery multiplier
	dungeonLift  = [4]float32{.016, .018, .032, 0}
)

// Lamps are stronger and reach further than under the night sky.
const dungeonLamps, dungeonReach = 1.5, 1.4

const stageLamps = .5

// darkenDungeon dims the frame's scenery and returns its darkened fog.
func (a *App) darkenDungeon(fog render.V3) render.V3 {
	s := a.scene3d
	s.DayLight, s.DayLift, s.NightGlow = dungeonLight, dungeonLift, dungeonLamps
	return render.V3{fog[0] * .50, fog[1] * .50, fog[2] * .60}
}

// addTorchLight keeps the way ahead readable: a soft warm light over the
// player.
func (a *App) addTorchLight() {
	if a.wv.self == nil {
		return
	}
	at := a.wv.visualPosition()
	a.scene3d.AddNightLight(vulkan.NightLight{Pos: at.Add(render.V3{0, 2.6, 0}), Radius: 11, Color: [3]float32{.42, .34, .24}})
}

// The login, server and creation stages take the dungeon look too.

// beginDungeonStage darkens a menu stage before it is drawn.
func (a *App) beginDungeonStage() bool {
	s := a.scene3d
	s.NightGlow, s.Lights = 0, s.Lights[:0]
	if !a.clientSettings().DungeonEnvironments {
		return false
	}
	s.FogColor = a.darkenDungeon(s.FogColor)
	// The stages are small and close to the camera: gentler lamps.
	s.NightGlow = stageLamps
	return true
}

// endDungeonStage lights the stage drawn with that camera and restores the
// scene for whatever follows.
func (a *App) endDungeonStage(eye render.V3, near, far float32) {
	s := a.scene3d
	a.stageLamps = render.PickNightLights(a.stageLamps, s.Lights, eye, render.ViewFrustum(s.View, s.VisibilityProjection()), s.NightGlow)
	s.SetNightLights(vulkan.NightLights{
		Right: [3]float32{s.View[0], s.View[4], s.View[8]}, Up: [3]float32{s.View[1], s.View[5], s.View[9]},
		Forward: [3]float32{s.View[2], s.View[6], s.View[10]}, Eye: eye,
		TanHalfY: float32(math.Tan(math.Pi / 8)), Near: near, Far: far, Lights: a.stageLamps,
	})
	s.NightGlow, s.Lights = 0, s.Lights[:0]
	s.DayLight, s.DayLift = [4]float32{}, [4]float32{}
}
