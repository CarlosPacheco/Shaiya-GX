//go:build !darwin

package main

import (
	"fmt"
	"image/color"
	"log"

	img "github.com/Spelunkern/Shaiya-GX/internal/data/image"
	"github.com/Spelunkern/Shaiya-GX/internal/render"
	"github.com/Spelunkern/Shaiya-GX/internal/render/vulkan"
)

func checkVulkanGraphics(validation bool) error {
	device, err := vulkan.Open(validation)
	if err != nil {
		return err
	}
	defer device.Close()
	const w, h = 128, 128
	frame, err := device.NewFrame(w, h, false)
	if err != nil {
		return err
	}
	defer frame.Close()
	texture, err := render.UploadVulkanSprite(device, img.Texture{RGBA: &img.RGBA{W: 1, H: 1, Pix: []byte{255, 0, 0, 255}}})
	if err != nil {
		return err
	}
	defer texture.Delete()
	sprites := render.NewVulkanSprites(1, frame)
	sprites.Begin(w, h)
	sprites.DrawImage(texture, w/2, h/2)
	sprites.DrawImage(texture, w/2+1, h/2)
	sprites.End()
	image, err := frame.Capture([4]float32{0, 0, 0, 1})
	if err != nil {
		return err
	}
	for x := w / 2; x <= w/2+1; x++ {
		if pixel := image.NRGBAAt(x, h/2); pixel != (color.NRGBA{R: 255, A: 255}) {
			return fmt.Errorf("Vulkan graphics check: expected opaque red pixel at (%d,%d), got %v", x, h/2, pixel)
		}
	}
	log.Printf("Vulkan 1.3 sprite startup check passed (GPU=%q framebuffer=%dx%d)", device.Name(), w, h)
	return nil
}
