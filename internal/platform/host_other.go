//go:build !linux && !windows && !darwin

package platform

import "runtime"

func OSVersion() string { return runtime.GOOS }
func CPUModel() string  { return "unknown" }
func OSName() string    { return runtime.GOOS }
