package app

import "github.com/Spelunkern/Shaiya-GX/internal/render"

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
	direction := sunShadowLight
	if v.painted {
		direction = s.LightDir
		strength *= 1 - .55*min(v.day.current.stars, 1)
	}
	s.CaptureSun(&v.sunShadow, direction, center, strength, func() {
		v.world.DrawOpaque(s)
		a.drawNPCs()
		a.drawSelf()
		if wings := a.selfShadowWings(); wings != nil {
			wings.Draw(a.skinner, s)
		}
		if pet := a.selfShadowPet(); pet != nil {
			pet.Draw(a.skinner, s)
		}
		a.drawMonsters()
		a.drawTransforms()
	})
}
