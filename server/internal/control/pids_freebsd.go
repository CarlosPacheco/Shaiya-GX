package control

import (
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

var freeBSDProcessLine = regexp.MustCompile(`^\s*(\d+)\s+\S+\s+\S+\s+(.*)$`)

// procstat reports the executable path without requiring a procfs mount.
func unixPIDs(want string) []int {
	output, err := exec.Command("/usr/bin/procstat", "-b", "-a").Output()
	if err != nil {
		return nil
	}
	var found []int
	for _, line := range strings.Split(string(output), "\n") {
		fields := freeBSDProcessLine.FindStringSubmatch(line)
		if len(fields) != 3 {
			continue
		}
		path := fields[2]
		if resolved, err := filepath.EvalSymlinks(path); err == nil {
			path = resolved
		}
		if path != want {
			continue
		}
		if pid, err := strconv.Atoi(fields[1]); err == nil {
			found = append(found, pid)
		}
	}
	return found
}
