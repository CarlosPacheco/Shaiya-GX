package app

import (
	"math"

	"github.com/Spelunkern/Shaiya-GX/internal/clientlog"
	"github.com/Spelunkern/Shaiya-GX/internal/render"
)

// antialiasSamples is the single GX antialiasing mode: MSAA 4x, or the
// highest count below it that the GPU supports for the scene formats.
const antialiasSamples = 4

// renderScales maps the Details slider (0 low .. 2 high) to the 3D render
// scale. The UI is always drawn at full resolution.
var renderScales = [3]float64{.70, .85, 1}

func (a *App) renderScale() float64 {
	return renderScales[min(max(a.clientSettings().Details, 0), 2)]
}

func scaledSize(w, h int, scale float64) (int, int) {
	return max(1, int(math.Round(float64(w)*scale))), max(1, int(math.Round(float64(h)*scale)))
}

// beginSceneAntialias redirects the 3D pass into an offscreen target when
// Anti Aliasing is on or Details lowers the render scale. It returns the
// target to resolve (or nil) and the size the 3D scene must be drawn at.
func (a *App) beginSceneAntialias(w, h int) (*render.MSAATarget, int, int) {
	samples := 0
	if a.clientSettings().AntiAliasing {
		for _, n := range a.aaSamples {
			if n <= antialiasSamples {
				samples = max(samples, n)
			}
		}
		if samples < 2 {
			samples = 0
		}
	}
	sw, sh := scaledSize(w, h, a.renderScale())
	if (samples == 0 && sw == w && sh == h) || a.frameTarget == nil || a.msaaFailed {
		if a.msaaTarget != nil {
			a.msaaTarget.Delete()
			a.msaaTarget = nil
		}
		return nil, w, h
	}
	if !a.msaaTarget.MatchesScaled(sw, sh, w, h, samples) {
		a.msaaTarget.Delete()
		var err error
		a.msaaTarget, err = render.NewSceneTarget(sw, sh, w, h, samples)
		if err != nil {
			clientlog.Warnf("scene target: %v", err)
			a.msaaFailed = true
			return nil, w, h
		}
	}
	a.msaaTarget.Begin()
	return a.msaaTarget, sw, sh
}

// endSceneAntialias resolves MSAA and render scale on the finished 3D scene,
// before glow and before any UI, so text and the HUD are never filtered.
func (a *App) endSceneAntialias(msaa *render.MSAATarget) {
	if msaa != nil {
		msaa.Resolve()
	}
}
