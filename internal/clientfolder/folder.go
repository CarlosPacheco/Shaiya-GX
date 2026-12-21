// Package clientfolder finds the folder that holds the client's loose data,
// configuration and screenshots.
package clientfolder

import (
	"os"
	"path/filepath"
)

// Executable is the folder of the running executable.
func Executable() (string, error) {
	exe, err := os.Executable()
	if err != nil {
		return "", err
	}
	if resolved, err := filepath.EvalSymlinks(exe); err == nil {
		exe = resolved
	}
	return filepath.Dir(exe), nil
}
