//go:build gx_bgfx && cgo && (windows || darwin || (linux && !x11 && !wayland))

#include "capture.h"
#include <stdatomic.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>

enum { idle, pending, ready, failed };
static atomic_int state;
static uint8_t *pixels;
static uint32_t width, height;

static void gx_fatal(bgfx_callback_interface_t *self, const char *file, uint16_t line, bgfx_fatal_t code, const char *message) {
	fprintf(stderr, "bgfx %s:%u (%d): %s\n", file, (unsigned)line, code, message);
	if (code != BGFX_FATAL_DEBUG_CHECK) abort();
}

static void gx_trace(bgfx_callback_interface_t *self, const char *file, uint16_t line, const char *fmt, va_list args) {}
static void gx_profiler_begin(bgfx_callback_interface_t *self, const char *name, uint32_t abgr, const char *file, uint16_t line) {}
static void gx_noop(bgfx_callback_interface_t *self) {}
static uint32_t gx_cache_size(bgfx_callback_interface_t *self, uint64_t id) { return 0; }
static bool gx_cache_read(bgfx_callback_interface_t *self, uint64_t id, void *data, uint32_t size) { return false; }
static void gx_cache_write(bgfx_callback_interface_t *self, uint64_t id, const void *data, uint32_t size) {}
static void gx_capture_begin(bgfx_callback_interface_t *self, uint32_t w, uint32_t h, uint32_t pitch, bgfx_texture_format_t format, bool flip) {}
static void gx_capture_frame(bgfx_callback_interface_t *self, const void *data, uint32_t size) {}

static void gx_screenshot(bgfx_callback_interface_t *self, const char *path, uint32_t w, uint32_t h,
                          uint32_t pitch, bgfx_texture_format_t format, const void *data, uint32_t size, bool flip) {
	if (atomic_load(&state) != pending) return;
	uint64_t row = (uint64_t)w * 4;
	uint64_t bytes = row * h;
	if (w == 0 || h == 0 || row > pitch || (uint64_t)pitch * h > size ||
	    bytes > INT32_MAX || (format != BGFX_TEXTURE_FORMAT_RGBA8 && format != BGFX_TEXTURE_FORMAT_BGRA8)) {
		atomic_store(&state, failed);
		return;
	}
	pixels = malloc((size_t)bytes);
	if (!pixels) {
		atomic_store(&state, failed);
		return;
	}
	width = w;
	height = h;
	for (uint32_t y = 0; y < h; ++y) {
		uint8_t *dst = pixels + y * row;
		const uint8_t *src = (const uint8_t *)data + (size_t)(flip ? h - 1 - y : y) * pitch;
		if (format == BGFX_TEXTURE_FORMAT_RGBA8) {
			memcpy(dst, src, (size_t)row);
		} else {
			for (size_t x = 0; x < row; x += 4) {
				dst[x] = src[x + 2];
				dst[x + 1] = src[x + 1];
				dst[x + 2] = src[x];
				dst[x + 3] = src[x + 3];
			}
		}
	}
	atomic_store(&state, ready);
}

static const bgfx_callback_vtbl_t callback_functions = {
	.fatal = gx_fatal, .trace_vargs = gx_trace, .profiler_begin = gx_profiler_begin,
	.profiler_begin_literal = gx_profiler_begin, .profiler_end = gx_noop,
	.cache_read_size = gx_cache_size, .cache_read = gx_cache_read, .cache_write = gx_cache_write,
	.screen_shot = gx_screenshot, .capture_begin = gx_capture_begin, .capture_end = gx_noop,
	.capture_frame = gx_capture_frame,
};
static bgfx_callback_interface_t callback = { &callback_functions };

bgfx_callback_interface_t *gx_callbacks(void) { return &callback; }

void gx_capture_request(void) {
	atomic_store(&state, pending);
	bgfx_frame_buffer_handle_t backbuffer = { UINT16_MAX };
	bgfx_request_screen_shot(backbuffer, "GX");
}

uint8_t *gx_capture_take(uint32_t *w, uint32_t *h, bool *error) {
	int status = atomic_load(&state);
	*error = status == failed;
	if (status == failed) atomic_store(&state, idle);
	if (status != ready) return NULL;
	uint8_t *result = pixels;
	*w = width;
	*h = height;
	pixels = NULL;
	atomic_store(&state, idle);
	return result;
}

void gx_capture_reset(void) {
	free(pixels);
	pixels = NULL;
	atomic_store(&state, idle);
}
