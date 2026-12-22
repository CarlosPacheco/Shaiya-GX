package platform

import (
	"golang.org/x/sys/unix"
)

// ResidentBytes is the process's resident memory. macOS reports the peak
// through getrusage (in bytes), which is the figure available without cgo.
func ResidentBytes() (uint64, error) {
	var usage unix.Rusage
	if err := unix.Getrusage(unix.RUSAGE_SELF, &usage); err != nil {
		return 0, err
	}
	return uint64(usage.Maxrss), nil
}

func TotalMemoryBytes() (uint64, error) { return unix.SysctlUint64("hw.memsize") }
