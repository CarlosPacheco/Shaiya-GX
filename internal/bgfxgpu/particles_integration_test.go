//go:build integration && gx_bgfx && cgo && (windows || darwin || (linux && !x11 && !wayland))

package bgfxgpu

import (
	"bytes"
	"os"
	"runtime"
	"testing"

	img "github.com/Spelunkern/Shaiya-GX/internal/data/image"
	"github.com/Spelunkern/Shaiya-GX/internal/platform"
	"github.com/Spelunkern/Shaiya-GX/internal/render"
	"github.com/Spelunkern/Shaiya-GX/internal/renderapi"
	"github.com/Spelunkern/Shaiya-GX/internal/scene"
)

func TestParticleBatchPreservesAlphaOrder(t *testing.T) {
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
	window, err := platform.Open(platform.Config{Title: "GX particle batch test", Width: 128, Height: 128, Hidden: true, NoClientAPI: true})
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
	pass, err := device.NewStaticModels(vs, fs)
	if err != nil {
		t.Fatal(err)
	}
	defer pass.Close()
	vs, fs, err = LoadShaders(exe, backend, "particles")
	if err != nil {
		t.Fatal(err)
	}
	batch, err := device.NewParticleBatches(vs, fs)
	if err != nil {
		t.Fatal(err)
	}
	defer batch.Close()
	mesh, err := device.NewMesh(scene.EffectQuadGeometry(false))
	if err != nil {
		t.Fatal(err)
	}
	defer mesh.Close()
	texture, err := device.UploadTexture(img.Texture{RGBA: &img.RGBA{W: 1, H: 1, Pix: []byte{255, 255, 255, 255}}})
	if err != nil {
		t.Fatal(err)
	}
	defer texture.Close()
	material := StaticMaterial{Texture: texture, Unlit: true, AlphaRef: -1}
	a, b := render.Identity(), render.Identity()
	a[12], b[12] = -.25, .25
	a[14], b[14] = .5, .5
	instances := []particleInstance{{a, [4]float32{1, 0, 0, .5}}, {b, [4]float32{0, 1, 0, .5}}}
	draw := func(batched bool) []byte {
		t.Helper()
		if !device.BeginFrame(0x000000ff, true) {
			t.Fatal("empty framebuffer")
		}
		device.SetWorldCamera(render.Identity(), render.Identity())
		// EFT draws preserve their authored tint even beyond the fog end.
		device.SetWorldFog(render.V3{0, 0, 1}, .1, .3)
		if batched {
			if err := batch.draw(pass, mesh, material, 4, 5, instances); err != nil {
				t.Fatal(err)
			}
		} else {
			for i := range instances {
				if err := batch.draw(pass, mesh, material, 4, 5, instances[i:i+1]); err != nil {
					t.Fatal(err)
				}
			}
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
		r, g, blue, _ := im.At(w/2, h/2).RGBA()
		if r == 0 || g <= r || blue != 0 {
			t.Fatalf("expected overlapping red then green, got (%d,%d,%d)", r, g, blue)
		}
		return im.Pix
	}
	if !bytes.Equal(draw(false), draw(true)) {
		t.Fatal("particle instancing changed the composed pixels")
	}
}
