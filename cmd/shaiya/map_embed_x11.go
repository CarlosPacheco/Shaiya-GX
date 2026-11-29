//go:build (linux || freebsd || netbsd || openbsd) && ((!x11 && !wayland) || x11)

package main

// #cgo LDFLAGS: -lX11
// #include <X11/Xlib.h>
// #include <X11/keysym.h>
import "C"

import (
	"unsafe"

	"github.com/Spelunkern/Shaiya-GX/internal/platform"
	"github.com/go-gl/glfw/v3.4/glfw"
)

func prepareMapEmbedding() {
	glfw.InitHint(glfw.PlatformHint, int(glfw.PlatformX11))
}

func mapWindowID(w *platform.Window) uintptr {
	return uintptr(w.GetX11Window())
}

// XWayland may keep keyboard focus on the Qt parent of the foreign window.
// Query physical input only while the pointer is over the actual GX child.
func embeddedCameraInput(w *platform.Window) func() cameraState {
	display := (*C.Display)(unsafe.Pointer(glfw.GetX11Display()))
	window := C.Window(w.GetX11Window())
	var codes [9]C.KeyCode
	for i, symbol := range [...]C.KeySym{C.XK_w, C.XK_s, C.XK_d, C.XK_a, C.XK_e, C.XK_q, C.XK_Home, C.XK_Control_L, C.XK_Control_R} {
		codes[i] = C.XKeysymToKeycode(display, symbol)
	}
	return func() cameraState {
		if w.GetAttrib(glfw.Hovered) != glfw.True {
			return cameraState{}
		}
		var root, child C.Window
		var rx, ry, x, y C.int
		var buttons C.uint
		if C.XQueryPointer(display, window, &root, &child, &rx, &ry, &x, &y, &buttons) == 0 {
			return cameraState{}
		}
		var held [32]C.char
		C.XQueryKeymap(display, &held[0])
		pressed := func(code C.KeyCode) bool {
			return code != 0 && byte(held[code/8])&(1<<(code%8)) != 0
		}
		state := cameraState{x: float64(x), y: float64(y),
			look: buttons&C.Button3Mask != 0, pick: buttons&C.Button1Mask != 0}
		if !pressed(codes[7]) && !pressed(codes[8]) {
			for i, code := range codes[:7] {
				if pressed(code) {
					state.keys |= 1 << i
				}
			}
		}
		return state
	}
}
