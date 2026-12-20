package main

import (
	"image"
	"image/png"
	"os"
)

func saveCapturePNG(output string, image image.Image) error {
	f, err := os.Create(output)
	if err != nil {
		return err
	}
	if err := png.Encode(f, image); err != nil {
		f.Close()
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	return nil
}
