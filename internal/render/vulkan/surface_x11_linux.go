//go:build x11 || !wayland

package vulkan

import (
	"unsafe"

	vk "github.com/bbredesen/go-vk"
	"github.com/go-gl/glfw/v3.4/glfw"
)

func x11Surface(w *glfw.Window) (surfaceFactory, error) {
	info := vk.XlibSurfaceCreateInfoKHR{
		Dpy: (*uint32)(unsafe.Pointer(glfw.GetX11Display())), Window: uint32(w.GetX11Window()),
	}
	return surfaceFactory{
		extensions: surfaceExtensions(vk.KHR_XLIB_SURFACE_EXTENSION_NAME),
		create: func(instance vk.Instance) (vk.SurfaceKHR, error) {
			return vk.CreateXlibSurfaceKHR(instance, &info, nil)
		},
	}, nil
}
