#ifndef GX_BGFX_FOG_H
#define GX_BGFX_FOG_H

#include <bgfx/c99/bgfx.h>

static inline void gx_set_fog(const bgfx_uniform_handle_t *uniforms, const float *fog, bool enabled, bool clip) {
	const float range[4] = {enabled ? fog[4] : 0, enabled ? fog[5] : 0, clip ? 1 : 0, 0};
	if (enabled) bgfx_set_uniform(uniforms[0], fog, 1);
	bgfx_set_uniform(uniforms[1], range, 1);
}

#endif
