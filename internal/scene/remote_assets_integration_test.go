//go:build integration

package scene

import (
	"bytes"
	"image"
	"os"
	"testing"
	"time"

	"github.com/Spelunkern/Shaiya-GX/internal/data/archive"
	"github.com/Spelunkern/Shaiya-GX/internal/render"
	"github.com/Spelunkern/Shaiya-GX/internal/render/vulkan"
)

func TestPreparedRemoteMatchesVulkanCharacter(t *testing.T) {
	data := os.Getenv("SHAIYA_DATA")
	if os.Getenv("GX_VULKAN_TEST") != "1" || data == "" {
		t.Skip("requires Vulkan and the game assets")
	}
	arc, err := archive.OpenDirectory(data)
	if err != nil {
		t.Fatal(err)
	}
	defer arc.Close()
	device, err := vulkan.Open(os.Getenv("GX_VULKAN_VALIDATION") == "1")
	if err != nil {
		t.Fatal(err)
	}
	defer device.Close()

	appearance := Appearance{Race: 0, Job: 5, Height: 2, Helmet: -1,
		Upper: 20, Lower: 20, Hand: 20, Foot: 20, WeaponType: 12,
		CloakType: 24, CloakModel: 21, CloakFit: 7}
	loader := NewRemoteAssetLoader(arc)
	defer loader.Close()
	var prepared *PreparedRemoteAppearance
	for deadline := time.Now().Add(10 * time.Second); prepared == nil; {
		if time.Now().After(deadline) {
			t.Fatal("bot appearance was never prepared")
		}
		loader.Poll(func(uint32) bool { return true })
		prepared = loader.Request(1, appearance, true)
		if prepared == nil {
			time.Sleep(time.Millisecond)
		}
	}

	capture := func(build func(*Assets) (*Character, error)) *image.NRGBA {
		t.Helper()
		assets := NewVulkanAssets(arc, device, "")
		defer assets.CloseCharacterResources()
		actor, err := build(assets)
		if err != nil {
			t.Fatal(err)
		}
		if !actor.HasCloak() || len(actor.attachments) == 0 {
			t.Fatal("fixture is missing its cloak or weapon")
		}
		actor.World = render.Identity()
		frame, err := device.NewFrame(128, 128, false)
		if err != nil {
			t.Fatal(err)
		}
		defer frame.Close()
		scene := render.NewVulkanScene3D(frame)
		defer scene.Delete()
		scene.SetCameraView(render.V3{0, 1, -4}, render.V3{0, 1, 0}, render.V3{0, 1, 0})
		scene.Proj = render.PerspectiveFovLH(.8, 1, .1, 30)
		scene.ViewportW, scene.ViewportH = 128, 128
		skin := render.NewVulkanSkinner()
		defer skin.Delete()
		scene.Begin()
		skin.Begin(scene, CharacterAmbient)
		actor.Draw(skin, scene)
		scene.End()
		frame.RecordError(assets.RenderError())
		pixels, err := frame.Capture([4]float32{0, 0, 0, 1})
		if err != nil {
			t.Fatal(err)
		}
		return pixels
	}
	want := capture(func(assets *Assets) (*Character, error) {
		return BuildCharacter(assets, appearance, "000_normal")
	})
	got := capture(func(assets *Assets) (*Character, error) {
		return assets.BuildPreparedRemote(prepared, "000_normal")
	})
	visible := false
	for i := 0; i < len(want.Pix); i += 4 {
		if want.Pix[i] != 0 || want.Pix[i+1] != 0 || want.Pix[i+2] != 0 {
			visible = true
			break
		}
	}
	if !visible || !bytes.Equal(want.Pix, got.Pix) {
		t.Fatal("background preparation changed the visible character")
	}
}
