package app

import (
	"math"
)

// EP5 0x56bc40/0x56be20 use ui_rapis001 for success, 002 for failure.
// Its service panels flash flare0 additively over the target
// for 500ms (0x4a8f26). Trigger once from a confirmed operation, never a click.
const forgeShineSeconds = .5

func (a *App) forgeResult(success bool) {
	a.blacksmith.shineUntil = a.forgeCue(success)
}

// forgeCue plays the result's sound and returns when its flash ends.
func (a *App) forgeCue(success bool) float64 {
	name, until := "Sound/ui_rapis002.ogg", 0.0
	if success {
		name, until = "Sound/ui_rapis001.ogg", a.clock+forgeShineSeconds
	}
	if a.sound != nil {
		a.audioError(name, a.sound.Play(name, 1))
	}
	return until
}

func (a *App) drawForgeShine(x, y int) {
	if sx, sy := a.blacksmithUI.Slot(0); sx >= 0 {
		a.drawSlotShine(x+sx, y+sy, a.blacksmith.shineUntil)
	}
}

// drawSlotShine flashes over the 32px slot at x, y until the given time.
func (a *App) drawSlotShine(x, y int, until float64) {
	remaining := until - a.clock
	if remaining <= 0 || remaining > forgeShineSeconds || a.assets == nil {
		return
	}
	tex := a.lensFlareTexture("flare0")
	if tex == nil {
		return
	}
	progress := (forgeShineSeconds - remaining) / forgeShineSeconds
	alpha := float32(math.Sin(progress * math.Pi))
	a.sprites.Flush()
	a.sprites.AdditiveBlend(true)
	a.sprites.Draw(tex, float32(x-32), float32(y-32), 100, 100, 0, 0, 1, 1, [4]float32{1, 1, 1, alpha})
	a.sprites.Flush()
	a.sprites.AlphaBlend()
}
