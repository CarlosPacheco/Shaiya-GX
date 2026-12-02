//go:build integration && gx_bgfx && cgo && (windows || darwin || (linux && !x11 && !wayland))

package bgfxgpu

import (
	"bytes"
	"image"
	"image/color"
	"os"
	"runtime"
	"testing"

	img "github.com/Spelunkern/Shaiya-GX/internal/data/image"
	"github.com/Spelunkern/Shaiya-GX/internal/platform"
	"github.com/Spelunkern/Shaiya-GX/internal/render"
	"github.com/Spelunkern/Shaiya-GX/internal/renderapi"
	"github.com/Spelunkern/Shaiya-GX/internal/scene"
)

func TestParticleBatchPreservesAlphaOrderAndUVs(t *testing.T) {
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
	draw := func(mesh *Mesh, material StaticMaterial, instances []particleInstance, batched bool) *image.NRGBA {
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
		return frame.Image()
	}
	ordered := draw(mesh, material, instances, true)
	w, h := ordered.Bounds().Dx(), ordered.Bounds().Dy()
	r, g, blue, _ := ordered.At(w/2, h/2).RGBA()
	if r == 0 || g <= r || blue != 0 {
		t.Fatalf("expected overlapping red then green, got (%d,%d,%d)", r, g, blue)
	}
	if !bytes.Equal(draw(mesh, material, instances, false).Pix, ordered.Pix) {
		t.Fatal("particle instancing changed the composed pixels")
	}

	// Asymmetric texels catch a lost axis flip even when the geometry matches.
	pattern, err := device.UploadTexture(img.Texture{RGBA: &img.RGBA{W: 2, H: 2, Pix: []byte{
		255, 0, 0, 255, 0, 255, 0, 255,
		0, 0, 255, 255, 255, 255, 255, 255,
	}}})
	if err != nil {
		t.Fatal(err)
	}
	defer pattern.Close()
	mirrored, err := device.NewMesh(scene.EffectQuadGeometry(true))
	if err != nil {
		t.Fatal(err)
	}
	defer mirrored.Close()
	material.Texture, material.Clamp = pattern, true
	world := render.Identity()
	world[14] = .5
	billboard := particleInstance{world, [4]float32{1, 1, 1, 1}}
	instances = []particleInstance{billboard, billboard}
	for _, tc := range []struct {
		name string
		mesh *Mesh
		want [4]color.NRGBA
	}{
		{"ordinary", mesh, [4]color.NRGBA{{R: 255, A: 255}, {G: 255, A: 255}, {B: 255, A: 255}, {R: 255, G: 255, B: 255, A: 255}}},
		{"mirrored", mirrored, [4]color.NRGBA{{G: 255, A: 255}, {G: 255, A: 255}, {G: 255, A: 255}, {G: 255, A: 255}}},
	} {
		got := draw(tc.mesh, material, instances, true)
		if !bytes.Equal(got.Pix, draw(tc.mesh, material, instances, false).Pix) {
			t.Errorf("%s billboard changed texture orientation when instanced", tc.name)
		}
		for i, point := range [...]image.Point{
			{X: w * 11 / 32, Y: h * 11 / 32}, {X: w*21/32 - 1, Y: h * 11 / 32},
			{X: w * 11 / 32, Y: h*21/32 - 1}, {X: w*21/32 - 1, Y: h*21/32 - 1},
		} {
			pixel, want := got.NRGBAAt(point.X, point.Y), tc.want[i]
			// Linear filtering can mix some color from the adjacent texel.
			if (pixel.R > 127) != (want.R > 127) || (pixel.G > 127) != (want.G > 127) || (pixel.B > 127) != (want.B > 127) {
				t.Errorf("%s billboard quadrant %d = %v, expected dominant channels of %v", tc.name, i, pixel, want)
			}
		}
	}
}
