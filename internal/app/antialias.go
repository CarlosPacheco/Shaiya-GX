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
	samples := sceneSampleCount(a.aaSamples)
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

func sceneSampleCount(supported []int) int {
	samples := 0
	for _, n := range supported {
		if n <= antialiasSamples {
			samples = max(samples, n)
		}
	}
	return samples
}

// endSceneAntialias resolves MSAA on the finished 3D scene, before glow and
// before any UI, so text and the HUD are never filtered.
func (a *App) endSceneAntialias(msaa *render.MSAATarget) {
	if msaa != nil {
		msaa.Resolve()
	}
}

// renderScales are the 3D resolution scales of Details: 0 low, 1 medium,
// 2 high (full resolution).
var renderScales = [3]float64{.5, .75, 1}

func scaledSize(w, h, details int) (int, int) {
	scale := renderScales[min(max(details, 0), len(renderScales)-1)]
	return max(1, int(float64(w)*scale+.5)), max(1, int(float64(h)*scale+.5))
}

// beginSceneScale redirects the 3D scene into a reduced-resolution target
// when Details asks for one; nil keeps drawing at full resolution.
func (a *App) beginSceneScale(w, h int) *render.ScaledTarget {
	sw, sh := scaledSize(w, h, a.clientSettings().Details)
	if a.frameTarget == nil || a.scaledFailed || sw == w && sh == h {
		if a.scaledTarget != nil {
			a.scaledTarget.Delete()
			a.scaledTarget = nil
		}
		return nil
	}
	if !a.scaledTarget.Matches(sw, sh) {
		a.scaledTarget.Delete()
		var err error
		a.scaledTarget, err = render.NewScaledTarget(sw, sh)
		if err != nil {
			clientlog.Warnf("render scale: %v", err)
			a.scaledFailed = true
			a.scaledTarget = nil
			return nil
		}
	}
	a.scaledTarget.Begin()
	return a.scaledTarget
}
