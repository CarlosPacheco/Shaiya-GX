//go:build wayland || !x11

package vulkan

import (
	"unsafe"

	vk "github.com/bbredesen/go-vk"
	"github.com/go-gl/glfw/v3.4/glfw"
)

func waylandSurface(w *glfw.Window) (surfaceFactory, error) {
	info := vk.WaylandSurfaceCreateInfoKHR{
		Display: (*uint32)(unsafe.Pointer(glfw.GetWaylandDisplay())),
		Surface: (*uint32)(unsafe.Pointer(w.GetWaylandWindow())),
	}
	return surfaceFactory{
		extensions: surfaceExtensions(vk.KHR_WAYLAND_SURFACE_EXTENSION_NAME),
		create: func(instance vk.Instance) (vk.SurfaceKHR, error) {
			return vk.CreateWaylandSurfaceKHR(instance, &info, nil)
		},
	}, nil
}
