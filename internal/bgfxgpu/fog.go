//go:build gx_bgfx && cgo && (windows || darwin || (linux && !x11 && !wayland))

package bgfxgpu

/*
#include <bgfx/c99/bgfx.h>
#include "views.h"
static bgfx_uniform_handle_t gx_fog_uniform(bool color) {
	return bgfx_create_uniform(color ? "u_gxFogColor" : "u_gxFogRange", BGFX_UNIFORM_TYPE_VEC4, 1);
}
*/
import "C"

import "github.com/Spelunkern/Shaiya-GX/internal/render"

func (d *Device) initFog() bool {
	d.fog = [2]C.bgfx_uniform_handle_t{C.gx_fog_uniform(true), C.gx_fog_uniform(false)}
	return d.fog[0].idx != invalidHandle && d.fog[1].idx != invalidHandle
}

func (d *Device) closeFog() {
	for _, uniform := range d.fog {
		if uniform.idx != invalidHandle {
			C.bgfx_destroy_uniform(uniform)
		}
	}
}

// SetWorldFog applies the native view-depth fog to subsequent world draws.
func (d *Device) SetWorldFog(color render.V3, near, far float32) {
	d.fogValues = [8]C.float{C.float(color[0]), C.float(color[1]), C.float(color[2]), 0, C.float(near), C.float(far)}
}

// fogForView keeps above-water capture lighting separate from the main scene.
func (d *Device) fogForView(view C.bgfx_view_id_t) *C.float {
	if view == C.GX_VIEW_REFLECTION {
		return &d.waterFog[0]
	}
	return &d.fogValues[0]
}
