//go:build (linux || freebsd || netbsd || openbsd) && ((!x11 && !wayland) || x11)

package main

// #cgo LDFLAGS: -lX11
// #include <X11/Xlib.h>
// #include <X11/keysym.h>
import "C"

import (
	"fmt"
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
	var codes [14]C.KeyCode
	for i, symbol := range [...]C.KeySym{C.XK_w, C.XK_s, C.XK_d, C.XK_a, C.XK_e, C.XK_q, C.XK_Home, C.XK_Control_L, C.XK_Control_R, C.XK_1, C.XK_2, C.XK_3, C.XK_4, C.XK_Escape} {
		codes[i] = C.XKeysymToKeycode(display, symbol)
	}
	var buttonsDown bool
	return func() cameraState {
		var root, child C.Window
		var rx, ry, x, y C.int
		var buttons C.uint
		if C.XQueryPointer(display, window, &root, &child, &rx, &ry, &x, &y, &buttons) == 0 {
			buttonsDown = false
			return cameraState{}
		}
		down := buttons&(C.Button1Mask|C.Button3Mask) != 0
		pressedInside := down && !buttonsDown
		buttonsDown = down
		width, height := w.GetSize()
		if x < 0 || y < 0 || int(x) >= width || int(y) >= height {
			return cameraState{}
		}
		var focus C.Window
		var revert C.int
		C.XGetInputFocus(display, &focus, &revert)
		hovered := w.GetAttrib(glfw.Hovered) == glfw.True
		if !hovered && focus != window {
			return cameraState{}
		}
		if pressedInside && hovered && focus != window {
			// Give keyboard input to the native child when the user clicks
			// it, so the Qt combo previously used cannot consume WASD.
			C.XSetInputFocus(display, window, C.RevertToParent, C.CurrentTime)
			C.XFlush(display)
		}
		var held [32]C.char
		C.XQueryKeymap(display, &held[0])
		pressed := func(code C.KeyCode) bool {
			return code != 0 && byte(held[code/8])&(1<<(code%8)) != 0
		}
		state := cameraState{inside: true, x: float64(x), y: float64(y),
			look: buttons&C.Button3Mask != 0, pick: buttons&C.Button1Mask != 0}
		state.cancel = pressed(codes[13])
		if !pressed(codes[7]) && !pressed(codes[8]) {
			for i, code := range codes[9:13] {
				if pressed(code) {
					state.placement |= 1 << i
				}
			}
			for i, code := range codes[:7] {
				if pressed(code) {
					state.keys |= 1 << i
				}
			}
		}
		return state
	}
}

func attachMapParent(w *platform.Window, parentID uintptr) (func(), error) {
	display := (*C.Display)(unsafe.Pointer(glfw.GetX11Display()))
	parent, child := C.Window(parentID), C.Window(w.GetX11Window())
	var previousWidth, previousHeight C.uint
	fit := func() {
		var root C.Window
		var x, y C.int
		var width, height, border, depth C.uint
		if C.XGetGeometry(display, parent, &root, &x, &y, &width, &height, &border, &depth) == 0 {
			return
		}
		if width != previousWidth || height != previousHeight {
			C.XMoveResizeWindow(display, child, 0, 0, width, height)
			C.XFlush(display)
			previousWidth, previousHeight = width, height
		}
	}
	// A hidden GLFW window has no WM frame. Reparent it before mapping so
	// desktop decorations and desktop coordinates never enter the child.
	C.XReparentWindow(display, child, parent, 0, 0)
	fit()
	if previousWidth == 0 || previousHeight == 0 {
		return nil, fmt.Errorf("GX Studio viewport parent %#x is unavailable", parentID)
	}
	C.XMapWindow(display, child)
	C.XFlush(display)
	return fit, nil
}
