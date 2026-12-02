//go:build gx_bgfx && cgo && (windows || darwin || (linux && !x11 && !wayland))

package main

import (
	"fmt"
	"log"
	"os"
	"runtime"

	"github.com/Spelunkern/Shaiya-GX/internal/app"
	"github.com/Spelunkern/Shaiya-GX/internal/bgfxgpu"
	"github.com/Spelunkern/Shaiya-GX/internal/data/archive"
	"github.com/Spelunkern/Shaiya-GX/internal/platform"
	"github.com/Spelunkern/Shaiya-GX/internal/renderapi"
)

func init() {
	clientNoAPI = true
	runGraphicsCheck = checkBGFXGraphics
	openClientGraphics = openBGFXClientGraphics
}

func openBGFXClientGraphics(win *platform.Window, cfg app.Config, arc *archive.Archive, _ bool) (*app.App, clientGraphics, error) {
	exe, err := os.Executable()
	if err != nil {
		return nil, clientGraphics{}, err
	}
	backend, err := renderapi.LoadWithConfig(exe, runtime.GOOS, app.ClientConfigPath())
	if err != nil {
		return nil, clientGraphics{}, err
	}
	device, err := bgfxgpu.Open(win, backend, cfg.SetVSync != nil)
	if err != nil {
		return nil, clientGraphics{}, err
	}
	log.Printf("Graphics backend: BGFX / %s", device.Backend())
	if cfg.SetVSync != nil {
		cfg.SetVSync = device.SetVSync
	}
	a, renderer, err := app.NewBGFX(cfg, arc, device, exe, backend)
	if err != nil {
		device.Close()
		return nil, clientGraphics{}, err
	}
	return a, clientGraphics{draw: renderer.Draw, present: device.EndFrame, readback: device.CaptureReadback(),
		close: func() { renderer.Close(); device.Close() }}, nil
}

func checkBGFXGraphics(_ bool) error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	backend, err := renderapi.LoadWithConfig(exe, runtime.GOOS, app.ClientConfigPath())
	if err != nil {
		return err
	}
	log.Printf("Checking BGFX / %s graphics startup", backend)
	win, err := platform.Open(platform.Config{Title: "Shaiya GX graphics check", Width: 128, Height: 128, Hidden: true, NoClientAPI: true})
	if err != nil {
		return err
	}
	defer win.Close()
	device, err := bgfxgpu.Open(win, backend, false)
	if err != nil {
		return fmt.Errorf("initialize BGFX / %s: %w", backend, err)
	}
	defer device.Close()
	if err := device.CheckClientShaders(exe, backend); err != nil {
		return err
	}
	device.EndFrame()
	log.Printf("BGFX / %s startup check passed", device.Backend())
	return nil
}
