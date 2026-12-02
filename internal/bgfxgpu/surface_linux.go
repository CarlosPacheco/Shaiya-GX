//go:build gx_bgfx && cgo && !x11 && !wayland

package bgfxgpu

import (
	"fmt"
	"unsafe"

	"github.com/Spelunkern/Shaiya-GX/internal/platform"
	"github.com/go-gl/glfw/v3.4/glfw"
)

func windowSurface(w *platform.Window) (unsafe.Pointer, uintptr, bool, error) {
	switch glfw.GetPlatform() {
	case glfw.PlatformX11:
		return unsafe.Pointer(glfw.GetX11Display()), uintptr(w.GetX11Window()), false, nil
	case glfw.PlatformWayland:
		return unsafe.Pointer(glfw.GetWaylandDisplay()), uintptr(unsafe.Pointer(w.GetWaylandWindow())), true, nil
	default:
		return nil, 0, false, fmt.Errorf("bgfx requires X11 or Wayland on Linux")
	}
}
