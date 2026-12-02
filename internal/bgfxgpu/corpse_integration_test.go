//go:build integration && gx_bgfx && cgo && (windows || darwin || (linux && !x11 && !wayland))

package bgfxgpu

import (
	"os"
	"runtime"
	"testing"

	img "github.com/Spelunkern/Shaiya-GX/internal/data/image"
	"github.com/Spelunkern/Shaiya-GX/internal/platform"
	"github.com/Spelunkern/Shaiya-GX/internal/render"
	"github.com/Spelunkern/Shaiya-GX/internal/renderapi"
	"github.com/Spelunkern/Shaiya-GX/internal/scene"
)

func TestCorpseFadeRetainsOpaqueDepth(t *testing.T) {
	exe := os.Getenv("GX_BGFX_TEST_EXE")
	if exe == "" {
		t.Skip("requires installed bgfx shaders and a native display")
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	backend, err := renderapi.Load(exe, runtime.GOOS)
	if err != nil {
		t.Fatal(err)
	}
	window, err := platform.Open(platform.Config{Title: "GX corpse depth test", Width: 128, Height: 128, Hidden: true, NoClientAPI: true})
	if err != nil {
		t.Fatal(err)
	}
	defer window.Close()
	device, err := Open(window, backend, false)
	if err != nil {
		t.Fatal(err)
	}
	defer device.Close()
	vs, fs, err := LoadShaders(exe, backend, "mesh")
	if err != nil {
		t.Fatal(err)
	}
	models, err := device.NewStaticModels(vs, fs)
	if err != nil {
		t.Fatal(err)
	}
	defer models.Close()
	mesh, err := device.NewMesh(scene.EffectQuadGeometry(false))
	if err != nil {
		t.Fatal(err)
	}
	defer mesh.Close()
	makeMaterial := func(r, b byte) StaticMaterial {
		tex, err := device.UploadTexture(img.Texture{RGBA: &img.RGBA{W: 1, H: 1, Pix: []byte{r, 0, b, 255}}})
		if err != nil {
			t.Fatal(err)
		}
		return StaticMaterial{Texture: tex, Unlit: true, AlphaRef: -1}
	}
	red, blue := makeMaterial(255, 0), makeMaterial(0, 255)
	defer red.Texture.Close()
	defer blue.Texture.Close()
	near, far := render.Identity(), render.Identity()
	near[14], far[14] = .25, .75
	for _, fade := range []float32{0, .5, 1} {
		if !device.BeginFrame(0x000000ff, true) {
			t.Fatal("empty framebuffer")
		}
		device.SetWorldCamera(render.Identity(), render.Identity())
		red.CorpseFade = fade
		if err := models.Draw(mesh, red, near); err != nil {
			t.Fatal(err)
		}
		if err := models.Draw(mesh, blue, far); err != nil {
			t.Fatal(err)
		}
		w, h := window.GetFramebufferSize()
		capture := device.CaptureReadback()
		if err := capture.Start(w, h); err != nil {
			t.Fatal(err)
		}
		frame, err := capture.Finish()
		if err != nil {
			t.Fatal(err)
		}
		im := frame.Image()
		var survived int
		for y := h/2 - 8; y < h/2+8; y++ {
			for x := w/2 - 8; x < w/2+8; x++ {
				r, g, b, _ := im.At(x, y).RGBA()
				switch {
				case r == 65535 && g == 0 && b == 0:
					survived++
				case r == 0 && g == 0 && b == 65535:
				default:
					t.Fatalf("fade %v blended color at %d,%d: %v %v %v", fade, x, y, r, g, b)
				}
			}
		}
		if survived != int(256*(1-fade)) {
			t.Fatalf("fade %v kept %d red depth-writing pixels", fade, survived)
		}
	}
}
