//go:build integration && (linux || windows)

package app

import (
	"bytes"
	"image"
	"image/png"
	"os"
	"runtime"
	"testing"

	"github.com/Spelunkern/Shaiya-GX/internal/data/archive"
	img "github.com/Spelunkern/Shaiya-GX/internal/data/image"
	"github.com/Spelunkern/Shaiya-GX/internal/platform"
	"github.com/Spelunkern/Shaiya-GX/internal/render"
	"github.com/Spelunkern/Shaiya-GX/internal/render/gl"
	"github.com/Spelunkern/Shaiya-GX/internal/render/vulkan"
	"github.com/Spelunkern/Shaiya-GX/internal/scene"
	"github.com/Spelunkern/Shaiya-GX/internal/ui"
)

func TestVulkanLoginFormPixelParity(t *testing.T) {
	data := os.Getenv("SHAIYA_DATA")
	if os.Getenv("GX_VULKAN_TEST") != "1" || data == "" {
		t.Skip("requires GX_VULKAN_TEST=1 and SHAIYA_DATA for the original login assets")
	}
	arc, err := archive.OpenDirectory(data)
	if err != nil {
		t.Fatal(err)
	}
	defer arc.Close()

	const width, height = 1024, 768
	draw := func(sprites *render.Sprites, upload render.TextureUploader) {
		t.Helper()
		a := &App{arc: arc, uploadUI: upload, assets: scene.NewAssets(arc), cache: make(map[string]*render.Texture)}
		t.Cleanup(func() {
			for _, texture := range a.cache {
				texture.Delete()
			}
		})
		fonts, err := ui.LoadFontSource(arc.ReadFile)
		if err != nil {
			t.Fatal(err)
		}
		font, err := fonts.LoadWithUpload(13, a.uploadInterfaceTexture)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(font.Delete)
		login, err := ui.NewLogin(a)
		if err != nil {
			t.Fatal(err)
		}
		if a.missingInterfaces != 0 {
			t.Fatal("login assets are incomplete")
		}
		login.ID.Text, login.Password.Text = "Capture", "fixture"
		login.Message = "Español / Привет"
		login.SaveID.Checked = true
		login.Update(&platform.Input{}, width, height, .75)
		sprites.Begin(width, height)
		login.Draw(sprites, font, width, height)
		sprites.End()
	}

	runtime.LockOSThread()
	t.Cleanup(runtime.UnlockOSThread)
	window, err := platform.Open(platform.Config{Title: "GX login parity", Width: width, Height: height, Hidden: true})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(window.Close)
	if err := render.Init(false); err != nil {
		t.Fatal(err)
	}
	if w, h := window.GetFramebufferSize(); w != width || h != height {
		t.Fatalf("unexpected OpenGL framebuffer %dx%d", w, h)
	}
	glSprites, err := render.NewSprites(2048)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(glSprites.Delete)
	gl.Viewport(0, 0, width, height)
	gl.ClearColor(0, 0, 0, 1)
	gl.Clear(gl.COLOR_BUFFER_BIT)
	restore := render.KeepSceneAlphaOpaque()
	draw(glSprites, nil)
	restore()
	var glImage bytes.Buffer
	if err := render.CapturePNG(&glImage, width, height); err != nil {
		t.Fatal(err)
	}
	want, err := png.Decode(&glImage)
	if err != nil {
		t.Fatal(err)
	}

	d, err := vulkan.Open(os.Getenv("GX_VULKAN_VALIDATION") == "1")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(d.Close)
	frame, err := d.NewFrame(width, height, false)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(frame.Close)
	vkSprites := render.NewVulkanSprites(2048, frame)
	t.Cleanup(vkSprites.Delete)
	draw(vkSprites, func(source img.Texture) (*render.Texture, error) {
		return render.UploadVulkanSprite(d, source)
	})
	got, err := frame.Capture([4]float32{0, 0, 0, 1})
	if err != nil {
		t.Fatal(err)
	}
	compareLoginFrames(t, want, got)
}

func compareLoginFrames(t *testing.T, reference image.Image, candidate *image.NRGBA) {
	t.Helper()
	different, largest := 0, 0
	for y := range candidate.Rect.Dy() {
		for x := range candidate.Rect.Dx() {
			rr, rg, rb, _ := reference.At(x, y).RGBA()
			got := candidate.NRGBAAt(x, y)
			r, g, b := int(rr>>8)-int(got.R), int(rg>>8)-int(got.G), int(rb>>8)-int(got.B)
			if delta := max(r, -r, g, -g, b, -b); delta != 0 {
				different++
				largest = max(largest, delta)
			}
		}
	}
	t.Logf("login form differences: %d pixels, maximum channel delta %d/255", different, largest)
	if different != 0 {
		t.Fatal("login form diverged from the OpenGL reference")
	}
}
