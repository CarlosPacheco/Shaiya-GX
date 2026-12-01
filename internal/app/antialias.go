package app

import (
	"github.com/Spelunkern/Shaiya-GX/internal/clientlog"
	"github.com/Spelunkern/Shaiya-GX/internal/render"
)

// antialiasSamples is the single GX antialiasing mode: MSAA 4x, or the
// highest count below it that the GPU supports for the scene formats.
const antialiasSamples = 4

// beginSceneAntialias redirects the 3D pass into a multisampled target when
// Anti Aliasing is on. It returns the target to resolve, or nil.
func (a *App) beginSceneAntialias(w, h int) *render.MSAATarget {
	if !a.clientSettings().AntiAliasing || a.frameTarget == nil || a.msaaFailed {
		if a.msaaTarget != nil {
			a.msaaTarget.Delete()
			a.msaaTarget = nil
		}
		return nil
	}
	samples := 0
	for _, n := range a.aaSamples {
		if n <= antialiasSamples {
			samples = max(samples, n)
		}
	}
	if samples < 2 {
		return nil
	}
	if !a.msaaTarget.Matches(w, h, samples) {
		a.msaaTarget.Delete()
		var err error
		a.msaaTarget, err = render.NewMSAATarget(w, h, samples)
		if err != nil {
			clientlog.Warnf("antialias: %v", err)
			a.msaaFailed = true
			return nil
		}
	}
	a.msaaTarget.Begin()
	return a.msaaTarget
}

// endSceneAntialias resolves MSAA on the finished 3D scene, before glow and
// before any UI, so text and the HUD are never filtered.
func (a *App) endSceneAntialias(msaa *render.MSAATarget) {
	if msaa != nil {
		msaa.Resolve()
	}
}
