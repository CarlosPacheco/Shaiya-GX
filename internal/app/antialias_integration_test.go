//go:build integration

package app

import (
	"fmt"
	"github.com/Spelunkern/Shaiya-GX/internal/data/archive"
	"github.com/Spelunkern/Shaiya-GX/internal/platform"
	"github.com/Spelunkern/Shaiya-GX/internal/render"
	"github.com/Spelunkern/Shaiya-GX/internal/render/gl"
	"github.com/Spelunkern/Shaiya-GX/internal/ui"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestAntialiasSceneAndMenuGL(t *testing.T) {
	if os.Getenv("SHAIYA_TEST_RENDER") != "1" {
		t.Skip("GL and game resources")
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	win, e := platform.Open(platform.Config{Width: 960, Height: 600, Hidden: true})
	if e != nil {
		t.Fatal(e)
	}
	defer win.Close()
	if e = render.Init(false); e != nil {
		t.Fatal(e)
	}
	arc, e := archive.OpenDirectory(os.Getenv("SHAIYA_DATA"))
	if e != nil {
		t.Fatal(e)
	}
	defer arc.Close()
	a, e := New(Config{}, arc)
	if e != nil {
		t.Fatal(e)
	}
	defer a.Close()
	if !a.clientSettings().AntiAliasing {
		t.Fatal("new installation disabled AA")
	}
	// A failed allocation leaves only the attempted dimensions. Keep drawing
	// directly at that size and allocate a fresh target when the window resizes.
	a.frameWidth, a.frameHeight = 960, 600
	a.Draw(960, 600)
	if a.frameTarget != nil {
		t.Fatal("reallocated a rejected frame target without a resize")
	}
	a.Draw(959, 600)
	if a.frameTarget == nil {
		t.Fatal("did not recover from failed frame target allocation after resize")
	}
	if e = a.Preview("world-water"); e != nil {
		t.Fatal(e)
	}
	slot := a.state.Slots[0]
	slot.Name = "Antialias"
	a.state.Slots[0] = slot
	a.frameDT = 1.0 / 60
	for i := 0; !a.SceneReady(); i++ {
		if i > 500 {
			t.Fatal("scene did not load")
		}
		a.Draw(960, 600)
	}
	out := os.Getenv("SHAIYA_CAPTURE_DIR")
	if out == "" {
		out = t.TempDir()
	}
	if e = os.MkdirAll(out, 0700); e != nil {
		t.Fatal(e)
	}
	for _, on := range []bool{true, false} {
		a.gameMenu.Settings.AntiAliasing = on
		for frame := 0; frame < 10; frame++ {
			a.Draw(960, 600)
		}
		if a.msaaFailed {
			t.Fatal("MSAA failed")
		}
		if code := gl.GetError(); code != gl.NO_ERROR {
			t.Fatalf("AA=%v GL error %#x", on, code)
		}
		if on && len(a.aaSamples) > 0 && a.msaaTarget == nil {
			t.Fatal("AA on without an MSAA target")
		}
		if !on && a.msaaTarget != nil {
			t.Fatal("Off retained AA resources")
		}
	}
	for _, on := range []bool{false, true} {
		a.gameMenu.Settings.AntiAliasing = on
		for details := 0; details <= 2; details++ {
			a.gameMenu.Settings.Details = details
			for frame := 0; frame < 5; frame++ {
				a.Draw(960, 600)
			}
			if code := gl.GetError(); code != gl.NO_ERROR || a.msaaFailed {
				t.Fatalf("details=%d AA=%v GL error %#x failed=%v", details, on, code, a.msaaFailed)
			}
			if (details < 2 || on && len(a.aaSamples) > 0) != (a.msaaTarget != nil) {
				t.Fatalf("details=%d AA=%v scene target=%v", details, on, a.msaaTarget != nil)
			}
			if e = render.SavePNG(filepath.Join(out, fmt.Sprintf("details-%d-aa-%v.png", details, on)), 960, 600); e != nil {
				t.Fatal(e)
			}
		}
	}
	a.gameMenu.Settings.Details = 2
	a.menuOpen = true
	a.gameMenu.Open(ui.MenuGraphics)
	a.Draw(960, 600)
	if e = render.SavePNG(filepath.Join(out, "graphics-options.png"), 960, 600); e != nil {
		t.Fatal(e)
	}
	if code := gl.GetError(); code != gl.NO_ERROR {
		t.Fatalf("AA menu GL error %#x", code)
	}
	a.gameMenu.Open(ui.MenuUser)
	a.Draw(960, 600)
	if e = render.SavePNG(filepath.Join(out, "chat-options.png"), 960, 600); e != nil {
		t.Fatal(e)
	}
	if code := gl.GetError(); code != gl.NO_ERROR {
		t.Fatalf("chat menu GL error %#x", code)
	}
}
