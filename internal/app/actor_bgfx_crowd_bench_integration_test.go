//go:build integration && gx_bgfx && cgo && (windows || darwin || (linux && !x11 && !wayland))

package app

import (
	"os"
	"runtime"
	"strconv"
	"testing"
	"time"

	"github.com/Spelunkern/Shaiya-GX/internal/bgfxgpu"
	"github.com/Spelunkern/Shaiya-GX/internal/data/sdata"
	"github.com/Spelunkern/Shaiya-GX/internal/platform"
	"github.com/Spelunkern/Shaiya-GX/internal/render"
	"github.com/Spelunkern/Shaiya-GX/internal/renderapi"
	"github.com/Spelunkern/Shaiya-GX/internal/scene"
)

// TestBGFXCrowdCost reports the CPU submission and whole-frame time of N
// skinned actors. Set GX_CROWD_ACTORS (default 200) and GX_CROWD_OFFSCREEN=1 to
// place every actor behind the camera.
func TestBGFXCrowdCost(t *testing.T) {
	arc, exe := parityAssets(t)
	count := 200
	if s := os.Getenv("GX_CROWD_ACTORS"); s != "" {
		count, _ = strconv.Atoi(s)
	}
	offscreen := os.Getenv("GX_CROWD_OFFSCREEN") == "1"
	raw, err := arc.ReadFile("Npc/NpcQuest.SData")
	if err != nil {
		t.Fatal(err)
	}
	npcs, err := sdata.ParseNPCs(raw)
	if err != nil {
		t.Fatal(err)
	}
	npc := npcs[sdata.NPCKey{Type: 8, ID: 20}]
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	window, err := platform.Open(platform.Config{Title: "crowd", Width: 1280, Height: 720, Hidden: true, NoClientAPI: true})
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
	device.SetActorCulling(os.Getenv("GX_CROWD_CULL") != "0")
	assets := scene.NewAssets(arc)
	vs, fs, err := bgfxgpu.LoadShaders(exe, backend, "mesh")
	if err != nil {
		t.Fatal(err)
	}
	pass, err := device.NewStaticModels(vs, fs)
	if err != nil {
		t.Fatal(err)
	}
	defer pass.Close()
	if os.Getenv("GX_CROWD_GPU") != "0" {
		svs, sfs, err := bgfxgpu.LoadShaders(exe, backend, "skin")
		if err != nil {
			t.Fatal(err)
		}
		if err := pass.EnableGPUSkinning(svs, sfs); err != nil {
			t.Fatal(err)
		}
	}
	actors := make([]*bgfxgpu.Character, count)
	poses := make([]*scene.CreatureActor, count)
	for i := range actors {
		pose, err := assets.BuildNPCPose(npc)
		if err != nil {
			t.Fatal(err)
		}
		x, z := float32(i%20)*2-20, float32(i/20)*2+4
		if offscreen {
			z = -z
		}
		pose.SetTransform(render.Basis(render.V3{x, 0, z}, render.V3{0, 0, -1}, render.V3{0, 1, 0}))
		if actors[i], err = device.LoadCreature(assets, pose); err != nil {
			t.Fatal(err)
		}
		poses[i] = pose
	}
	view := render.LookAtLH(render.V3{0, 6, -10}, render.V3{0, 1, 10}, render.V3{0, 1, 0})
	proj := render.PerspectiveFovLH(.785398, 16.0/9, .1, 300)
	var submit, frame time.Duration
	const frames, warm = 120, 20
	for f := 0; f < frames+warm; f++ {
		start := time.Now()
		device.BeginFrame(0x1f3856ff, false)
		device.SetWorldCamera(view, proj)
		for i, a := range actors {
			poses[i].Update(1.0 / 60)
			if err := a.DrawWorldPose(pass, scene.CharacterAmbient); err != nil {
				t.Fatal(err)
			}
		}
		mid := time.Now()
		device.EndFrame()
		if f >= warm {
			submit += mid.Sub(start)
			frame += time.Since(start)
		}
	}
	t.Logf("actors=%d offscreen=%v submit=%.2fms frame=%.2fms", count, offscreen,
		float64(submit)/frames/1e6, float64(frame)/frames/1e6)
}
