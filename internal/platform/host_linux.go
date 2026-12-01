package platform

import (
	"os"
	"strings"

	"golang.org/x/sys/unix"
)

func OSVersion() string {
	var info unix.Utsname
	if unix.Uname(&info) == nil {
		return "Linux " + unix.ByteSliceToString(info.Release[:])
	}
	return "Linux"
}

func CPUModel() string {
	data, err := os.ReadFile("/proc/cpuinfo")
	if err != nil {
		return "unknown"
	}
	for _, line := range strings.Split(string(data), "\n") {
		key, value, ok := strings.Cut(line, ":")
		if !ok {
			continue
		}
		switch strings.TrimSpace(key) {
		case "model name", "Hardware":
			if model := strings.TrimSpace(value); model != "" {
				return model
			}
		}
	}
	return "unknown"
}

// OSName is the distribution name shown in the performance overlay.
func OSName() string {
	for _, path := range []string{"/etc/os-release", "/usr/lib/os-release"} {
		data, err := os.ReadFile(path)
		if err != nil {
			continue
		}
		fields := map[string]string{}
		for _, line := range strings.Split(string(data), "\n") {
			if key, value, ok := strings.Cut(line, "="); ok {
				fields[key] = strings.Trim(strings.TrimSpace(value), `"'`)
			}
		}
		for _, key := range []string{"PRETTY_NAME", "NAME"} {
			if fields[key] != "" {
				return fields[key]
			}
		}
	}
	return "Linux"
}
