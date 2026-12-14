package app

import (
	"github.com/Spelunkern/Shaiya-GX/internal/render"
	"github.com/Spelunkern/Shaiya-GX/internal/scene"
)

// sunShadowLight is the direction the sun shines for Dynamic Shadows: from
// the side of the sky where GX draws it, 40 degrees high.
var sunShadowLight = render.V3{0, -.643, -.766}

// sunShadowsActive: Dynamic Shadows covers outdoor maps and replaces the
// original silhouette and blob shadows there.
func (a *App) sunShadowsActive() bool {
	v := a.wv
	return a.clientSettings().DynamicShadows && v != nil && v.world != nil && v.world.Sky != nil && !a.editorPreview
}

func (a *App) captureSunShadows() {
	v, s := a.wv, a.scene3d
	if v.self == nil {
		return
	}
	center := render.V3{v.self.World[12], v.self.World[13], v.self.World[14]}
	// Cloud cover softens the shadows; they stay readable in rain and snow.
	strength := .44 * (1 - .25*min(v.weather.blend, 1))
	s.ClearSun()
	s.CaptureSun(&v.sunShadow, sunShadowLight, center, strength, func() {
		v.world.DrawOpaque(s)
		a.drawNPCs()
		a.drawSelf()
		a.drawRemotePlayers()
		a.drawMonsters()
		a.drawTransforms()
	})
}

// captureMenuSun shades the scene and its preview actor with the same sun as gameplay.
func (a *App) captureMenuSun(w *scene.World, actor *scene.Character, center render.V3) {
	s := a.scene3d
	s.ClearSun()
	if !a.clientSettings().DynamicShadows {
		a.menuSunShadow.Delete()
		return
	}
	s.CaptureSun(&a.menuSunShadow, sunShadowLight, center, .44, func() {
		w.DrawOpaque(s)
		if actor != nil {
			actor.Draw(a.skinner, s)
		}
	})
}
