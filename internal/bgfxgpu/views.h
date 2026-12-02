#ifndef GX_BGFX_VIEWS_H
#define GX_BGFX_VIEWS_H

// bgfx runs views in numeric order. Present the UI after the offscreen
// sampling and blit so the backbuffer is current for screenshot callbacks.
enum {
	GX_VIEW_SELF_SHADOW = 0, // Slots 0–15 are the local and nearby actor masks.
	GX_VIEW_REFLECTION_SKY = 16,
	GX_VIEW_REFLECTION,
	GX_VIEW_SKY,
	GX_VIEW_WORLD,
	GX_VIEW_WATER_COPY,
	GX_VIEW_TRANSLUCENT,
	GX_VIEW_TEMPORAL,
	GX_VIEW_DEPTH_SAMPLE,
	GX_VIEW_DEPTH_TRANSFER,
	GX_VIEW_PORTRAIT,
	GX_VIEW_EQUIPMENT,
	GX_VIEW_EMBLEM,
	GX_VIEW_INSPECT,
	GX_VIEW_MALL,
	GX_VIEW_APPEARANCE,
	GX_VIEW_FXAA,
	GX_VIEW_GLOW_DOWNSAMPLE,
	GX_VIEW_GLOW_FILTER,
	GX_VIEW_GLOW_COMPOSITE,
	GX_VIEW_UI,
	GX_VIEW_BRIGHTNESS
};

#endif
