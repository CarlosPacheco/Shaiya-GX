//go:build integration && (linux || windows)

package render

import (
	"bytes"
	"image"
	"image/png"
	"os"
	"runtime"
	"testing"

	img "github.com/Spelunkern/Shaiya-GX/internal/data/image"
	"github.com/Spelunkern/Shaiya-GX/internal/platform"
	"github.com/Spelunkern/Shaiya-GX/internal/render/gl"
	"github.com/Spelunkern/Shaiya-GX/internal/render/vulkan"
)

func TestVulkanSpriteParity(t *testing.T) {
	if os.Getenv("GX_VULKAN_TEST") != "1" {
		t.Skip("set GX_VULKAN_TEST=1 to compare Vulkan and the OpenGL reference")
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	const width, height = 128, 96
	window, err := platform.Open(platform.Config{Title: "GX sprite parity", Width: width, Height: height, Hidden: true})
	if err != nil {
		t.Fatal(err)
	}
	defer window.Close()
	if err := Init(false); err != nil {
		t.Fatal(err)
	}
	if fw, fh := window.GetFramebufferSize(); fw != width || fh != height {
		t.Fatalf("unexpected reference framebuffer dimensions %dx%d", fw, fh)
	}
	glSprites, err := NewSprites(2)
	if err != nil {
		t.Fatal(err)
	}
	defer glSprites.Delete()

	d, err := vulkan.Open(os.Getenv("GX_VULKAN_VALIDATION") == "1")
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	frame, err := d.NewFrame(width, height, false)
	if err != nil {
		t.Fatal(err)
	}
	defer frame.Close()
	vkSprites := NewVulkanSprites(2, frame)
	defer vkSprites.Delete()

	tiles := &img.RGBA{W: 2, H: 2, Pix: []byte{
		224, 64, 12, 255, 44, 248, 82, 255,
		64, 34, 188, 255, 240, 196, 120, 255,
	}}
	mask := &img.RGBA{W: 1, H: 1, Pix: []byte{255, 255, 255, 128}}
	mips := img.Texture{DDS: &img.DDS{W: 4, H: 4, Format: img.FormatDXT1, Levels: [][]byte{
		{0x00, 0xf8, 0, 0, 0, 0, 0, 0}, // red base level
		{0xe0, 0x07, 0, 0, 0, 0, 0, 0}, // green mip
		{0x1f, 0x00, 0, 0, 0, 0, 0, 0}, // blue mip
	}}}
	glTiles, glMask := Upload(img.Texture{RGBA: tiles}), Upload(img.Texture{RGBA: mask})
	defer glTiles.Delete()
	defer glMask.Delete()
	glMips := Upload(mips)
	defer glMips.Delete()
	vkTiles, err := UploadVulkanSprite(d, img.Texture{RGBA: tiles})
	if err != nil {
		t.Fatal(err)
	}
	defer vkTiles.Delete()
	vkMask, err := UploadVulkanSprite(d, img.Texture{RGBA: mask})
	if err != nil {
		t.Fatal(err)
	}
	defer vkMask.Delete()
	vkMips, err := UploadVulkanSprite(d, mips)
	if err != nil {
		t.Fatal(err)
	}
	defer vkMips.Delete()

	t.Cleanup(func() { SetUIScale(1) })
	for _, scale := range []float64{1, .5} {
		SetUIScale(scale)
		draw := func(s *Sprites, tiles, mask, mips *Texture) {
			s.Begin(int(width/scale), int(height/scale))
			white := [4]float32{1, 1, 1, 1}
			s.Draw(tiles, 2, 3, 44, 26, 0, 0, 1, 1, white)
			restore := s.ClipRect(6, 12, 48, 18)
			s.Draw(tiles, 4, 10, 44, 26, 0, 0, 1, 1, [4]float32{1, 1, 1, .5})
			restore()
			s.DrawCircle(tiles, 30, 30, 44, 0, 0, 1, 1, white)
			s.DrawRotated(tiles, 32, 22, 16, 16, .6, 0, 0, 1, 1, white)
			s.DrawGrayscale(tiles, 54, 4, 28, 26, 0, 0, 1, 1, white)
			s.DrawMasked(tiles, mask, 8, 10)
			s.DrawPortrait(tiles, 76, 2, 48, 48)
			s.DrawFlat(mask, 16, 74, 48, 4, [4]float32{.2, .8, .5, .7})
			s.DrawCooldown(tiles, 72, 48, 36, .7, [4]float32{.6, .6, .6, .95})
			s.Draw(mips, 122, 82, 1, 1, 0, 0, 1, 1, white)
			s.End()
		}
		gl.Viewport(0, 0, width, height)
		gl.ClearColor(0, 0, 0, 1)
		gl.Clear(gl.COLOR_BUFFER_BIT)
		restoreAlpha := KeepSceneAlphaOpaque()
		draw(glSprites, glTiles, glMask, glMips)
		restoreAlpha()
		var buf bytes.Buffer
		if err := CapturePNG(&buf, width, height); err != nil {
			t.Fatal(err)
		}
		want, err := png.Decode(&buf)
		if err != nil {
			t.Fatal(err)
		}
		frame.Reset()
		draw(vkSprites, vkTiles, vkMask, vkMips)
		if scale == .5 {
			// Unicode cache eviction can close textures after a batch is queued.
			vkTiles.Delete()
		}
		got, err := frame.Capture([4]float32{0, 0, 0, 1})
		if err != nil {
			t.Fatal(err)
		}
		compareFrames(t, scale, want, got, 0, 0)
	}
}

func compareFrames(t *testing.T, scale float64, want image.Image, got *image.NRGBA, allowedPixels, allowedDelta int) {
	t.Helper()
	different, maxDelta := 0, 0
	for y := range got.Rect.Dy() {
		for x := range got.Rect.Dx() {
			r, g, b, a := want.At(x, y).RGBA()
			expect := [4]int{int(r >> 8), int(g >> 8), int(b >> 8), int(a >> 8)}
			pixel := got.NRGBAAt(x, y)
			actual := [4]int{int(pixel.R), int(pixel.G), int(pixel.B), int(pixel.A)}
			largest := 0
			for i, value := range actual {
				largest = max(largest, value-expect[i], expect[i]-value)
			}
			if largest != 0 {
				different++
				if largest > maxDelta {
					t.Logf("scale %.2f delta %d at (%d,%d) GL=%v Vulkan=%v", scale, largest, x, y, expect, actual)
				}
				maxDelta = max(maxDelta, largest)
			}
		}
	}
	if different > allowedPixels || maxDelta > allowedDelta {
		t.Fatalf("scale %.2f differs at %d pixels with max delta %d, allowed %d pixels and delta %d",
			scale, different, maxDelta, allowedPixels, allowedDelta)
	}
	t.Logf("scale %.2f differs at %d/%d pixels (max delta %d)", scale, different, got.Rect.Dx()*got.Rect.Dy(), maxDelta)
}
