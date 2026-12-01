//go:build integration

package render

import (
	"github.com/Spelunkern/Shaiya-GX/internal/platform"
	"github.com/Spelunkern/Shaiya-GX/internal/render/gl"
	"os"
	"runtime"
	"testing"
)

func TestAntialiasWaterResolveGL(t *testing.T) {
	if os.Getenv("SHAIYA_TEST_RENDER") != "1" {
		t.Skip("requires GL")
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	win, e := platform.Open(platform.Config{Width: 128, Height: 128, Hidden: true})
	if e != nil {
		t.Fatal(e)
	}
	defer win.Close()
	if e = Init(false); e != nil {
		t.Fatal(e)
	}
	scene, e := NewScene3D()
	if e != nil {
		t.Fatal(e)
	}
	defer scene.Delete()
	target, e := NewWaterTarget(128, 128)
	if e != nil {
		t.Fatal(e)
	}
	defer target.Delete()
	for _, samples := range []int{0, 2, 4} {
		target.Capture(V3{}, func() {
			var ms *MSAATarget
			if samples > 0 {
				ms, e = NewMSAATarget(128, 128, samples)
				if e != nil {
					t.Fatal(e)
				}
				defer ms.Delete()
				ms.Begin()
			}
			gl.ClearColor(1, 0, 1, 1)
			gl.Clear(gl.COLOR_BUFFER_BIT)
			scene.CaptureWaterBackgroundRegion(ScreenRegion{X0: .375, Y0: .375, X1: .625, Y1: .625})
			if ms != nil {
				ms.Resolve()
			}
		})
		var center [4]byte
		gl.GetTextureSubImage(scene.waterBackground.ID, 0, 64, 64, 0, 1, 1, 1, gl.RGBA, gl.UNSIGNED_BYTE, 4, gl.Ptr(&center[0]))
		if center != [4]byte{255, 0, 255, 255} {
			t.Fatalf("samples=%d cropped refraction pixel = %v", samples, center)
		}
		if code := gl.GetError(); code != gl.NO_ERROR {
			t.Fatalf("samples=%d GL error %#x", samples, code)
		}
	}
}
