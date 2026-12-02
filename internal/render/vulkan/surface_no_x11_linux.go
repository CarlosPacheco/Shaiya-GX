//go:build wayland && !x11

package vulkan

import (
	"errors"

	"github.com/go-gl/glfw/v3.4/glfw"
)

func x11Surface(*glfw.Window) (surfaceFactory, error) {
	return surfaceFactory{}, errors.New("GLFW was built without X11")
}
