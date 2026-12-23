//go:build !darwin

package main

import (
	"fmt"
	"image"
	"os"
	"path/filepath"

	"github.com/Spelunkern/Shaiya-GX/internal/app"
	"github.com/Spelunkern/Shaiya-GX/internal/platform"
	"github.com/Spelunkern/Shaiya-GX/internal/render/vulkan"
)

type vulkanClientGraphics struct {
	window  *vulkan.Window
	surface *platform.Window
	device  *vulkan.Device
	frames  [vulkan.FramesInFlight]*vulkan.Frame
	slot    int
}

// openVulkanClient also runs DirectX 11, which draws the same recorded frames.
func openVulkanClient(window platform.Config, cfg *app.Config, validation, directX bool) (*platform.Window, clientGraphics, error) {
	win, err := platform.OpenVulkanWindow(window)
	if err != nil {
		return nil, nil, err
	}
	g := &vulkanClientGraphics{surface: win}
	if window.Hidden && directX {
		g.device, err = vulkan.OpenDirectX11()
	} else if window.Hidden {
		g.device, err = vulkan.Open(validation)
	} else {
		if directX {
			g.window, err = vulkan.OpenDirectX11Window(win.NativeHandle())
		} else {
			g.window, err = vulkan.OpenWindow(win.Window, validation)
		}
		if err == nil {
			g.device = g.window.Device()
			cfg.SetVSync = g.window.SetVSync
			if cache, err := os.UserCacheDir(); err == nil && !directX {
				g.device.EnablePipelineCache(filepath.Join(cache, "Shaiya GX", "vulkan-pipelines.bin"))
			}
		}
	}
	if err != nil {
		win.Close()
		return nil, nil, err
	}
	g.device.EnableTextureBatches()
	width, height := win.GetFramebufferSize()
	if width <= 0 || height <= 0 {
		width, height = window.Width, window.Height
	}
	g.frames[0], err = g.device.NewFrame(uint32(width), uint32(height), false)
	if err != nil {
		g.close()
		win.Close()
		return nil, nil, err
	}
	cfg.VulkanFrame = g.frames[0]
	return win, g, nil
}

func (g *vulkanClientGraphics) draw(a *app.App, width, height int, capture bool) (image.Image, error) {
	if g.window != nil {
		if err := g.window.WaitForSlot(g.slot); err != nil {
			return nil, fmt.Errorf("wait for Vulkan frame slot %d: %w", g.slot, err)
		}
	}
	if g.frames[g.slot] == nil {
		frame, err := g.device.NewFrame(uint32(width), uint32(height), false)
		if err != nil {
			return nil, fmt.Errorf("create Vulkan frame slot %d: %w", g.slot, err)
		}
		g.frames[g.slot] = frame
	}
	frame := g.frames[g.slot]
	a.SetVulkanFrame(frame, g.slot)
	if err := frame.Resize(width, height); err != nil {
		return nil, fmt.Errorf("resize Vulkan frame slot %d to %dx%d: %w", g.slot, width, height, err)
	}
	a.Draw(width, height)
	if g.window == nil {
		if capture {
			img, err := frame.Capture(vulkanClear)
			if err != nil {
				return nil, fmt.Errorf("capture Vulkan frame: %w", err)
			}
			return img, nil
		}
		if err := frame.Render(vulkanClear); err != nil {
			return nil, fmt.Errorf("render Vulkan frame: %w", err)
		}
		return nil, nil
	}
	requested := g.surface.RequestFrameCallback()
	if capture {
		img, err := g.window.PresentCapture(width, height, frame, vulkanClear)
		if img == nil && requested {
			g.surface.CancelFrameCallback()
		}
		if err != nil {
			return nil, fmt.Errorf("capture presented Vulkan frame (%dx%d): %w", width, height, err)
		}
		return img, nil
	}
	presented, err := g.window.PresentAsync(width, height, g.slot, frame, vulkanClear)
	if err != nil {
		return nil, fmt.Errorf("present Vulkan frame slot %d (%dx%d): %w", g.slot, width, height, err)
	}
	if !presented && requested {
		g.surface.CancelFrameCallback()
	}
	g.slot = (g.slot + 1) % len(g.frames)
	return nil, err
}

func (g *vulkanClientGraphics) drain() {
	if g.window != nil {
		_ = g.window.Drain()
	}
}

func (g *vulkanClientGraphics) close() {
	for _, frame := range g.frames {
		if frame != nil {
			frame.Close()
		}
	}
	if g.window != nil {
		g.window.Close()
	} else {
		g.device.Close()
	}
}
