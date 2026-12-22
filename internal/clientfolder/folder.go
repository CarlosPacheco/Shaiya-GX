// Package clientfolder finds the folder that holds the client's loose data,
// configuration and screenshots.
package clientfolder

import (
	"os"
	"path/filepath"
	"strings"
)

// Executable is the folder of the running executable. Inside a macOS app
// bundle (Name.app/Contents/MacOS) it is the folder that holds the bundle, so
// that the data folder sits beside the app as it does beside the other builds.
func Executable() (string, error) {
	exe, err := os.Executable()
	if err != nil {
		return "", err
	}
	if resolved, err := filepath.EvalSymlinks(exe); err == nil {
		exe = resolved
	}
	return Resolve(filepath.Dir(exe)), nil
}

// Resolve maps a bundle's executable folder to the folder holding the bundle.
func Resolve(dir string) string {
	macos := filepath.Base(dir) == "MacOS"
	contents := filepath.Dir(dir)
	bundle := filepath.Dir(contents)
	if macos && filepath.Base(contents) == "Contents" && strings.HasSuffix(bundle, ".app") {
		return filepath.Dir(bundle)
	}
	return dir
}
