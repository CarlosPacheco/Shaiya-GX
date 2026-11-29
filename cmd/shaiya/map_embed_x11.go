//go:build (linux || freebsd || netbsd || openbsd) && ((!x11 && !wayland) || x11)

package main

import (
	"github.com/Spelunkern/Shaiya-GX/internal/platform"
	"github.com/go-gl/glfw/v3.4/glfw"
)

func prepareMapEmbedding() {
	glfw.InitHint(glfw.PlatformHint, int(glfw.PlatformX11))
}

func mapWindowID(w *platform.Window) uintptr {
	return uintptr(w.GetX11Window())
}
