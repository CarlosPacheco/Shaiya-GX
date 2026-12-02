//go:build integration && (linux || windows)

package vulkan

import (
	"image"
	"os"
	"runtime"
	"testing"
	"time"

	"github.com/Spelunkern/Shaiya-GX/internal/platform"
	"github.com/go-gl/glfw/v3.4/glfw"
)

func TestWindowPresentAndResize(t *testing.T) {
	backend := os.Getenv("GX_VULKAN_TEST_WINDOW")
	if backend == "" {
		t.Skip("set GX_VULKAN_TEST_WINDOW=1 to test native presentation")
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	switch backend {
	case "x11":
		glfw.InitHint(glfw.PlatformHint, int(glfw.PlatformX11))
	case "wayland":
		glfw.InitHint(glfw.PlatformHint, int(glfw.PlatformWayland))
	}
	defer glfw.InitHint(glfw.PlatformHint, int(glfw.AnyPlatform))
	window, err := platform.OpenVulkanWindow(platform.Config{Title: "GX Vulkan test", Width: 176, Height: 132})
	if err != nil {
		t.Fatal(err)
	}
	defer window.Close()
	w, err := OpenWindow(window.Window, os.Getenv("GX_VULKAN_VALIDATION") == "1")
	if err != nil {
		t.Fatal(err)
	}
	defer w.Close()
	t.Logf("adapter %s, GLFW platform %d", w.device.Name(), glfw.GetPlatform())
	w.Device().EnableTextureBatches()
	present := func(clear [4]float32, previousWidth int) {
		t.Helper()
		count := 0
		var frames [FramesInFlight]*Frame
		defer func() {
			if err := w.Drain(); err != nil {
				t.Error(err)
			}
			for _, frame := range frames {
				if frame != nil {
					frame.Close()
				}
			}
		}()
		deadline := time.Now().Add(5 * time.Second)
		for window.Poll() && time.Now().Before(deadline) {
			width, height := window.GetFramebufferSize()
			if width <= 0 || width == previousWidth {
				time.Sleep(5 * time.Millisecond)
				continue
			}
			slot := count % len(frames)
			if err := w.WaitForSlot(slot); err != nil {
				t.Fatal(err)
			}
			frame := frames[slot]
			if frame == nil {
				frame, err = w.Device().NewFrame(uint32(width), uint32(height), false)
				if err != nil {
					t.Fatal(err)
				}
				frames[slot] = frame
				frame.SetPostProcess(2, 2)
			}
			var ok bool
			if count == 4 {
				var pixels *image.NRGBA
				pixels, err = w.PresentCapture(width, height, frame, clear)
				ok = pixels != nil
				if ok && (pixels.Bounds().Dx() != width || pixels.Bounds().Dy() != height || pixels.NRGBAAt(0, 0).A != 255) {
					t.Fatalf("presented capture has invalid dimensions or alpha: %v", pixels.Bounds())
				}
			} else {
				ok, err = w.PresentAsync(width, height, slot, frame, clear)
			}
			if err != nil {
				t.Fatal(err)
			}
			if ok {
				count++
				if count == 5 {
					return
				}
			}
		}
		t.Fatalf("presented %d frames while waiting for a new width (previous %d)", count, previousWidth)
	}
	present([4]float32{0.125, 0.25, 0.875, 1}, 0)
	width, _ := window.GetFramebufferSize()
	w.SetVSync(false)
	window.SetSize(212, 150)
	present([4]float32{0.875, 0.25, 0.125, 1}, width)
	w.SetVSync(true)
	present([4]float32{0.125, 0.875, 0.25, 1}, 0)
	if ok, err := w.draw(0, 0, [4]float32{}, nil); ok || err != nil {
		t.Fatalf("zero-sized window drew a frame: presented=%v error=%v", ok, err)
	}
}
