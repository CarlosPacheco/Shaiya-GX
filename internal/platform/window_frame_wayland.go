//go:build (linux || freebsd || netbsd || openbsd) && (!x11 || wayland)

package platform

/*
#include <stdlib.h>
#include <wayland-client.h>

struct frame_callback {
	struct wl_callback *pending;
};

static void frame_done(void *data, struct wl_callback *callback, uint32_t time) {
	struct frame_callback *frame = data;
	frame->pending = NULL;
	wl_callback_destroy(callback);
}

static const struct wl_callback_listener frame_listener = { frame_done };

static int frame_pending(struct frame_callback *frame) {
	return frame && frame->pending;
}

static int request_frame(struct frame_callback *frame, struct wl_surface *surface) {
	if (frame->pending)
		return 0;
	struct wl_callback *callback = wl_surface_frame(surface);
	if (!callback)
		return 0;
	if (wl_callback_add_listener(callback, &frame_listener, frame) != 0) {
		wl_callback_destroy(callback);
		return 0;
	}
	frame->pending = callback;
	return 1;
}

static void cancel_frame(struct frame_callback *frame) {
	if (frame_pending(frame)) {
		wl_callback_destroy(frame->pending);
		frame->pending = NULL;
	}
}
*/
import "C"

import (
	"unsafe"

	"github.com/go-gl/glfw/v3.4/glfw"
)

type frameCallback struct {
	state *C.struct_frame_callback
}

// Wayland's GLFW backend never reports Iconified. Compositors can withhold
// frame callbacks for hidden surfaces. Focused windows keep their own pacing.
func (w *Window) frameReady() bool {
	return glfw.GetPlatform() != glfw.PlatformWayland ||
		w.GetAttrib(glfw.Focused) != 0 || C.frame_pending(w.frameCallback.state) == 0
}

// RequestFrameCallback attaches a notification to the next presentation.
func (w *Window) RequestFrameCallback() bool {
	if glfw.GetPlatform() != glfw.PlatformWayland {
		return false
	}
	if w.frameCallback.state == nil {
		w.frameCallback.state = (*C.struct_frame_callback)(C.calloc(1, C.sizeof_struct_frame_callback))
		if w.frameCallback.state == nil {
			return false
		}
	}
	surface := (*C.struct_wl_surface)(unsafe.Pointer(w.GetWaylandWindow()))
	return C.request_frame(w.frameCallback.state, surface) != 0
}

func (w *Window) CancelFrameCallback() { C.cancel_frame(w.frameCallback.state) }

func (f *frameCallback) close() {
	C.cancel_frame(f.state)
	C.free(unsafe.Pointer(f.state))
	f.state = nil
}
