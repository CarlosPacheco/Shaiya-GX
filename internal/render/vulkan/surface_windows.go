package vulkan

import (
	"fmt"
	"unsafe"

	vk "github.com/bbredesen/go-vk"
	"github.com/go-gl/glfw/v3.4/glfw"
	"golang.org/x/sys/windows"
)

func windowSurface(w *glfw.Window) (surfaceFactory, error) {
	var module windows.Handle
	if err := windows.GetModuleHandleEx(windows.GET_MODULE_HANDLE_EX_FLAG_UNCHANGED_REFCOUNT, nil, &module); err != nil {
		return surfaceFactory{}, fmt.Errorf("get executable module for Vulkan surface: %w", err)
	}
	info := vk.Win32SurfaceCreateInfoKHR{
		Hinstance: module,
		Hwnd:      windows.HWND(uintptr(unsafe.Pointer(w.GetWin32Window()))),
	}
	return surfaceFactory{
		extensions: []string{vk.KHR_SURFACE_EXTENSION_NAME, vk.KHR_WIN32_SURFACE_EXTENSION_NAME},
		create: func(instance vk.Instance) (vk.SurfaceKHR, error) {
			return vk.CreateWin32SurfaceKHR(instance, &info, nil)
		},
	}, nil
}
