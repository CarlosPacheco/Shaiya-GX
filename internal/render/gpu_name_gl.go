package render

import "github.com/go-gl/glfw/v3.4/glfw"

// GPUName reports the OpenGL renderer and vendor strings.
func GPUName() (string, string) { return gpuRenderer, gpuVendor }

// InitWithOptions loads entry points and selects paths for the current context.
func InitWithOptions(options InitOptions) error {
	return initDevice(options, glfw.GetProcAddress)
}
