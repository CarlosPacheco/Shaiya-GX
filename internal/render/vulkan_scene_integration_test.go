//go:build integration && (linux || windows)

package render

import (
	"bytes"
	"image/png"
	"os"
	"runtime"
	"testing"

	img "github.com/Spelunkern/Shaiya-GX/internal/data/image"
	"github.com/Spelunkern/Shaiya-GX/internal/platform"
	"github.com/Spelunkern/Shaiya-GX/internal/render/gl"
	"github.com/Spelunkern/Shaiya-GX/internal/render/vulkan"
)

func TestVulkanIndexedSceneParity(t *testing.T) {
	if os.Getenv("GX_VULKAN_TEST") != "1" {
		t.Skip("set GX_VULKAN_TEST=1 to compare Vulkan and the OpenGL reference")
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	const width, height = 128, 96
	window, err := platform.Open(platform.Config{Title: "GX indexed scene parity", Width: width, Height: height, Hidden: true})
	if err != nil {
		t.Fatal(err)
	}
	defer window.Close()
	if err := Init(false); err != nil {
		t.Fatal(err)
	}
	r, err := NewScene3D()
	if err != nil {
		t.Fatal(err)
	}
	defer r.Delete()

	d, err := vulkan.Open(os.Getenv("GX_VULKAN_VALIDATION") == "1")
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	frame, err := d.NewFrame(width, height, false)
	if err != nil {
		t.Fatal(err)
	}
	defer frame.Close()
	v := NewVulkanScene3D(frame)
	allowedPixels, allowedDelta := 0, 0
	if d.Software() {
		// Mesa's software GL and Vulkan paths round interpolated and
		// blended color differently at a small number of samples.
		allowedPixels, allowedDelta = width*height/100, 1
	}

	triangle := []Vertex{
		{Pos: V3{-.75, -.75, .25}, Normal: V3{0, 0, -1}, UV: [2]float32{0, 1}},
		{Pos: V3{0, .75, .25}, Normal: V3{0, 0, -1}, UV: [2]float32{.5, 0}},
		{Pos: V3{.75, -.75, .25}, Normal: V3{0, 0, -1}, UV: [2]float32{1, 1}},
	}
	indices := []uint32{0, 1, 2}
	mesh := NewMesh(triangle, indices)
	defer mesh.Delete()
	native, err := NewVulkanMesh(d, triangle, indices)
	if err != nil {
		t.Fatal(err)
	}
	defer native.Delete()

	source := img.Texture{RGBA: &img.RGBA{W: 2, H: 2, Pix: []byte{
		224, 64, 12, 255, 44, 248, 82, 255,
		64, 34, 188, 255, 240, 196, 120, 255,
	}}}
	texture := Upload(source)
	defer texture.Delete()
	nativeTexture, err := UploadVulkanSprite(d, source)
	if err != nil {
		t.Fatal(err)
	}
	defer nativeTexture.Delete()

	skinned := make([]SkinVertex, len(triangle))
	for i, vertex := range triangle {
		skinned[i] = SkinVertex{Pos: vertex.Pos, Normal: vertex.Normal, UV: vertex.UV, Weight: .25, Bone1: 1}
	}
	glActor := NewSkinMesh(skinned, indices)
	defer glActor.Delete()
	vkActor, err := NewVulkanSkinMesh(d, skinned, indices)
	if err != nil {
		t.Fatal(err)
	}
	defer vkActor.Delete()
	glSkinner, err := NewSkinner()
	if err != nil {
		t.Fatal(err)
	}
	defer glSkinner.Delete()
	vkSkinner := NewVulkanSkinner()
	glSprites, err := NewSprites(4)
	if err != nil {
		t.Fatal(err)
	}
	defer glSprites.Delete()
	vkSprites := NewVulkanSprites(4, frame)
	defer vkSprites.Delete()

	target, err := NewWaterTarget(width, height)
	if err != nil {
		t.Fatal(err)
	}
	defer target.Delete()
	glow, err := NewSceneGlow()
	if err != nil {
		t.Fatal(err)
	}
	defer glow.Delete()

	render := func(scene *Scene3D, geometry *Mesh, actor *SkinMesh, skinner *Skinner, texture *Texture, reverse bool) {
		scene.View, scene.Proj, scene.SkyProj = Identity(), Identity(), Identity()
		scene.FogStart, scene.FogEnd, scene.FogColor = .125, .875, V3{.25, .5, .75}
		scene.LightDir, scene.Ambient = V3{0, 0, -1}, .625
		scene.SetReverseDepth(reverse)
		scene.Begin()
		scene.BeginSky()
		scene.DrawTinted(geometry, texture, Identity(), [4]float32{.25, .25, .25, 1}, false, false)
		scene.EndSky()
		scene.DrawEquipment(geometry, texture, Identity(), .5, false)
		behind := Identity()
		behind[14] = .5
		scene.DrawModel(geometry, nil, behind, .5, false)
		skinner.Begin(scene, .75)
		pose := []M4{Identity(), Identity()}
		pose[1][12], pose[1][14] = .5, -.125
		skinner.SetPose(Identity(), pose)
		skinner.SetOpacity(.5)
		skinner.SetCorpseFade(.25)
		skinner.Draw(actor, texture, .5)
		scene.End()
	}
	labels := func(s *Sprites, texture *Texture) {
		s.Begin(width, height)
		s.CaptureNameDepth(width, height)
		s.NameDepth(.625)
		s.Draw(texture, 8, 44, 112, 12, 0, 0, 1, 1, [4]float32{1, 1, 1, 1})
		s.NameDepth(-1)
		s.End()
	}
	for _, reverse := range []bool{false, true} {
		gl.Viewport(0, 0, width, height)
		gl.ClearColor(0, 0, 0, 1)
		r.SetReverseDepth(reverse)
		gl.Clear(gl.COLOR_BUFFER_BIT | gl.DEPTH_BUFFER_BIT)
		if reverse {
			target.Capture(V3{}, func() {
				render(r, mesh, glActor, glSkinner, texture, reverse)
				if err := glow.Apply(); err != nil {
					t.Fatal(err)
				}
				labels(glSprites, texture)
			})
			target.PresentBrightness(2)
		} else {
			alpha := KeepSceneAlphaOpaque()
			render(r, mesh, glActor, glSkinner, texture, reverse)
			labels(glSprites, texture)
			alpha()
		}
		var output bytes.Buffer
		if err := CapturePNG(&output, width, height); err != nil {
			t.Fatal(err)
		}
		want, err := png.Decode(&output)
		if err != nil {
			t.Fatal(err)
		}
		frame.Reset()
		if reverse {
			frame.SetDepthClear(0)
			frame.SetPostProcess(2, 2)
		}
		render(v, native, vkActor, vkSkinner, nativeTexture, reverse)
		labels(vkSprites, nativeTexture)
		got, err := frame.Capture([4]float32{0, 0, 0, 1})
		if err != nil {
			t.Fatal(err)
		}
		t.Logf("reverse depth: %v", reverse)
		compareFrames(t, 1, want, got, allowedPixels, allowedDelta)
		for _, sample := range []struct {
			x, y    int
			visible bool
		}{{6, 50, true}, {64, 50, false}} {
			if actual := vkSprites.NameVisibleAt(sample.x, sample.y, width, height, .625); actual != sample.visible {
				t.Fatalf("Vulkan label depth at %d,%d: visible=%t, want %t", sample.x, sample.y, actual, sample.visible)
			}
		}
	}
}

func TestVulkanStreamedDecalUsesTextureAlpha(t *testing.T) {
	if os.Getenv("GX_VULKAN_TEST") != "1" {
		t.Skip("requires a Vulkan 1.3 adapter")
	}
	device, err := vulkan.Open(os.Getenv("GX_VULKAN_VALIDATION") == "1")
	if err != nil {
		t.Fatal(err)
	}
	defer device.Close()
	frame, err := device.NewFrame(32, 32, false)
	if err != nil {
		t.Fatal(err)
	}
	defer frame.Close()
	texture, err := UploadVulkanSprite(device, img.Texture{RGBA: &img.RGBA{W: 1, H: 1, Pix: []byte{255, 255, 255, 128}}})
	if err != nil {
		t.Fatal(err)
	}
	defer texture.Delete()
	scene := NewVulkanScene3D(frame)
	scene.View, scene.Proj = Identity(), Identity()
	scene.Begin()
	vertices := []Vertex{{Pos: V3{-1, -1, .5}}, {Pos: V3{1, -1, .5}}, {Pos: V3{1, 1, .5}}, {Pos: V3{-1, 1, .5}}}
	scene.DrawStreamedTinted(vertices, []uint32{0, 1, 2, 0, 2, 3}, texture, [4]float32{0, 0, 0, 1})
	pixels, err := frame.Capture([4]float32{.8, .8, .8, 1})
	if err != nil {
		t.Fatal(err)
	}
	if pixel := pixels.NRGBAAt(16, 16); pixel.R < 101 || pixel.R > 103 || pixel.G != pixel.R || pixel.B != pixel.R {
		t.Fatalf("shadow should darken the background by texture alpha, got %v", pixel)
	}
}

// BenchmarkVulkanCloakSubmission compares the previous per-pose allocation
// path with the frame stream. It records 200 draws without presenting.
func BenchmarkVulkanCloakSubmission(b *testing.B) {
	if os.Getenv("GX_VULKAN_TEST") != "1" {
		b.Skip("requires a Vulkan 1.3 adapter")
	}
	device, err := vulkan.Open(false)
	if err != nil {
		b.Fatal(err)
	}
	defer device.Close()
	for _, streamed := range []bool{false, true} {
		name := "pose_buffers"
		if streamed {
			name = "frame_stream"
		}
		b.Run(name, func(b *testing.B) {
			frame, err := device.NewFrame(32, 32, false)
			if err != nil {
				b.Fatal(err)
			}
			defer frame.Close()
			vertices := make([]Vertex, 64)
			var indices []uint32
			for y := range 8 {
				for x := range 8 {
					i := uint32(y*8 + x)
					vertices[i].Pos = V3{float32(x)/8 - .5, float32(y)/8 - .5, .5}
					if x < 7 && y < 7 {
						indices = append(indices, i, i+1, i+9, i, i+9, i+8)
					}
				}
			}
			mesh, err := NewVulkanMesh(device, vertices, indices)
			if err != nil {
				b.Fatal(err)
			}
			defer mesh.Delete()
			scene := NewVulkanScene3D(frame)
			scene.View, scene.Proj = Identity(), Identity()
			world := Identity()
			b.ReportAllocs()
			b.ResetTimer()
			for range b.N {
				frame.Reset()
				scene.Begin()
				for actor := range 200 {
					vertices[0].Pos[2] = .5 + float32(actor)*.001
					if streamed {
						scene.DrawStreamedCloth(vertices, indices, nil, world, .5, 1)
					} else {
						if err := mesh.UpdateVulkanVertices(vertices, indices); err != nil {
							b.Fatal(err)
						}
						scene.DrawCloth(mesh, nil, world, .5, 1)
					}
				}
			}
		})
	}
}

func TestVulkanClothInstancesMatchStreamedCapes(t *testing.T) {
	if os.Getenv("GX_VULKAN_TEST") != "1" {
		t.Skip("requires a Vulkan 1.3 adapter")
	}
	device, err := vulkan.Open(os.Getenv("GX_VULKAN_VALIDATION") == "1")
	if err != nil {
		t.Fatal(err)
	}
	defer device.Close()
	frame, err := device.NewFrame(64, 64, false)
	if err != nil {
		t.Fatal(err)
	}
	defer frame.Close()
	scene := NewVulkanScene3D(frame)
	scene.View, scene.Proj = Identity(), Identity()
	scene.ClipPlane = [4]float32{0, 1, 0, .25}
	texture, err := UploadVulkanSprite(device, img.Texture{
		RGBA: &img.RGBA{W: 2, H: 1, Pix: []byte{0, 255, 0, 255, 255, 0, 0, 0}},
	})
	if err != nil {
		t.Fatal(err)
	}
	defer texture.Delete()
	vertices := []Vertex{
		{Pos: V3{-.2, -.5, .5}, UV: [2]float32{0, 0}},
		{Pos: V3{.2, -.5, .5}, UV: [2]float32{1, 0}},
		{Pos: V3{0, .5, .5}, UV: [2]float32{.5, 0}},
	}
	indices := []uint32{0, 1, 2}
	mesh, err := NewVulkanMesh(device, vertices, indices)
	if err != nil {
		t.Fatal(err)
	}
	defer mesh.Delete()

	secondMesh, err := NewVulkanMesh(device, vertices, indices)
	if err != nil {
		t.Fatal(err)
	}
	defer secondMesh.Delete()
	var crowd ClothCrowd
	defer crowd.Delete()
	wantDraws := 2
	if device.MapBatchLimit() >= 2 {
		wantDraws = 1
	}
	var expected []byte
	for _, instanced := range []bool{false, true, true} {
		frame.Reset()
		scene.Begin()
		before := DrawCalls()
		crowd.Begin(3)
		for i, x := range []float32{-.6, 0, .6} {
			world := Identity()
			world[12] = x
			pose := append([]Vertex(nil), vertices...)
			pose[2].Pos[1] = .15 + float32(i)*.16
			material := texture
			part := mesh
			if i == 1 {
				material = nil
				part = secondMesh
			}
			if instanced {
				if !crowd.Queue(scene, part, material, 0, 0, pose, world) {
					t.Fatal("capable frame rejected cloak instance")
				}
				clear(pose)
			} else {
				scene.DrawStreamedCloth(pose, indices, material, world, .5, 1)
			}
		}
		crowd.Draw(scene)
		if instanced && DrawCalls()-before != wantDraws {
			t.Fatalf("three cloaks and two materials took %d draws, want %d", DrawCalls()-before, wantDraws)
		}
		pixels, err := frame.Capture([4]float32{0, 0, 0, 1})
		if err != nil {
			t.Fatal(err)
		}
		if !instanced {
			expected = pixels.Pix
			if p := pixels.NRGBAAt(32, 32); p.R == 0 {
				t.Fatalf("reference did not draw the middle cloak: %v", p)
			}
		} else if !bytes.Equal(expected, pixels.Pix) {
			t.Fatal("instanced cloth differs from streamed cloth")
		}
	}
}

func TestVulkanConsecutiveEffectsPreserveBlendedPixels(t *testing.T) {
	if os.Getenv("GX_VULKAN_TEST") != "1" {
		t.Skip("requires a Vulkan 1.3 adapter")
	}
	device, err := vulkan.Open(os.Getenv("GX_VULKAN_VALIDATION") == "1")
	if err != nil {
		t.Fatal(err)
	}
	defer device.Close()
	device.EnableTextureBatches()
	if !device.SupportsEffectBatches() || !device.SupportsEffectKeyframes() {
		t.Skip("device lacks Vulkan effect batching")
	}
	frame, err := device.NewFrame(48, 48, false)
	if err != nil {
		t.Fatal(err)
	}
	defer frame.Close()
	vertices := []Vertex{
		{Pos: V3{-.6, -.6, .5}},
		{Pos: V3{.6, -.6, .5}},
		{Pos: V3{0, .6, .5}},
	}
	indices := []uint32{0, 1, 2}
	mesh, err := NewVulkanMesh(device, vertices, indices)
	if err != nil {
		t.Fatal(err)
	}
	defer mesh.Delete()

	texture, err := UploadVulkanSprite(device, img.Texture{
		RGBA: &img.RGBA{W: 1, H: 1, Pix: []byte{255, 255, 255, 160}},
	})
	if err != nil {
		t.Fatal(err)
	}
	defer texture.Delete()
	s := NewVulkanScene3D(frame)
	defer s.vulkanEffects.geometry.Close()
	s.View, s.Proj = Identity(), Identity()
	var cache EffectGeometryCache
	defer cache.Delete()
	keysFor := func() []EffectKeyVertex {
		keys := make([]EffectKeyVertex, 6)
		for i, v := range vertices {
			keys[i].Position = [4]float32{v.Pos[0], v.Pos[1], v.Pos[2], 1}
			keys[i+3].Position = [4]float32{v.Pos[0] + .12, v.Pos[1], v.Pos[2], 1}
		}
		return keys
	}
	animated := cache.VulkanGeometry(s, 1, vertices, indices, 6, keysFor)
	const secondKeyCount = 2052 // Forces the packed key buffer to grow.
	second := cache.VulkanGeometry(s, 2, vertices, indices, secondKeyCount, func() []EffectKeyVertex {
		keys := make([]EffectKeyVertex, secondKeyCount)
		for i, key := range keysFor() {
			keys[i] = key
			keys[i].Position[1] += .16
		}
		return keys
	})
	if animated == nil || second == nil {
		t.Fatal("could not upload animated EFT geometry")
	}
	var reference []byte
	for _, batch := range []bool{false, true} {
		frame.Reset()
		if batch {
			s.BeginEffects()
		} else {
			s.Begin()
		}
		before := DrawCalls()
		for i, c := range [][4]float32{{1, 0, 0, .8}, {0, 1, 0, .7}, {0, 0, 1, .5}, {1, 1, 0, .4}, {1, 0, 1, .8}, {0, 1, 1, .6}, {1, 1, 1, .3}} {
			world := Identity()
			world[12] = float32(i-3) * .06
			if i == 2 || i == 3 {
				s.DrawEffect(mesh, texture, world, c, 4, 5)
				continue
			}
			dest := int32(5)
			if i == 6 {
				dest = 1
			}
			geometry := animated
			if i == 4 || i == 5 {
				geometry = second
			}
			s.DrawEffectGeometry(geometry, texture, []M4{world}, [][4]float32{c}, []EffectPose{{0, 3, float32(i) / 6}}, 4, dest)
		}
		if batch {
			s.EndEffects()
		}
		wantCalls := 7
		if batch {
			wantCalls = 2
		}
		if calls := DrawCalls() - before; calls != wantCalls {
			t.Fatalf("batch=%v drew %d times, want %d", batch, calls, wantCalls)
		}
		pixels, err := frame.Capture([4]float32{0, 0, 0, 1})
		if err != nil {
			t.Fatal(err)
		}
		if !batch {
			reference = pixels.Pix
			if p := pixels.NRGBAAt(24, 24); p.R == 0 || p.G == 0 || p.B == 0 {
				t.Fatalf("effects did not overlap at the sample point: %v", p)
			}
		} else if !bytes.Equal(reference, pixels.Pix) {
			t.Fatal("ordered effect batching changed the blended image")
		}
	}
}

func TestVulkanEquipmentBatchMatchesIndividualGroups(t *testing.T) {
	if os.Getenv("GX_VULKAN_TEST") != "1" {
		t.Skip("requires a Vulkan 1.3 adapter")
	}
	device, err := vulkan.Open(os.Getenv("GX_VULKAN_VALIDATION") == "1")
	if err != nil {
		t.Fatal(err)
	}
	defer device.Close()
	device.EnableTextureBatches()
	if device.MapBatchLimit() < 3 {
		t.Skip("requires at least three indirect slots")
	}
	frame, err := device.NewFrame(64, 64, false)
	if err != nil {
		t.Fatal(err)
	}
	defer frame.Close()
	vertices := []Vertex{
		{Pos: V3{-.23, -.4, .5}, Normal: V3{0, 1, 0}},
		{Pos: V3{.23, -.4, .5}, Normal: V3{0, 0, -1}},
		{Pos: V3{0, .4, .5}, Normal: V3{1, 0, 0}},
	}
	indices := []uint32{0, 1, 2, 2, 1, 0}
	weapon, err := NewVulkanMesh(device, vertices, indices)
	if err != nil {
		t.Fatal(err)
	}
	defer weapon.Delete()
	shield, err := NewVulkanMesh(device, vertices, indices)
	if err != nil {
		t.Fatal(err)
	}
	defer shield.Delete()
	cutout, err := UploadVulkanSprite(device, img.Texture{
		RGBA: &img.RGBA{W: 1, H: 1, Pix: []byte{255, 0, 0, 64}},
	})
	if err != nil {
		t.Fatal(err)
	}
	defer cutout.Delete()
	scene := NewVulkanScene3D(frame)
	scene.View, scene.Proj = Identity(), Identity()
	scene.Ambient = .25
	scene.ClipPlane = [4]float32{0, 1, 0, .2}
	var crowd EquipmentCrowd
	defer crowd.Delete()
	var reference []byte
	for _, batched := range []bool{false, true} {
		frame.Reset()
		scene.Begin()
		before := DrawCalls()
		for i, group := range []struct {
			mesh      *Mesh
			texture   *Texture
			threshold float32
		}{{weapon, cutout, -1}, {weapon, cutout, .5}, {shield, nil, .5}} {
			world := Identity()
			world[12] = float32(i-1) * .6
			if batched {
				if !crowd.Queue(scene, group.mesh, group.texture, []M4{world}, group.threshold) {
					t.Fatal("could not queue rigid equipment")
				}
			} else {
				scene.SetInstances([]M4{world})
				scene.DrawEquipmentInstanced(group.mesh, group.texture, group.threshold)
			}
		}
		crowd.Draw(scene)
		want := 3
		if batched {
			want = 1
		}
		if calls := DrawCalls() - before; calls != want {
			t.Fatalf("batched=%v, took %d draws, want %d", batched, calls, want)
		}
		pixels, err := frame.Capture([4]float32{0, 0, 0, 1})
		if err != nil {
			t.Fatal(err)
		}
		if !batched {
			reference = pixels.Pix
			if pixels.NRGBAAt(13, 32).R == 0 || pixels.NRGBAAt(32, 32).R != 0 || pixels.NRGBAAt(51, 32).R == 0 {
				t.Fatal("reference did not exercise visible pieces and alpha rejection")
			}
		} else if !bytes.Equal(reference, pixels.Pix) {
			t.Fatal("rigid batch changed texture, lighting, clipping or alpha-test results")
		}
	}
}

func TestVulkanShadowSkinBatchPreservesProjectedSilhouettes(t *testing.T) {
	if os.Getenv("GX_VULKAN_TEST") != "1" {
		t.Skip("requires a Vulkan 1.3 adapter")
	}
	device, err := vulkan.Open(os.Getenv("GX_VULKAN_VALIDATION") == "1")
	if err != nil {
		t.Fatal(err)
	}
	defer device.Close()
	device.EnableTextureBatches()
	if device.MapBatchLimit() < 2 {
		t.Skip("requires indirect skin batches")
	}
	frame, err := device.NewFrame(64, 64, false)
	if err != nil {
		t.Fatal(err)
	}
	defer frame.Close()
	s := NewVulkanScene3D(frame)
	s.View, s.Proj = Identity(), Identity()
	s.ReverseDepth = true
	target, err := s.NewShadowMap()
	if err != nil {
		t.Fatal(err)
	}
	defer target.Delete()
	k := NewVulkanSkinner()
	vertices := []SkinVertex{
		{Pos: V3{-.35, -.42, .4}, UV: [2]float32{0, 0}, Weight: 1},
		{Pos: V3{.35, -.42, .4}, UV: [2]float32{1, 0}, Weight: 1},
		{Pos: V3{0, .42, .4}, UV: [2]float32{.5, 0}, Weight: 1},
	}
	indices := []uint32{0, 1, 2, 2, 1, 0}
	mesh, err := NewVulkanSkinMesh(device, vertices, indices)
	if err != nil {
		t.Fatal(err)
	}
	defer mesh.Delete()
	texture, err := UploadVulkanSprite(device, img.Texture{
		RGBA: &img.RGBA{W: 2, H: 1, Pix: []byte{255, 255, 255, 0, 255, 255, 255, 220}},
	})
	if err != nil {
		t.Fatal(err)
	}
	defer texture.Delete()

	worlds := [2]M4{Identity(), Identity()}
	worlds[0][12], worlds[1][12] = -.32, .32
	groups := []SkinGroup{
		{Mesh: mesh, Texture: texture, AlphaRef: .5, First: 0, Count: 1},
		{Mesh: mesh, Texture: texture, AlphaRef: -1, First: 1, Count: 1},
	}
	receiver := []Vertex{{Pos: V3{-1, -1, .5}}, {Pos: V3{1, -1, .5}}, {Pos: V3{1, 1, .5}}, {Pos: V3{-1, 1, .5}}}
	var expected []byte
	for _, batch := range []bool{false, true} {
		frame.Reset()
		frame.SetDepthClear(0)
		s.Shadow = true
		before := DrawCalls()
		target.CaptureScene(s, func() {
			s.Begin()
			if batch {
				poses := CrowdPalettes{Matrices: []M4{Identity()}}
				var instances []SkinInstance
				for _, world := range worlds {
					instance := s.CrowdSkinInstance(world)
					instance.Palette[1] = 1
					instances = append(instances, instance)
				}
				if !target.DrawActorSkin(k, s, groups, instances, &poses) {
					t.Fatal("could not batch detailed shadow")
				}
				return
			}
			k.Begin(s, 1)
			k.SetPalette([]M4{Identity()})
			for i, world := range worlds {
				k.SetWorld(world)
				k.Draw(mesh, texture, groups[i].AlphaRef)
			}
		})
		want := 2
		if batch {
			want = 1
		}
		if calls := DrawCalls() - before; calls != want {
			t.Fatalf("batch=%v drew %d times, want %d", batch, calls, want)
		}
		s.Shadow = false
		s.Begin()
		target.Project(s, Identity(), receiver, []uint32{0, 1, 2, 0, 2, 3}, .45)
		pixels, err := frame.Capture([4]float32{1, 1, 1, 1})
		if err != nil {
			t.Fatal(err)
		}
		if !batch {
			expected = pixels.Pix
			if pixels.NRGBAAt(42, 32).R >= 250 || pixels.NRGBAAt(5, 32).R != 255 {
				t.Fatal("reference did not project the expected shadow")
			}
		} else if !bytes.Equal(expected, pixels.Pix) {
			t.Fatal("batched capture changed the projected shadow")
		}
	}
}

func TestVulkanSkinBatchUsesAllSixteenTextureSlots(t *testing.T) {
	if os.Getenv("GX_VULKAN_TEST") != "1" {
		t.Skip("requires a Vulkan 1.3 adapter")
	}
	device, err := vulkan.Open(os.Getenv("GX_VULKAN_VALIDATION") == "1")
	if err != nil {
		t.Fatal(err)
	}
	defer device.Close()
	device.EnableTextureBatches()
	if device.MapBatchLimit() < 16 {
		t.Skip("requires sixteen indirect slots")
	}
	frame, err := device.NewFrame(64, 64, false)
	if err != nil {
		t.Fatal(err)
	}
	defer frame.Close()
	s := NewVulkanScene3D(frame)
	s.View, s.Proj, s.LightDir = Identity(), Identity(), V3{0, -1, 0}
	k := NewVulkanSkinner()
	vertices := []SkinVertex{
		{Pos: V3{-.2, -.15, .4}, Normal: V3{1, 0, 0}, Weight: 1},
		{Pos: V3{.2, -.15, .4}, Normal: V3{1, 0, 0}, Weight: 1},
		{Pos: V3{0, .22, .4}, Normal: V3{1, 0, 0}, Weight: 1},
	}
	mesh, err := NewVulkanSkinMesh(device, vertices, []uint32{0, 1, 2, 2, 1, 0})
	if err != nil {
		t.Fatal(err)
	}
	defer mesh.Delete()
	var groups [16]SkinGroup
	var instances [16]SkinInstance
	poses := CrowdPalettes{Matrices: []M4{Identity()}}
	for i := range groups {
		texture, err := UploadVulkanSprite(device, img.Texture{
			RGBA: &img.RGBA{W: 1, H: 1, Pix: []byte{uint8(20 + i*14), 255, 32, 128}},
		})
		if err != nil {
			t.Fatal(err)
		}
		defer texture.Delete()
		world := Identity()
		world[12], world[13] = float32(i%4)*.5-.75, float32(i/4)*.5-.75
		ref := float32(-1)
		if i%3 == 0 && i != 15 {
			ref = .6
		}
		groups[i] = SkinGroup{Mesh: mesh, Texture: texture, AlphaRef: ref, Unlit: i%2 == 1, First: i, Count: 1}
		instances[i] = s.CrowdSkinInstance(world)
		instances[i].Palette[1] = 1
	}
	var batch SkinCrowd
	defer batch.Delete()
	var reference []byte
	for _, indirect := range []bool{false, true} {
		frame.Reset()
		s.Begin()
		before := DrawCalls()
		if indirect {
			if ok, _ := k.DrawCrowdIndirect(s, &batch, groups[:], instances[:], &poses, .35); !ok {
				t.Fatal("could not submit sixteen skin groups")
			}
		} else {
			k.DrawCrowd(s, groups[:], instances[:], &poses, .35)
		}
		want := 16
		if indirect {
			want = 1
		}
		if calls := DrawCalls() - before; calls != want {
			t.Fatalf("indirect=%v drew %d times, want %d", indirect, calls, want)
		}
		pixels, err := frame.Capture([4]float32{0, 0, 0, 1})
		if err != nil {
			t.Fatal(err)
		}
		if !indirect {
			reference = pixels.Pix
			if pixels.NRGBAAt(56, 8).G == 0 && pixels.NRGBAAt(56, 56).G == 0 {
				t.Fatal("reference did not draw the skinned sample")
			}
		} else if !bytes.Equal(reference, pixels.Pix) {
			t.Fatal("sixteen-slot skin batch changed the reference image")
		}
	}
}
