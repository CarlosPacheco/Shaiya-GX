package platform

/*
#cgo LDFLAGS: -framework Cocoa
void gxSetDockIcon(const void *data, unsigned long length);
*/
import "C"

import (
	"os"
	"path/filepath"
	"unsafe"
)

// setDockIcon shows the client's own icon (the largest PNG of the icon folder)
// in the Dock and the app switcher. Must run on the main thread.
func setDockIcon(dir string) {
	for _, name := range []string{"48.png", "32.png", "16.png"} {
		data, err := os.ReadFile(filepath.Join(dir, name))
		if err == nil && len(data) != 0 {
			C.gxSetDockIcon(unsafe.Pointer(&data[0]), C.ulong(len(data)))
			return
		}
	}
}
