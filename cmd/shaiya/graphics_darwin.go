package main

import (
	"errors"

	"github.com/Spelunkern/Shaiya-GX/internal/app"
	"github.com/Spelunkern/Shaiya-GX/internal/platform"
)

// macOS has no Vulkan driver and no native map embedding: the client runs
// OpenGL 3.3 only.
var errNoVulkan = errors.New("Vulkan is not available on macOS")

func checkVulkanGraphics(bool) error { return errNoVulkan }

func runVulkanScreenshot(string, app.Config, int, int, string, string, bool) error {
	return errNoVulkan
}

func openVulkanClient(platform.Config, *app.Config, bool, bool) (*platform.Window, clientGraphics, error) {
	return nil, nil, errNoVulkan
}

func runMapPreview(string, string, string, int, int, bool, bool, uintptr) error {
	return errors.New("the map preview is not available on macOS")
}
