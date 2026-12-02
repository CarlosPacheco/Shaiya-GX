package vulkan

import (
	"fmt"

	vk "github.com/bbredesen/go-vk"
	"github.com/go-gl/glfw/v3.4/glfw"
)

func windowSurface(w *glfw.Window) (surfaceFactory, error) {
	switch glfw.GetPlatform() {
	case glfw.PlatformX11:
		return x11Surface(w)
	case glfw.PlatformWayland:
		return waylandSurface(w)
	default:
		return surfaceFactory{}, fmt.Errorf("unsupported GLFW platform for Vulkan presentation: %d", glfw.GetPlatform())
	}
}

func surfaceExtensions(platformExtension string) []string {
	return []string{vk.KHR_SURFACE_EXTENSION_NAME, platformExtension}
}
