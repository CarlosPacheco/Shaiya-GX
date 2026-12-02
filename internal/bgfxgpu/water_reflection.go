//go:build gx_bgfx && cgo && (windows || darwin || (linux && !x11 && !wayland))

package bgfxgpu

/*
#include <bgfx/c99/bgfx.h>
#include "views.h"
*/
import "C"

import "github.com/Spelunkern/Shaiya-GX/internal/render"

// CaptureWaterSurface renders the scene above the water from the underwater
// camera, or from a mirrored camera for an above-water reflection.
func (w *FieldWater) CaptureWaterSurface(d *Device, eye render.V3, view, projection render.M4, clear uint32, submerged bool, overcast float32, dt float64,
	draw func(render.V3, render.M4, render.M4, bool) error) error {
	if w == nil || w.pass == nil || d.worldTarget == nil || (!submerged && eye[1] <= 0) {
		d.reflectionCache = reflectionCache{}
		return nil
	}
	offset := float32(waterReflectionOffset)
	if submerged {
		offset = waterRefractionOffset
	}
	region, visible := waterSurfaceRegion(w.size, view.Mul(projection), offset)
	if !visible {
		d.reflectionCache = reflectionCache{}
		return nil
	}
	width, height := d.worldTarget.Size()
	width, height = max(1, width/2), max(1, height/2)
	if tw, th := d.waterReflection.Size(); tw != width || th != height {
		target, err := d.NewRenderTarget(width, height)
		if err != nil {
			return err
		}
		d.waterReflection.Close()
		d.waterReflection = target
	}
	d.waterTransmission, d.waterFog = submerged, d.fogValues
	input := reflectionState{surface: w, target: d.waterReflection, eye: eye, view: view, projection: projection,
		fog: d.fogValues, clear: clear, overcast: overcast, reverseDepth: d.reverseDepth}
	if !submerged {
		mirror := render.Identity()
		mirror[5] = -1
		view = mirror.Mul(view)
		eye[1] = -eye[1]
	}
	// Pad for bilinear sampling and rounding at half resolution.
	region = region.Expand(2/float32(width), 2/float32(height))
	cullProjection := region.CropProjection(projection)
	if !submerged && d.reflectionCache.reuse(input, dt) {
		d.reflectionReady = true
		return draw(eye, view, cullProjection, false)
	}
	d.reflectionCache = reflectionCache{}
	d.reflecting = true
	defer func() { d.reflecting = false }()
	// Scissors use top-left coordinates, unlike ScreenRegion.
	x, y, sw, sh := region.Pixels(int32(width), int32(height))
	top := int32(height) - y - sh
	for _, id := range [...]C.bgfx_view_id_t{C.GX_VIEW_REFLECTION_SKY, C.GX_VIEW_REFLECTION} {
		C.bgfx_set_view_scissor(id, C.uint16_t(x), C.uint16_t(top), C.uint16_t(sw), C.uint16_t(sh))
	}
	d.waterReflection.bind(C.GX_VIEW_REFLECTION, clear, d.clearDepth())
	d.setCamera(C.GX_VIEW_REFLECTION, view, projection, d.reverseDepth)
	C.bgfx_touch(C.GX_VIEW_REFLECTION)
	if err := draw(eye, view, cullProjection, true); err != nil {
		return err
	}
	d.reflectionFrustum = render.ViewFrustum(view, cullProjection)
	d.reflectionReady, d.waterCaptureScheduled = true, true
	if !submerged {
		d.reflectionCache.input = input
	}
	return nil
}

// HasWaterCapture reports whether this frame redraws the reflection or refraction.
func (d *Device) HasWaterCapture() bool { return d.waterCaptureScheduled }

// WaterReflectionTarget returns the current above-water capture for diagnostics.
func (d *Device) WaterReflectionTarget() *RenderTarget {
	if !d.reflectionReady || d.waterTransmission {
		return nil
	}
	return d.waterReflection
}

// FinishWaterCapture adds blended geometry after all above-water opaque
// draws, including posed actors, have been submitted.
func (d *Device) FinishWaterCapture(draw func() error) error {
	if !d.waterCaptureScheduled {
		return nil
	}
	d.reflecting = true
	defer func() { d.reflecting = false }()
	return draw()
}

type reflectionState struct {
	surface          *FieldWater
	target           *RenderTarget
	eye              render.V3
	view, projection render.M4
	fog              [8]C.float
	clear            uint32
	overcast         float32
	reverseDepth     bool
}

type reflectionCache struct {
	input reflectionState
	age   float64
}

// Match the canonical reflection cadence while the render inputs are stable.
func (c *reflectionCache) reuse(input reflectionState, dt float64) bool {
	const maxAge = 1.0 / 30
	if input.target == nil || c.input != input || !(dt > 0 && dt < maxAge) {
		return false
	}
	c.age += dt
	return c.age < maxAge-1e-9
}
