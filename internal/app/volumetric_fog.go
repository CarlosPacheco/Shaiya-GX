package app

import (
	"github.com/Spelunkern/Shaiya-GX/internal/render"
	"github.com/Spelunkern/Shaiya-GX/internal/render/vulkan"
)

// fogView keeps the ground level and the clock of Volumetric Fog.
type fogView struct {
	base, seconds float32
	started       bool
}

// apply adds low fog to the screen pass. It lies on the ground around the
// player, followed slowly so that stairs and jumps do not move it.
func (f *fogView) apply(w *vulkan.Weather, view render.M4, eye, target render.V3, fogEnd, far, dt float32) {
	ground := target[1] - 1.5
	if !f.started || ground-f.base > 40 || f.base-ground > 40 {
		f.base, f.started = ground, true
	}
	f.base += (ground - f.base) * min(max(dt, 0)*.25, 1)
	f.seconds += dt
	if f.seconds > 3600 {
		f.seconds -= 3600
	}
	if w.Kind == 0 {
		*w = cameraWeather(view, eye, fogEnd, far)
		w.Seconds = f.seconds
	}
	w.Fog, w.FogBase = 1, f.base
	// Measured past the character, so that zooming out does not bring it closer.
	w.FogStart = target.Sub(eye).Len() + 22
	w.Sun = daySkies[1].sun.Norm()
}
