package platform

import (
	"strings"

	"golang.org/x/sys/unix"
)

func OSVersion() string { return OSName() }

// OSName is the macOS product version shown in the performance overlay.
func OSName() string {
	if version, err := unix.Sysctl("kern.osproductversion"); err == nil && strings.TrimSpace(version) != "" {
		return "macOS " + strings.TrimSpace(version)
	}
	return "macOS"
}

func CPUModel() string {
	if model, err := unix.Sysctl("machdep.cpu.brand_string"); err == nil && strings.TrimSpace(model) != "" {
		return strings.TrimSpace(model)
	}
	return "unknown"
}
