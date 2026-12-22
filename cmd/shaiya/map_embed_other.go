//go:build !windows && (!(linux || freebsd || netbsd || openbsd) || (wayland && !x11)) && !darwin

package main

import (
	"fmt"
	"github.com/Spelunkern/Shaiya-GX/internal/platform"
)

func prepareMapEmbedding() {}

func mapWindowID(*platform.Window) uintptr { return 0 }

func embeddedCameraInput(w *platform.Window) func() cameraState { return glfwCameraInput(w) }

func attachMapParent(*platform.Window, uintptr) (func(), error) {
	return nil, fmt.Errorf("native X11 map parenting is unavailable")
}
