package main

import (
	"unsafe"

	"github.com/Spelunkern/Shaiya-GX/internal/platform"
)

func prepareMapEmbedding() {}

func mapWindowID(w *platform.Window) uintptr {
	return uintptr(unsafe.Pointer(w.GetWin32Window()))
}
