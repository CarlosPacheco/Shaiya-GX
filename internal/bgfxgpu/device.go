//go:build gx_bgfx && cgo && (windows || darwin || (linux && !x11 && !wayland))

package bgfxgpu

/*
#include <stdint.h>
#include "capture.h"
#include "views.h"

static bool gx_start(bgfx_renderer_type_t backend, void *display,
                     uintptr_t window, bool wayland, bool vsync, uint32_t width, uint32_t height, bool opaqueX11) {
	bgfx_init_t config;
	bgfx_init_ctor(&config);
	config.type = backend;
	config.fallback = false;
	config.callback = gx_callbacks();
	if (vsync) config.reset |= BGFX_RESET_VSYNC;
	config.swapChain.ndt = display;
	config.swapChain.nwh = (void *)window;
	if (wayland) config.platformData.type = BGFX_NATIVE_WINDOW_HANDLE_TYPE_WAYLAND;
	config.swapChain.width = width;
	config.swapChain.height = height;
	if (opaqueX11) config.swapChain.formatColor = BGFX_TEXTURE_FORMAT_RGB8;
	return bgfx_init(&config);
}

static void gx_resize(void *display, uintptr_t window, bool vsync, uint32_t width, uint32_t height,
                      bool opaqueX11, bgfx_texture_format_t depthFormat) {
	bgfx_init_t config;
	bgfx_init_ctor(&config);
	config.swapChain.ndt = display;
	config.swapChain.nwh = (void *)window;
	config.swapChain.width = width;
	config.swapChain.height = height;
	if (vsync) config.reset |= BGFX_RESET_VSYNC;
	if (opaqueX11) config.swapChain.formatColor = BGFX_TEXTURE_FORMAT_RGB8;
	config.swapChain.formatDepthStencil = depthFormat;
	bgfx_reset(config.reset, &config.swapChain);
}
*/
import "C"

import (
	"fmt"
	"runtime"
	"unsafe"

	"github.com/Spelunkern/Shaiya-GX/internal/platform"
	"github.com/Spelunkern/Shaiya-GX/internal/render"
	"github.com/Spelunkern/Shaiya-GX/internal/renderapi"
)

// Device owns bgfx on the OS thread that opened its window.
type Device struct {
	frame                            uint32
	name                             string
	window                           *platform.Window
	display                          unsafe.Pointer
	handle                           uintptr
	vsync, resetPending              bool
	reverseDepth                     bool
	capturePending                   bool
	opaqueX11                        bool
	depthFormat                      C.bgfx_texture_format_t
	worldTarget                      *RenderTarget
	temporalJitter                   [2]float32
	temporalView, temporalProjection render.M4
	waterBackground                  *Texture
	waterReflection                  *RenderTarget
	reflecting, reflectionReady      bool
	waterCaptureScheduled            bool
	actorCulling                     bool
	characterTextures                map[string]*Texture
	skinMeshes                       map[string]*sharedSkin
	worldFrustum, reflectionFrustum  render.Frustum
	reflectionCache                  reflectionCache
	waterTransmission                bool
	fog                              [2]C.bgfx_uniform_handle_t
	fogValues, waterFog              [8]C.float
	width, height                    int
}

func Open(window *platform.Window, backend renderapi.Backend, vsync bool) (*Device, error) {
	display, handle, wayland, err := windowSurface(window)
	if err != nil {
		return nil, err
	}
	var kind C.bgfx_renderer_type_t
	switch backend {
	case renderapi.Direct3D11:
		kind = C.BGFX_RENDERER_TYPE_DIRECT3D11
	case renderapi.Direct3D12:
		kind = C.BGFX_RENDERER_TYPE_DIRECT3D12
	case renderapi.Metal:
		kind = C.BGFX_RENDERER_TYPE_METAL
	case renderapi.OpenGL:
		kind = C.BGFX_RENDERER_TYPE_OPENGL
	case renderapi.Vulkan:
		kind = C.BGFX_RENDERER_TYPE_VULKAN
	default:
		return nil, fmt.Errorf("unknown bgfx device: %s", backend)
	}
	w, h := window.GetFramebufferSize()
	if runtime.GOOS == "darwin" {
		C.bgfx_render_frame(0)
	}
	// GLFW's X11 window has a non-alpha visual. Requesting an alpha-backed
	// EGL config can make eglCreateWindowSurface reject that native window.
	opaqueX11 := runtime.GOOS == "linux" && !wayland && backend == renderapi.OpenGL
	if !bool(C.gx_start(kind, display, C.uintptr_t(handle), C.bool(wayland), C.bool(vsync), C.uint32_t(w), C.uint32_t(h), C.bool(opaqueX11))) {
		return nil, fmt.Errorf("bgfx could not start %s", backend)
	}
	active := C.bgfx_get_renderer_type()
	name := C.GoString(C.bgfx_get_renderer_name(active))
	if active != kind {
		C.bgfx_shutdown()
		return nil, fmt.Errorf("bgfx selected %s for requested %s", name, backend)
	}
	depthFormat := C.bgfx_texture_format_t(C.BGFX_TEXTURE_FORMAT_D24S8)
	if C.bgfx_get_caps().formats[C.BGFX_TEXTURE_FORMAT_D32F]&C.BGFX_CAPS_FORMAT_TEXTURE_FRAMEBUFFER != 0 {
		depthFormat = C.BGFX_TEXTURE_FORMAT_D32F
		C.gx_resize(display, C.uintptr_t(handle), C.bool(vsync), C.uint32_t(w), C.uint32_t(h), C.bool(opaqueX11), depthFormat)
	}
	d := &Device{name: name, window: window, display: display, handle: handle, vsync: vsync, width: w, height: h, opaqueX11: opaqueX11, depthFormat: depthFormat}
	if !d.initFog() {
		d.Close()
		return nil, fmt.Errorf("bgfx could not create fog uniforms")
	}
	return d, nil
}

func (d *Device) Backend() string { return d.name }
func (d *Device) Close() {
	if d.window != nil {
		d.waterBackground.Close()
		d.waterReflection.Close()
		d.closeFog()
		C.bgfx_shutdown()
		C.gx_capture_reset()
		d.capturePending = false
		d.window = nil
	}
}

// SetVSync changes the swap interval for the next frame on a drawable window.
func (d *Device) SetVSync(enabled bool) {
	if d.vsync != enabled {
		d.vsync = enabled
		d.resetPending = true
	}
}

// BeginFrame clears the backbuffer and prepares an ordered draw view.
func (d *Device) BeginFrame(rgba uint32, reverseDepth bool) bool {
	w, h := d.window.GetFramebufferSize()
	if w <= 0 || h <= 0 || w > 65535 || h > 65535 {
		return false
	}
	if w != d.width || h != d.height || d.resetPending {
		C.gx_resize(d.display, C.uintptr_t(d.handle), C.bool(d.vsync), C.uint32_t(w), C.uint32_t(h), C.bool(d.opaqueX11), d.depthFormat)
		d.width, d.height, d.resetPending = w, h, false
	}
	d.worldTarget = nil
	d.temporalJitter = [2]float32{}
	d.reflectionReady, d.waterTransmission, d.waterCaptureScheduled = false, false, false
	d.fogValues = [8]C.float{}
	C.bgfx_set_view_frame_buffer(C.GX_VIEW_WORLD, C.bgfx_frame_buffer_handle_t{idx: invalidHandle})
	C.bgfx_set_view_frame_buffer(C.GX_VIEW_UI, C.bgfx_frame_buffer_handle_t{idx: invalidHandle})
	C.bgfx_set_view_rect(C.GX_VIEW_WORLD, 0, 0, C.uint16_t(d.width), C.uint16_t(d.height), 0, 1)
	C.bgfx_set_view_rect(C.GX_VIEW_UI, 0, 0, C.uint16_t(d.width), C.uint16_t(d.height), 0, 1)
	d.SetUIResolution(w, h)
	C.bgfx_set_view_mode(C.GX_VIEW_UI, C.BGFX_VIEW_MODE_SEQUENTIAL)
	d.reverseDepth = reverseDepth
	C.bgfx_set_view_clear(C.GX_VIEW_WORLD, C.BGFX_CLEAR_COLOR|C.BGFX_CLEAR_DEPTH, C.uint32_t(rgba), d.clearDepth(), 0)
	C.bgfx_touch(C.GX_VIEW_WORLD)
	return true
}

// SetUIResolution sets the UI layout space without changing physical viewport size.
func (d *Device) SetUIResolution(width, height int) {
	projection := [16]C.float{
		2 / C.float(width), 0, 0, 0,
		0, -2 / C.float(height), 0, 0,
		0, 0, 1, 0,
		-1, 1, 0, 1,
	}
	C.bgfx_set_view_transform(C.GX_VIEW_UI, nil, unsafe.Pointer(&projection[0]))
}

func (d *Device) EndFrame() { d.frame = uint32(C.bgfx_frame(0)) }

func (d *Device) clearDepth() C.float {
	if d.reverseDepth {
		return 0
	}
	return 1
}
