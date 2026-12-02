//go:build integration && gx_bgfx && cgo && (windows || darwin || (linux && !x11 && !wayland))

package app

import (
	"bytes"
	"image"
	"image/color"
	"math"
	"os"
	"runtime"
	"testing"

	"github.com/Spelunkern/Shaiya-GX/internal/bgfxgpu"
	"github.com/Spelunkern/Shaiya-GX/internal/data/archive"
	"github.com/Spelunkern/Shaiya-GX/internal/data/sdata"
	"github.com/Spelunkern/Shaiya-GX/internal/platform"
	"github.com/Spelunkern/Shaiya-GX/internal/render"
	"github.com/Spelunkern/Shaiya-GX/internal/render/gl"
	"github.com/Spelunkern/Shaiya-GX/internal/renderapi"
	"github.com/Spelunkern/Shaiya-GX/internal/scene"
)

func TestBGFXNPCArmorMatchesGL(t *testing.T) {
	exe, data := os.Getenv("GX_BGFX_TEST_EXE"), os.Getenv("SHAIYA_DATA")
	if exe == "" || data == "" {
		t.Skip("requires native shader binaries and the game assets")
	}
	arc, err := archive.OpenDirectory(data)
	if err != nil {
		t.Fatal(err)
	}
	defer arc.Close()
	raw, err := arc.ReadFile("Npc/NpcQuest.SData")
	if err != nil {
		t.Fatal(err)
	}
	npcs, err := sdata.ParseNPCs(raw)
	if err != nil {
		t.Fatal(err)
	}
	npc := npcs[sdata.NPCKey{Type: 1, ID: 6}]
	if npc.Name == "" {
		t.Fatal("missing armored NPC fixture")
	}

	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	const size = 256
	cfg := platform.Config{Title: "NPC armor parity", Width: size, Height: size, Hidden: true}
	views := [...]render.M4{
		render.LookAtLH(render.V3{.4, 1, -3}, render.V3{0, 1, 0}, render.V3{0, 1, 0}),
		render.LookAtLH(render.V3{-3, 1, .4}, render.V3{0, 1, 0}, render.V3{0, 1, 0}),
		render.LookAtLH(render.V3{.4, 1.5, 3}, render.V3{0, 1, 0}, render.V3{0, 1, 0}),
	}
	projection := render.PerspectiveFovLH(.785398, 1, .1, 50)
	background := color.NRGBA{R: 31, G: 56, B: 86, A: 255}
	setPose := func(actor *scene.CreatureActor, dt float32) {
		actor.SetTransform(render.Basis(render.V3{}, render.V3{0, 0, -1}, render.V3{0, 1, 0}))
		actor.Update(dt)
	}

	frames := [...]struct {
		view int
		dt   float32
	}{{0, 0}, {0, .4}, {0, .4}, {1, 0}, {2, 0}}
	var reference [len(frames)]*image.NRGBA
	func() {
		window, err := platform.Open(cfg)
		if err != nil {
			t.Fatal(err)
		}
		defer window.Close()
		if err := render.Init(false); err != nil {
			t.Fatal(err)
		}
		assets := scene.NewAssets(arc)
		defer assets.CloseCharacterResources()
		model, err := assets.BuildNPC(npc)
		if err != nil {
			t.Fatal(err)
		}
		skinner, err := render.NewSkinner()
		if err != nil {
			t.Fatal(err)
		}
		defer skinner.Delete()
		pass, err := render.NewScene3D()
		if err != nil {
			t.Fatal(err)
		}
		defer pass.Delete()
		pass.Proj, pass.LightDir = projection, render.V3{-1, -1, -1}
		for i, frame := range frames {
			setPose(model, frame.dt)
			pass.View = views[frame.view]
			gl.Viewport(0, 0, size, size)
			gl.ClearColor(31.0/255, 56.0/255, 86.0/255, 1)
			gl.Clear(gl.COLOR_BUFFER_BIT | gl.DEPTH_BUFFER_BIT)
			pass.Begin()
			model.Draw(skinner, pass)
			pass.End()
			pixels := make([]byte, size*size*4)
			gl.ReadPixels(0, 0, size, size, gl.RGBA, gl.UNSIGNED_BYTE, gl.Ptr(&pixels[0]))
			img := image.NewNRGBA(image.Rect(0, 0, size, size))
			stride := size * 4
			for y := range size {
				copy(img.Pix[y*stride:], pixels[(size-1-y)*stride:(size-y)*stride])
			}
			reference[i] = img
		}
	}()

	if bytes.Equal(reference[0].Pix, reference[1].Pix) && bytes.Equal(reference[1].Pix, reference[2].Pix) {
		t.Fatal("reference NPC animation did not advance")
	}

	cfg.NoClientAPI = true
	window, err := platform.Open(cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer window.Close()
	backend, err := renderapi.Load(exe, runtime.GOOS)
	if err != nil {
		t.Fatal(err)
	}
	device, err := bgfxgpu.Open(window, backend, false)
	if err != nil {
		t.Fatal(err)
	}
	defer device.Close()
	assets := scene.NewAssets(arc)
	pose, err := assets.BuildNPCPose(npc)
	if err != nil {
		t.Fatal(err)
	}
	model, err := device.LoadCreature(assets, pose)
	if err != nil {
		t.Fatal(err)
	}
	defer model.Close()
	vs, fs, err := bgfxgpu.LoadShaders(exe, backend, "mesh")
	if err != nil {
		t.Fatal(err)
	}
	pass, err := device.NewStaticModels(vs, fs)
	if err != nil {
		t.Fatal(err)
	}
	defer pass.Close()
	for i, frame := range frames {
		setPose(pose, frame.dt)
		if !device.BeginFrame(0x1f3856ff, false) {
			t.Fatal("missing BGFX framebuffer")
		}
		device.SetWorldCamera(views[frame.view], projection)
		if err := model.DrawWorldPose(pass, scene.CharacterAmbient); err != nil {
			t.Fatal(err)
		}
		capture := device.CaptureReadback()
		if err := capture.Start(size, size); err != nil {
			t.Fatal(err)
		}
		readback, err := capture.Finish()
		if err != nil {
			t.Fatal(err)
		}
		actual := readback.Image()
		var body, overlap, mismatch, darkPatches int
		for y := range size {
			for x := range size {
				want, got := reference[i].NRGBAAt(x, y), actual.NRGBAAt(x, y)
				if want == background && got == background {
					continue
				}
				body++
				if want == background || got == background {
					mismatch++
					continue
				}
				overlap++
				wantLight := int(want.R) + int(want.G) + int(want.B)
				gotLight := int(got.R) + int(got.G) + int(got.B)
				if wantLight > 90 && gotLight < wantLight/2 {
					darkPatches++
				}
			}
		}
		if body < 500 || float64(mismatch)/float64(body) > .05 || darkPatches > int(math.Ceil(float64(overlap)*.02)) {
			t.Fatalf("%s pose %d: body=%d silhouette mismatch=%d dark pixels=%d", npc.Name, i, body, mismatch, darkPatches)
		}
		t.Logf("%s pose %d: %d shared armor pixels, %d silhouette and %d dark differences", npc.Name, i, overlap, mismatch, darkPatches)
	}
}
