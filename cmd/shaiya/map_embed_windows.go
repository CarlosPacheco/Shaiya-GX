package main

import (
	"fmt"
	"syscall"
	"unsafe"

	"github.com/Spelunkern/Shaiya-GX/internal/platform"
	"github.com/go-gl/glfw/v3.4/glfw"
)

func prepareMapEmbedding() {}

func mapWindowID(w *platform.Window) uintptr {
	return uintptr(unsafe.Pointer(w.GetWin32Window()))
}

func embeddedCameraInput(w *platform.Window) func() cameraState {
	getKeyState := syscall.NewLazyDLL("user32.dll").NewProc("GetAsyncKeyState")
	pressed := func(code uintptr) bool {
		state, _, _ := getKeyState.Call(code)
		return state&0x8000 != 0
	}
	return func() cameraState {
		if w.GetAttrib(glfw.Hovered) != glfw.True {
			return cameraState{}
		}
		x, y := w.GetCursorPos()
		state := cameraState{inside: true, x: x, y: y, look: pressed(0x02), pick: pressed(0x01), cancel: pressed(0x1b)}
		if !pressed(0x11) {
			for i := range 4 {
				if pressed(uintptr('1' + i)) {
					state.placement |= 1 << i
				}
			}
			for i, code := range [...]uintptr{'W', 'S', 'D', 'A', 'E', 'Q', 0x24} {
				if pressed(code) {
					state.keys |= 1 << i
				}
			}
		}
		return state
	}
}

func attachMapParent(*platform.Window, uintptr) (func(), error) {
	return nil, fmt.Errorf("native X11 map parenting is unavailable")
}
