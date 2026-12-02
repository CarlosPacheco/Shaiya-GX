//go:build integration && gx_bgfx && cgo && (windows || darwin || (linux && !x11 && !wayland))

package app

import (
	"bytes"
	"image"
	"image/color"
	"math"
	"os"
	"runtime"
	"strconv"
	"testing"

	"github.com/Spelunkern/Shaiya-GX/internal/bgfxgpu"
	"github.com/Spelunkern/Shaiya-GX/internal/data/archive"
	"github.com/Spelunkern/Shaiya-GX/internal/data/sdata"
	"github.com/Spelunkern/Shaiya-GX/internal/platform"
	"github.com/Spelunkern/Shaiya-GX/internal/proto"
	"github.com/Spelunkern/Shaiya-GX/internal/render"
	"github.com/Spelunkern/Shaiya-GX/internal/render/gl"
	"github.com/Spelunkern/Shaiya-GX/internal/renderapi"
	"github.com/Spelunkern/Shaiya-GX/internal/scene"
)

func TestBGFXNPCArmorMatchesGL(t *testing.T) {
	arc, exe := parityAssets(t)
	raw, err := arc.ReadFile("Npc/NpcQuest.SData")
	if err != nil {
		t.Fatal(err)
	}
	npcs, err := sdata.ParseNPCs(raw)
	if err != nil {
		t.Fatal(err)
	}
	// Include the guard visible in Beika and distinct armored guard models.
	keys := [...]sdata.NPCKey{
		{Type: 1, ID: 6},  // Kei Bierhawk
		{Type: 8, ID: 20}, // Beika Security
		{Type: 8, ID: 22}, // Aridon Security
		{Type: 8, ID: 23}, // Suteron Security
		{Type: 8, ID: 27}, // Coralion Gate Guard
	}
	for _, key := range keys {
		npc := npcs[key]
		if npc.Name == "" {
			t.Fatalf("missing armored NPC fixture %+v", key)
		}
		t.Run(npc.Name, func(t *testing.T) {
			compareNPCArmor(t, arc, exe, npc)
		})
	}
}

func compareNPCArmor(t *testing.T, arc *archive.Archive, exe string, npc sdata.NPC) {
	t.Helper()
	compareBGFXActor(t, arc, exe, npc.Name,
		[]parityPose{{}, {dt: .4}, {dt: .4}, {view: 1}, {view: 2}},
		func(assets *scene.Assets) (*scene.Character, error) {
			actor, err := assets.BuildNPC(npc)
			if err != nil {
				return nil, err
			}
			actor.SetTransform(parityWorld)
			return actor.Character, nil
		},
		func(device *bgfxgpu.Device, assets *scene.Assets) (*bgfxgpu.Character, error) {
			actor, err := assets.BuildNPCPose(npc)
			if err != nil {
				return nil, err
			}
			actor.SetTransform(parityWorld)
			return device.LoadCreature(assets, actor)
		})
}

func TestBGFXPreviewMonstersMatchGL(t *testing.T) {
	arc, exe := parityAssets(t)
	for _, id := range []uint16{1, 2, 3} {
		label := strconv.Itoa(int(id))
		t.Run(label, func(t *testing.T) {
			compareBGFXActor(t, arc, exe, label, []parityPose{{}, {dt: .4}, {dt: .4}, {view: 1}, {view: 2}},
				func(assets *scene.Assets) (*scene.Character, error) {
					actor, err := assets.BuildMonster(id)
					if err != nil {
						return nil, err
					}
					actor.SetTransform(parityWorld)
					return actor.Character, nil
				},
				func(device *bgfxgpu.Device, assets *scene.Assets) (*bgfxgpu.Character, error) {
					actor, err := assets.BuildMonsterPose(id)
					if err != nil {
						return nil, err
					}
					actor.SetTransform(parityWorld)
					return device.LoadCreature(assets, actor)
				})
		})
	}
}

func TestBGFXMountAnimationMatchesGL(t *testing.T) {
	arc, exe := parityAssets(t)
	for _, motion := range []struct {
		name   string
		walk   bool
		jump   bool
		action int
	}{{name: "walk", walk: true}, {name: "run", action: 1}, {name: "jump", jump: true, action: 2}} {
		t.Run(motion.name, func(t *testing.T) {
			prepare := func(mount *scene.Vehicle) {
				mount.SetTransform(parityWorld)
				mount.SetMotion(true, motion.walk, false, motion.jump)
				mount.Update(0)
				if action, _ := mount.StepCursor(); action != motion.action {
					t.Fatalf("mount selected action %d, want %d", action, motion.action)
				}
			}
			compareBGFXActor(t, arc, exe, motion.name, []parityPose{
				{view: 1, dt: .22}, {view: 1, dt: .12}, {view: 1, dt: .12}, {view: 2},
			}, func(assets *scene.Assets) (*scene.Character, error) {
				mount, err := assets.BuildVehicle(0, 0)
				if err != nil {
					return nil, err
				}
				prepare(mount)
				return mount.Character, nil
			}, func(device *bgfxgpu.Device, assets *scene.Assets) (*bgfxgpu.Character, error) {
				mount, err := assets.BuildVehiclePose(0, 0)
				if err != nil {
					return nil, err
				}
				prepare(mount)
				return device.LoadCreature(assets, mount.CreatureActor)
			})
		})
	}
}

func TestBGFXCapeEmblemMatchesGL(t *testing.T) {
	arc, exe := parityAssets(t)
	appearance := scene.Appearance{
		Race: 0, Height: 2, Helmet: -1, CloakType: 24, CloakModel: 21,
		CloakEmblem: [6]uint8{4, 0, 2, 6, 9, 11},
	}
	compareBGFXActor(t, arc, exe, "cape and emblem", []parityPose{
		{view: 2}, {view: 2, dt: .016}, {view: 2, dt: .016}, {view: 1},
	}, func(assets *scene.Assets) (*scene.Character, error) {
		actor, err := scene.BuildCharacter(assets, appearance, "000_normal")
		if err == nil {
			if !actor.HasCloak() {
				t.Fatalf("missing reference cape: %v", assets.Missing)
			}
			source, err := assets.CloakSource(appearance)
			if err != nil || assets.CloakEmblemSource(appearance.CloakEmblem, source) == nil {
				t.Fatalf("missing reference emblem: %v", err)
			}
			actor.World = parityWorld
			actor.DetachCloth()
		}
		return actor, err
	}, func(device *bgfxgpu.Device, assets *scene.Assets) (*bgfxgpu.Character, error) {
		actor, err := device.LoadCharacter(assets, appearance)
		if err == nil {
			if !actor.Pose.HasCloak() {
				t.Fatalf("missing BGFX cape: %v", assets.Missing)
			}
			actor.Pose.World = parityWorld
			actor.Pose.DetachCloth()
		}
		return actor, err
	})
}

func TestBGFXCharacterAnimationsMatchGL(t *testing.T) {
	arc, exe := parityAssets(t)
	// The two playable body families per race have separate animation files.
	jobs := [4][2]uint8{{0, 4}, {2, 4}, {2, 4}, {0, 2}}
	for race, families := range jobs {
		for gender := range uint8(2) {
			for _, job := range families {
				appearance := scene.Appearance{Race: uint8(race), Gender: gender, Job: job, Height: 2, Helmet: -1}
				if race == 1 && job == 2 {
					appearance.WeaponType, appearance.WeaponModel = 1, 1
				}
				t.Run(appearance.Prefix(), func(t *testing.T) {
					comparePlayableAnimation(t, arc, exe, appearance)
				})
			}
		}
	}
}

func comparePlayableAnimation(t *testing.T, arc *archive.Archive, exe string, appearance scene.Appearance) {
	t.Helper()
	frames := []parityPose{
		{clip: "000_normal"}, {dt: .4}, {dt: .4},
		{dt: .2, clip: "001_walk"}, {dt: .4},
		{view: 1, dt: .2, clip: "002_run"}, {view: 1, dt: .4},
		{dt: .2, clip: "006_swnormal"}, {dt: .4},
		{view: 1, dt: .2, clip: "007_swim"}, {view: 1, dt: .4},
		{dt: .2, clip: "012_sit"}, {dt: .4},
		{dt: .15, action: 8}, {dt: .25},
		{dt: .15, action: scene.AttackAction(appearance.WeaponType, 0)}, {dt: .25},
	}
	for motion := uint8(116); motion <= 125; motion++ {
		action, _ := proto.GestureAction(motion)
		frames = append(frames, parityPose{dt: .2, action: action}, parityPose{dt: .3})
	}
	compareBGFXActor(t, arc, exe, appearance.Prefix(), frames, func(assets *scene.Assets) (*scene.Character, error) {
		actor, err := scene.BuildCharacter(assets, appearance, "000_normal")
		if err == nil {
			actor.World = appearance.ScaleMatrix().Mul(parityWorld)
		}
		return actor, err
	}, func(device *bgfxgpu.Device, assets *scene.Assets) (*bgfxgpu.Character, error) {
		actor, err := device.LoadCharacter(assets, appearance)
		if err == nil {
			actor.Pose.World = appearance.ScaleMatrix().Mul(parityWorld)
		}
		return actor, err
	})
}

func parityAssets(t *testing.T) (*archive.Archive, string) {
	t.Helper()
	exe, data := os.Getenv("GX_BGFX_TEST_EXE"), os.Getenv("SHAIYA_DATA")
	if exe == "" || data == "" {
		t.Skip("requires native shader binaries and the game assets")
	}
	arc, err := archive.OpenDirectory(data)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { arc.Close() })
	return arc, exe
}

type parityPose struct {
	view   int
	dt     float32
	clip   string
	action int
}

var parityWorld = render.Basis(render.V3{}, render.V3{0, 0, -1}, render.V3{0, 1, 0})

func compareBGFXActor(t *testing.T, arc *archive.Archive, exe, name string, frames []parityPose,
	loadGL func(*scene.Assets) (*scene.Character, error),
	loadBGFX func(*bgfxgpu.Device, *scene.Assets) (*bgfxgpu.Character, error),
) {
	t.Helper()
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	const size = 256
	cfg := platform.Config{Title: "Actor animation parity", Width: size, Height: size, Hidden: true}
	views := [...]render.M4{
		render.LookAtLH(render.V3{.4, 1, -3}, render.V3{0, 1, 0}, render.V3{0, 1, 0}),
		render.LookAtLH(render.V3{-3, 1, .4}, render.V3{0, 1, 0}, render.V3{0, 1, 0}),
		render.LookAtLH(render.V3{.4, 1.5, 3}, render.V3{0, 1, 0}, render.V3{0, 1, 0}),
	}
	projection := render.PerspectiveFovLH(.785398, 1, .1, 50)
	background := color.NRGBA{R: 31, G: 56, B: 86, A: 255}
	setPose := func(actor *scene.Character, frame parityPose) {
		if frame.clip != "" {
			actor.SetClip(frame.clip)
			if !actor.PlayingClip(frame.clip) {
				t.Fatalf("%s did not load %s", name, frame.clip)
			}
		}
		if frame.action != 0 && !actor.PlayAction(frame.action, false) {
			t.Fatalf("%s did not load action %d", name, frame.action)
		}
		actor.Update(frame.dt)
	}

	reference := make([]*image.NRGBA, len(frames))
	func() {
		window, err := platform.Open(cfg)
		if err != nil {
			t.Fatal(err)
		}
		defer window.Close()
		if err := render.Init(false); err != nil {
			t.Fatal(err)
		}
		assets := scene.NewAssets(arc)
		defer assets.CloseCharacterResources()
		model, err := loadGL(assets)
		if err != nil {
			t.Fatal(err)
		}
		skinner, err := render.NewSkinner()
		if err != nil {
			t.Fatal(err)
		}
		defer skinner.Delete()
		pass, err := render.NewScene3D()
		if err != nil {
			t.Fatal(err)
		}
		defer pass.Delete()
		pass.Proj, pass.LightDir = projection, render.V3{-1, -1, -1}
		for i, frame := range frames {
			setPose(model, frame)
			pass.View = views[frame.view]
			gl.Viewport(0, 0, size, size)
			gl.ClearColor(31.0/255, 56.0/255, 86.0/255, 1)
			gl.Clear(gl.COLOR_BUFFER_BIT | gl.DEPTH_BUFFER_BIT)
			pass.Begin()
			model.Draw(skinner, pass)
			pass.End()
			pixels := make([]byte, size*size*4)
			gl.ReadPixels(0, 0, size, size, gl.RGBA, gl.UNSIGNED_BYTE, gl.Ptr(&pixels[0]))
			img := image.NewNRGBA(image.Rect(0, 0, size, size))
			stride := size * 4
			for y := range size {
				copy(img.Pix[y*stride:], pixels[(size-1-y)*stride:(size-y)*stride])
			}
			reference[i] = img
		}
	}()

	for i := 1; i < len(frames); i++ {
		frame := frames[i]
		if frame.clip == "" && frame.action == 0 && frame.dt > 0 && frame.view == frames[i-1].view &&
			bytes.Equal(reference[i-1].Pix, reference[i].Pix) {
			t.Fatalf("%s reference animation did not advance between frames %d and %d", name, i-1, i)
		}
	}

	cfg.NoClientAPI = true
	window, err := platform.Open(cfg)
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
	assets := scene.NewAssets(arc)
	model, err := loadBGFX(device, assets)
	if err != nil {
		t.Fatal(err)
	}
	defer model.Close()
	vs, fs, err := bgfxgpu.LoadShaders(exe, backend, "mesh")
	if err != nil {
		t.Fatal(err)
	}
	pass, err := device.NewStaticModels(vs, fs)
	if err != nil {
		t.Fatal(err)
	}
	defer pass.Close()
	if os.Getenv("GX_PARITY_CPU_SKIN") == "" {
		svs, sfs, err := bgfxgpu.LoadShaders(exe, backend, "skin")
		if err != nil {
			t.Fatal(err)
		}
		if err := pass.EnableGPUSkinning(svs, sfs); err != nil {
			t.Fatal(err)
		}
	}
	for i, frame := range frames {
		setPose(model.Pose, frame)
		if !device.BeginFrame(0x1f3856ff, false) {
			t.Fatal("missing BGFX framebuffer")
		}
		device.SetWorldCamera(views[frame.view], projection)
		if err := model.DrawWorldPose(pass, scene.CharacterAmbient); err != nil {
			t.Fatal(err)
		}
		capture := device.CaptureReadback()
		if err := capture.Start(size, size); err != nil {
			t.Fatal(err)
		}
		readback, err := capture.Finish()
		if err != nil {
			t.Fatal(err)
		}
		actual := readback.Image()
		var body, overlap, mismatch, darkPatches int
		var colorDelta float64
		for y := range size {
			for x := range size {
				want, got := reference[i].NRGBAAt(x, y), actual.NRGBAAt(x, y)
				if want == background && got == background {
					continue
				}
				body++
				if want == background || got == background {
					mismatch++
					continue
				}
				overlap++
				colorDelta += math.Abs(float64(want.R)-float64(got.R)) +
					math.Abs(float64(want.G)-float64(got.G)) + math.Abs(float64(want.B)-float64(got.B))
				wantLight := int(want.R) + int(want.G) + int(want.B)
				gotLight := int(got.R) + int(got.G) + int(got.B)
				if wantLight > 90 && gotLight < wantLight/2 {
					darkPatches++
				}
			}
		}
		if body < 500 || float64(mismatch)/float64(body) > .05 || darkPatches > int(math.Ceil(float64(overlap)*.02)) {
			t.Fatalf("%s pose %d: body=%d silhouette mismatch=%d dark pixels=%d", name, i, body, mismatch, darkPatches)
		}
		meanColorDelta := colorDelta / float64(3*overlap)
		if meanColorDelta > 1 {
			t.Fatalf("%s pose %d: mean RGB difference %.2f exceeds one level", name, i, meanColorDelta)
		}
		t.Logf("%s pose %d: %d shared actor pixels, %d silhouette and %d dark differences, mean RGB delta %.2f", name, i, overlap, mismatch, darkPatches, meanColorDelta)
	}
}
