// Package icon loads optional window icons from loose client data.
package icon

import (
	"image"
	"image/png"
	"os"
	"path/filepath"
)

// Images returns the available icon sizes, smallest first.
func Images(directory string) []image.Image {
	var images []image.Image
	for _, name := range []string{"16.png", "32.png", "48.png"} {
		file, err := os.Open(filepath.Join(directory, name))
		if err != nil {
			continue
		}
		img, err := png.Decode(file)
		file.Close()
		if err == nil {
			images = append(images, img)
		}
	}
	return images
}
