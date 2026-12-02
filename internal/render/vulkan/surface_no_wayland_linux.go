//go:build x11 && !wayland

package vulkan

import (
	"errors"

	"github.com/go-gl/glfw/v3.4/glfw"
)

func waylandSurface(*glfw.Window) (surfaceFactory, error) {
	return surfaceFactory{}, errors.New("GLFW was built without Wayland")
}
