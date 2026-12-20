package control

import (
	"bytes"
	"path/filepath"

	"golang.org/x/sys/unix"
)

func unixPIDs(want string) []int {
	processes, err := unix.SysctlKinfoProcSlice("kern.proc.all")
	if err != nil {
		return nil
	}
	var found []int
	for _, process := range processes {
		pid := int(process.Proc.P_pid)
		if pid <= 0 || unix.ByteSliceToString(process.Proc.P_comm[:]) != filepath.Base(want) {
			continue
		}
		data, err := unix.SysctlRaw("kern.procargs2", pid)
		// The native argument count precedes the NUL-terminated executable
		// path. The subsequent argv strings are supplied by the process.
		if err != nil || len(data) <= 4 {
			continue
		}
		path, _, ok := bytes.Cut(data[4:], []byte{0})
		if !ok {
			continue
		}
		actual := string(path)
		if resolved, err := filepath.EvalSymlinks(actual); err == nil {
			actual = resolved
		}
		if actual == want {
			found = append(found, pid)
		}
	}
	return found
}
