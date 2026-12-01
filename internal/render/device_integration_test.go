//go:build integration

package render

import (
	"os"
	"runtime"
	"testing"
	"unsafe"

	"github.com/Spelunkern/Shaiya-GX/internal/platform"
	"github.com/Spelunkern/Shaiya-GX/internal/render/gl"
	"github.com/go-gl/glfw/v3.4/glfw"
)

func TestGXOpenGLCoreCommandsGL(t *testing.T) {
	if os.Getenv("SHAIYA_TEST_RENDER") != "1" {
		t.Skip("requires GL")
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	window, err := platform.Open(platform.Config{Width: 64, Height: 64, Hidden: true, Debug: true})
	if err != nil {
		t.Fatal(err)
	}
	defer window.Close()
	resolve := func(name string) unsafe.Pointer {
		switch name {
		case "glCreateTextures", "glDispatchCompute", "glMultiDrawElementsIndirect", "glGetTextureHandleARB":
			t.Errorf("looked up unused command %s", name)
			return nil
		default:
			return glfw.GetProcAddress(name)
		}
	}
	if err := gl.InitWithProcAddrFunc(func(name string) unsafe.Pointer {
		if name == "glClipControl" || name == "glDebugMessageCallback" {
			t.Errorf("core initialization requested the optional command %s", name)
			return nil
		}
		return resolve(name)
	}); err != nil {
		t.Fatal(err)
	}
	if err := gl.InitWithProcAddrFunc(func(name string) unsafe.Pointer {
		if name == "glDrawElements" {
			return nil
		}
		return resolve(name)
	}); err == nil || err.Error() != "glDrawElements" {
		t.Fatalf("missing draw command returned %v", err)
	}
	if err := initDevice(true, resolve); err != nil {
		t.Fatal(err)
	}
	if GraphicsAPILabel() != "OpenGL 3.3" {
		t.Fatalf("renderer reported %q", GraphicsAPILabel())
	}
	scene, err := NewScene3D()
	if err != nil {
		t.Fatal(err)
	}
	defer scene.Delete()
	skin, err := NewSkinner()
	if err != nil {
		t.Fatal(err)
	}
	defer skin.Delete()
	if !skin.CrowdInstancing() || scene.uClothBase < 0 || scene.coreEffects.program == 0 {
		t.Fatal("required 3.3 batching programs did not initialize")
	}
	if code := gl.GetError(); code != gl.NO_ERROR {
		t.Fatalf("GL error %#x", code)
	}
}
