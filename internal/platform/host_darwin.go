package platform

import (
	"strings"

	"golang.org/x/sys/unix"
)

// OSVersion is the macOS version, for example "14.5".
func OSVersion() string {
	v, err := unix.Sysctl("kern.osproductversion")
	if err != nil {
		return "unknown"
	}
	return strings.TrimSpace(v)
}

// OSName is shown beside the OS icon.
func OSName() string {
	if v := OSVersion(); v != "unknown" {
		return "macOS " + v
	}
	return "macOS"
}

// CPUModel is the processor's brand string ("Apple M2 Pro", "Intel(R) Core(TM) ...").
func CPUModel() string {
	if v, err := unix.Sysctl("machdep.cpu.brand_string"); err == nil && strings.TrimSpace(v) != "" {
		return strings.TrimSpace(v)
	}
	if v, err := unix.Sysctl("hw.model"); err == nil {
		return strings.TrimSpace(v)
	}
	return "unknown"
}
