//go:build !windows

package vulkan

import "errors"

var errNoDirectX = errors.New("DirectX 11 is only available on Windows")

// OpenDirectX11 reports that this platform has no DirectX 11.
func OpenDirectX11() (*Device, error) { return nil, errNoDirectX }

// OpenDirectX11Window reports that this platform has no DirectX 11.
func OpenDirectX11Window(uintptr) (*Window, error) { return nil, errNoDirectX }

func dxDetached(*Frame) {}
