//go:build integration && gx_bgfx && cgo && (windows || darwin || (linux && !x11 && !wayland))

package bgfxgpu

import (
	"os"
	"runtime"
	"testing"

	"github.com/Spelunkern/Shaiya-GX/internal/data/archive"
	"github.com/Spelunkern/Shaiya-GX/internal/platform"
	"github.com/Spelunkern/Shaiya-GX/internal/render"
	"github.com/Spelunkern/Shaiya-GX/internal/renderapi"
	"github.com/Spelunkern/Shaiya-GX/internal/scene"
)

func TestOriginalRangedModelsUploadAndDraw(t *testing.T) {
	exe, data := os.Getenv("GX_BGFX_TEST_EXE"), os.Getenv("SHAIYA_DATA")
	if exe == "" || data == "" {
		t.Skip("requires original arrow assets and bgfx shaders")
	}
	arc, err := archive.OpenDirectory(data)
	if err != nil {
		t.Fatal(err)
	}
	defer arc.Close()
	backend, err := renderapi.Load(exe, runtime.GOOS)
	if err != nil {
		t.Fatal(err)
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	window, err := platform.Open(platform.Config{Width: 128, Height: 128, Hidden: true, NoClientAPI: true})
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
	arrow, err := device.LoadArrow(arc)
	if err != nil {
		t.Fatal(err)
	}
	defer arrow.Close()
	javelin, err := device.LoadThrownWeapon(scene.NewAssets(arc), "humf", 11, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer javelin.Close()
	device.BeginFrame(0x000000ff, true)
	device.SetWorldCamera(render.Identity(), render.Identity())
	if err := arrow.Draw(pass, render.Identity()); err != nil {
		t.Fatal(err)
	}
	if err := javelin.Draw(pass, render.Identity()); err != nil {
		t.Fatal(err)
	}
	device.EndFrame()
}
