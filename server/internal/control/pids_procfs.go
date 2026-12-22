//go:build !darwin && !freebsd

package control

import (
	"os"
	"path/filepath"
	"strconv"
)

func unixPIDs(want string) []int {
	entries, _ := os.ReadDir("/proc")
	var found []int
	for _, entry := range entries {
		pid, err := strconv.Atoi(entry.Name())
		if err != nil {
			continue
		}
		// A rebuild replaces the file under a running server, whose exe link
		// then reads "<path> (deleted)"; it is still this checkout's server.
		if target, err := os.Readlink(filepath.Join("/proc", entry.Name(), "exe")); err == nil &&
			(target == want || target == want+" (deleted)") {
			found = append(found, pid)
		}
	}
	return found
}
