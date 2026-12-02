//go:build integration && gx_bgfx && cgo && (windows || darwin || (linux && !x11 && !wayland))

package app

import (
	"image/color"
	"os"
	"runtime"
	"testing"

	"github.com/Spelunkern/Shaiya-GX/internal/bgfxgpu"
	"github.com/Spelunkern/Shaiya-GX/internal/data/archive"
	"github.com/Spelunkern/Shaiya-GX/internal/platform"
	"github.com/Spelunkern/Shaiya-GX/internal/render"
	"github.com/Spelunkern/Shaiya-GX/internal/renderapi"
	"github.com/Spelunkern/Shaiya-GX/internal/scene"
)

func TestAppInterfaceWithBGFX(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	exe, data := os.Getenv("GX_BGFX_TEST_EXE"), os.Getenv("SHAIYA_DATA")
	if exe == "" || data == "" {
		t.Skip("requires the local game assets and BGFX shaders")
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
	window, err := platform.Open(platform.Config{Title: "GX shared UI test", Width: 1024, Height: 768, Hidden: true, NoClientAPI: true})
	if err != nil {
		t.Fatal(err)
	}
	defer window.Close()
	device, err := bgfxgpu.Open(window, backend, false)
	if err != nil {
		t.Fatal(err)
	}
	defer device.Close()
	vs, fs, err := bgfxgpu.LoadShaders(exe, backend, "sprite")
	if err != nil {
		t.Fatal(err)
	}
	painter, err := device.NewUI(vs, fs)
	if err != nil {
		t.Fatal(err)
	}
	a := &App{
		arc: arc, assets: scene.NewAssets(arc), cache: make(map[string]*render.Texture),
		uploadUI: painter.Upload, sprites: render.NewDeviceSprites(painter, nil),
	}
	defer a.sprites.Delete()
	if _, err := a.initialize(a.cfg, arc); err != nil {
		t.Fatal(err)
	}
	defer func() {
		for _, texture := range a.cache {
			texture.Delete()
		}
		for _, texture := range a.performance.systemIcons {
			texture.Delete()
		}
		a.white.Delete()
		a.font.Delete()
		a.chatTextFont.Delete()
		a.tooltipFont.Delete()
		a.tooltipHeadingFont.Delete()
		a.hud.NumberFont.Delete()
	}()
	w, h := window.GetFramebufferSize()
	a.login.ID.Text, a.login.Focus = "", 0
	a.Update(&platform.Input{Chars: []rune("Fixture"), Keys: []platform.Key{platform.KeyTab}}, w, h, 1.0/60)
	if a.login.ID.Text != "Fixture" || a.login.Focus != 1 {
		t.Fatalf("original login input did not update the App: ID=%q, focus=%d", a.login.ID.Text, a.login.Focus)
	}
	if !device.BeginFrame(0x263b56ff, true) {
		t.Fatal("BGFX framebuffer is unavailable")
	}
	a.drawInterface(w, h)
	if err := painter.Err(); err != nil {
		t.Fatal(err)
	}
	capture := device.CaptureReadback()
	defer capture.Close()
	if err := capture.Start(w, h); err != nil {
		t.Fatal(err)
	}
	frame, err := capture.Finish()
	if err != nil {
		t.Fatal(err)
	}
	if frame == nil {
		t.Fatal("BGFX returned no frame")
	}
	image := frame.Image()
	clear := color.NRGBA{R: 0x26, G: 0x3b, B: 0x56, A: 255}
	var drawn int
	for y := h / 3; y < h; y++ {
		for x := w / 4; x < 3*w/4; x++ {
			if image.NRGBAAt(x, y) != clear {
				drawn++
			}
		}
	}
	if drawn < 1000 {
		t.Fatalf("BGFX did not draw the login form over the cleared frame (%d pixels)", drawn)
	}
}
