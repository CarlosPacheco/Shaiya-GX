//go:build gx_bgfx && cgo

package bgfxgpu

import (
	"unsafe"

	"github.com/Spelunkern/Shaiya-GX/internal/platform"
)

func windowSurface(w *platform.Window) (unsafe.Pointer, uintptr, bool, error) {
	return nil, uintptr(unsafe.Pointer(w.GetWin32Window())), false, nil
}
