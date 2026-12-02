//go:build integration

package scene

import (
	"bytes"
	"encoding/binary"
	"math"
	"os"
	"runtime"
	"testing"

	"github.com/Spelunkern/Shaiya-GX/internal/data/archive"
	"github.com/Spelunkern/Shaiya-GX/internal/platform"
	"github.com/Spelunkern/Shaiya-GX/internal/render"
	"github.com/Spelunkern/Shaiya-GX/internal/render/gl"
)

func TestMapEffectsLoadAndReleaseGL(t *testing.T) {
	if os.Getenv("SHAIYA_TEST_RENDER") != "1" {
		t.Skip("requires GL and original assets")
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	window, err := platform.Open(platform.Config{Title: "world effects", Width: 64, Height: 64, Hidden: true})
	if err != nil {
		t.Fatal(err)
	}
	defer window.Close()
	if err := render.Init(true); err != nil {
		t.Fatal(err)
	}
	arc, err := archive.Open(os.Getenv("SHAIYA_DATA"))
	if err != nil {
		t.Fatal(err)
	}
	defer arc.Close()
	w, err := loadStreamedField(NewAssets(arc), "1")
	if err != nil {
		t.Fatal(err)
	}
	defer w.Close()
	if w.mapFX == nil || len(w.mapFX.instances) == 0 {
		t.Fatal("map effects not indexed")
	}
	s, err := render.NewScene3D()
	if err != nil {
		t.Fatal(err)
	}
	defer s.Delete()
	s.Proj = render.PerspectiveFovLH(math.Pi/4, 1, .1, 1000)
	var target *mapEffect
	for i := range w.mapFX.instances {
		candidate := &w.mapFX.instances[i]
		eye := candidate.position.Add(render.V3{0, 2, -8})
		s.View = render.LookAtLH(eye, candidate.position, render.V3{0, 1, 0})
		w.Update(.2)
		w.DrawMapEffects(s, eye)
		if candidate.instance != nil {
			target = candidate
			break
		}
	}
	if target == nil || target.instance.Time <= 0 {
		t.Fatal("no supported original map effect advanced")
	}
	if len(target.instance.emitters) == 0 || len(target.instance.emitters[0].textures) == 0 {
		t.Fatal("effect has no loaded textures")
	}
	definition := target.instance.emitters[0].definition
	shared := false
	for i := range w.mapFX.library.Effects {
		if definition == &w.mapFX.library.Effects[i] {
			shared = true
			break
		}
	}
	if !shared {
		t.Fatal("world effect did not reuse the parsed library")
	}
	eye := target.position.Add(render.V3{0, 2, -8})
	render.ResetDrawCalls()
	w.Update(.2)
	w.DrawMapEffects(s, eye)
	t.Logf("map effects near sample: %d draw calls", render.DrawCalls())
	previous := -1
	for _, index := range w.mapFX.active {
		if index <= previous || w.mapFX.instances[index].instance == nil {
			t.Fatal("active effects are not in original placement order")
		}
		previous = index
	}
	for i := range w.mapFX.instances {
		present := false
		for _, index := range w.mapFX.active {
			present = present || index == i
		}
		if present != (w.mapFX.instances[i].instance != nil) {
			t.Fatal("active list differs from resident instances")
		}
	}
	draw := func(active bool) []byte {
		gl.Viewport(0, 0, 64, 64)
		gl.DepthMask(true)
		gl.ClearColor(.1, .1, .1, 1)
		gl.Clear(gl.COLOR_BUFFER_BIT | gl.DEPTH_BUFFER_BIT)
		if active {
			w.RenderMapEffects(s)
		} else {
			frustum := render.ViewFrustum(s.View, s.VisibilityProjection())
			var visible []*Effect
			for i := range w.mapFX.instances {
				placed := &w.mapFX.instances[i]
				if placed.instance != nil && render.ClipSphereVisible(s.ClipPlane, placed.position, placed.radius) && frustum.SphereVisible(placed.position, placed.radius) && !s.OccludedSphere(placed.position, placed.radius) {
					visible = append(visible, placed.instance)
				}
			}
			DrawEffects(s, visible)
		}
		pixels := make([]byte, 64*64*4)
		gl.ReadPixels(0, 0, 64, 64, gl.RGBA, gl.UNSIGNED_BYTE, gl.Ptr(&pixels[0]))
		return pixels
	}
	if !bytes.Equal(draw(false), draw(true)) {
		t.Fatal("active effect list changed pixels")
	}
	t.Logf("%d active effects out of %d placements; pixels match full traversal", len(w.mapFX.active), len(w.mapFX.instances))
	// An evicted template must not free a texture still used by a live effect.
	texture := target.instance.emitters[0].textures[0]
	clear(w.mapFX.assets.effectTemplates)
	w.mapFX.trimTextures()
	found := false
	for _, candidate := range w.mapFX.assets.textures {
		if candidate == texture {
			found = true
		}
	}
	if !found {
		t.Fatal("evicted template freed a live effect texture")
	}
	// A reflection camera can retain an effect outside the main camera's
	// residency, and rendering it twice must not advance the simulation.
	w.Update(.2)
	w.PrepareMapEffects(s, target.position.Add(render.V3{10000, 0, 10000}), EffectCamera{Eye: eye, View: s.View, Projection: s.Proj})
	if target.instance == nil {
		t.Fatal("secondary camera did not retain the visible effect")
	}
	if !bytes.Equal(draw(false), draw(true)) {
		t.Fatal("secondary-camera active list changed pixels")
	}
	before := target.instance.Time
	w.RenderMapEffects(s)
	w.RenderMapEffects(s)
	if target.instance.Time != before {
		t.Fatal("repeated camera renders advanced the map effect")
	}
	s.HideMapEffects = true
	w.PrepareMapEffects(s, eye)
	if target.instance != nil || texture.Valid() || len(w.mapFX.assets.textures) != 0 {
		t.Fatal("disabling map effects left their instances or textures resident")
	}
	s.HideMapEffects = false
	w.PrepareMapEffects(s, eye)
	if target.instance == nil {
		t.Fatal("re-enabling map effects did not recreate a visible instance")
	}
	clear(w.mapFX.assets.effectTemplates)
	w.DrawMapEffects(s, target.position.Add(render.V3{10000, 0, 10000}))
	if len(w.mapFX.active) != 0 {
		t.Fatal("active list retained released effects")
	}
	if target.instance != nil {
		t.Fatal("distant effect remained active")
	}
	for _, placement := range w.mapFX.instances {
		if placement.instance != nil {
			t.Fatalf("unexpected live effect after leaving map: sequence=%d radius=%g position=%v", placement.sequence, placement.radius, placement.position)
		}
	}
	if len(w.mapFX.assets.textures) != 0 {
		t.Fatal("unused effect textures were not released")
	}
	if code := gl.GetError(); code != gl.NO_ERROR {
		t.Fatalf("GL error %#x", code)
	}
	t.Logf("indexed %d original map placements, exercised sequence %d", len(w.mapFX.instances), target.sequence)
}

func TestMap67PortalEffectsGL(t *testing.T) {
	testDungeonMapEffectsGL(t, "67", "\xc6\xf7\xc5\xbb", 6, 5) // 포탈
}

func TestMap33WallEffectsGL(t *testing.T) {
	testDungeonMapEffectsGL(t, "33", "\xb4\xf8\xc0\xfc\xc3\xca\xb7\xcf\xb1\xe2\xb5\xd500", 8, 3) // 던전초록기둥00
}

func testDungeonMapEffectsGL(t *testing.T, mapID, sequenceName string, placements, emitters int) {
	t.Helper()
	if os.Getenv("SHAIYA_TEST_RENDER") != "1" {
		t.Skip("requires GL and original assets")
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	const size = 128
	win, err := platform.Open(platform.Config{Title: "Dungeon map effects", Width: size, Height: size, Hidden: true})
	if err != nil {
		t.Fatal(err)
	}
	defer win.Close()
	if err := render.Init(true); err != nil {
		t.Fatal(err)
	}
	arc, err := archive.Open(os.Getenv("SHAIYA_DATA"))
	if err != nil {
		t.Fatal(err)
	}
	defer arc.Close()
	w, err := LoadDungeon(NewAssets(arc), "world/"+mapID+".wld")
	if err != nil {
		t.Fatal(err)
	}
	defer w.Close()
	if w.mapFX == nil {
		t.Fatal("dungeon did not load its effect library")
	}
	s, err := render.NewScene3D()
	if err != nil {
		t.Fatal(err)
	}
	defer s.Delete()
	s.Proj = render.PerspectiveFovLH(math.Pi/4, 1, .1, 25)
	gl.Viewport(0, 0, size, size)
	frame := func() []byte {
		pixels := make([]byte, size*size*4)
		gl.ReadPixels(0, 0, size, size, gl.RGBA, gl.UNSIGNED_BYTE, gl.Ptr(&pixels[0]))
		return pixels
	}

	matched := 0
	for i := range w.mapFX.instances {
		placed := &w.mapFX.instances[i]
		if w.mapFX.library.Sequences[placed.sequence].Name != sequenceName {
			continue
		}
		matched++
		eye := placed.position.Add(render.V3{-7, 2, -6})
		look := placed.position.Add(render.V3{0, 1, 0})
		s.View = render.LookAtLH(eye, look, render.V3{0, 1, 0})
		for range 6 {
			w.Update(.2)
			w.PrepareMapEffects(s, eye)
		}
		if placed.instance == nil || len(placed.instance.emitters) != emitters {
			t.Errorf("effect at %v did not load all %d emitters", placed.position, emitters)
			continue
		}
		gl.DepthMask(true)
		gl.ClearColor(.1, .1, .1, 1)
		gl.Clear(gl.COLOR_BUFFER_BIT | gl.DEPTH_BUFFER_BIT)
		before := frame()
		placed.instance.Draw(s)
		if bytes.Equal(before, frame()) {
			t.Errorf("effect at %v produced no visible pixels", placed.position)
		}
	}
	if matched != placements {
		t.Fatalf("found %d placements, want %d", matched, placements)
	}
	if code := gl.GetError(); code != gl.NO_ERROR {
		t.Fatalf("dungeon effect GL error %#x", code)
	}
}

func TestPreviewEffectCatalogAndTransformGL(t *testing.T) {
	if os.Getenv("SHAIYA_TEST_RENDER") != "1" {
		t.Skip("requires GL and original assets")
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	win, err := platform.Open(platform.Config{Width: 128, Height: 128, Hidden: true})
	if err != nil {
		t.Fatal(err)
	}
	defer win.Close()
	if err := render.Init(false); err != nil {
		t.Fatal(err)
	}
	arc, err := archive.Open(os.Getenv("SHAIYA_DATA"))
	if err != nil {
		t.Fatal(err)
	}
	defer arc.Close()
	assets := NewAssets(arc)
	ghost, err := assets.BuildMapEffectPreview("world.eft", 219)
	if err != nil || ghost == nil {
		t.Fatalf("native placement preview: %v", err)
	}
	if _, err := assets.BuildMapEffectPreview("world.eft", 10000); err == nil {
		t.Fatal("out-of-range preview was accepted")
	}
	raw, err := arc.ReadFile("world/19.wld")
	if err != nil {
		t.Fatal(err)
	}
	w, err := LoadWorldLayout(assets, "19", raw, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer w.Close()
	draft := bytes.Clone(raw)
	off := bytes.Index(draft, []byte("world.eft\x00"))
	if off < 0 || w.mapFX == nil || len(w.WLD.Effects) == 0 {
		t.Fatal("expected the consolidated WLD effect table")
	}
	fx := w.mapFX
	placement := &fx.instances[1]
	instance, err := loadEffectLibrary(fx.assets, fx.file, placement.sequence, fx.library)
	if err != nil {
		t.Fatal(err)
	}
	placement.instance = instance
	x := w.WLD.Effects[0].Pos[0] + 8
	binary.LittleEndian.PutUint32(draft[off+260:], math.Float32bits(x))
	stream := w.stream
	if applied, err := w.UpdateLayoutEnvironment(assets, draft, nil); err != nil || !applied {
		t.Fatalf("could not edit effects in place: %v", err)
	}
	if w.stream != stream || w.WLD.Effects[0].Pos[0] != x || w.mapFX.instances[0].position[0] != x {
		t.Fatal("effect transform did not reach the resident scene")
	}
	if w.mapFX != fx || w.mapFX.instances[1].instance != instance {
		t.Fatal("editing one effect discarded an unchanged resident effect")
	}
}
