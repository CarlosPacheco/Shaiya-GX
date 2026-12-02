package app

import "log"

// logDrawBreakdown writes, every ten seconds in the world, where the frame's
// draw calls go. It is always on so a plain client.log carries the evidence.
func (a *App) logDrawBreakdown(w, h int) {
	v := a.wv
	if v == nil || v.world == nil || a.clock < v.drawLogAt {
		return
	}
	v.drawLogAt = a.clock + 10
	s := a.clientSettings()
	log.Printf("draws: total=%d world=%d map=%d reflection=%d(reused=%t) ui=%d fps=%.0f view=%dx%d distance=%d details=%d water=%t mobfx=%t aa=%t entities=%d",
		a.performance.calls, v.draws.WorldScene, v.draws.WorldGeometry, v.draws.Reflected, v.draws.ReflectionReused, v.draws.UI,
		a.performance.fps, w, h, s.VisualDistance, s.Details, s.Water, s.MobEffects, s.AntiAliasing, len(a.state.Entities))
}
