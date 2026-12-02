//go:build integration && gx_bgfx && cgo && (windows || darwin || (linux && !x11 && !wayland))

package app

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"math"
	"os"
	"runtime"
	"testing"

	"github.com/Spelunkern/Shaiya-GX/internal/bgfxgpu"
	"github.com/Spelunkern/Shaiya-GX/internal/data/archive"
	"github.com/Spelunkern/Shaiya-GX/internal/game"
	"github.com/Spelunkern/Shaiya-GX/internal/platform"
	"github.com/Spelunkern/Shaiya-GX/internal/proto"
	"github.com/Spelunkern/Shaiya-GX/internal/render"
	"github.com/Spelunkern/Shaiya-GX/internal/renderapi"
	"github.com/Spelunkern/Shaiya-GX/internal/scene"
	"github.com/Spelunkern/Shaiya-GX/internal/ui"
)

func TestAppInterfaceWithBGFX(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	exe, data := os.Getenv("GX_BGFX_TEST_EXE"), os.Getenv("SHAIYA_DATA")
	if exe == "" || data == "" {
		t.Skip("requires the local game assets and BGFX shaders")
	}
	arc, err := archive.OpenDirectory(data)
	if err != nil {
		t.Fatal(err)
	}
	defer arc.Close()
	backend, err := renderapi.Load(exe, runtime.GOOS)
	if err != nil {
		t.Fatal(err)
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	window, err := platform.Open(platform.Config{Title: "GX shared UI test", Width: 1024, Height: 768, Hidden: true, NoClientAPI: true})
	if err != nil {
		t.Fatal(err)
	}
	defer window.Close()
	device, err := bgfxgpu.Open(window, backend, false)
	if err != nil {
		t.Fatal(err)
	}
	defer device.Close()
	vs, fs, err := bgfxgpu.LoadShaders(exe, backend, "sprite")
	if err != nil {
		t.Fatal(err)
	}
	painter, err := device.NewUI(vs, fs)
	if err != nil {
		t.Fatal(err)
	}
	meshVS, meshFS, err := bgfxgpu.LoadShaders(exe, backend, "mesh")
	if err != nil {
		t.Fatal(err)
	}
	models, err := device.NewStaticModels(meshVS, meshFS)
	if err != nil {
		t.Fatal(err)
	}
	defer models.Close()
	particleVS, particleFS, err := bgfxgpu.LoadShaders(exe, backend, "particles")
	if err != nil {
		t.Fatal(err)
	}
	particles, err := device.NewParticleBatches(particleVS, particleFS)
	if err != nil {
		t.Fatal(err)
	}
	defer particles.Close()
	backdrop, err := device.LoadLoginBackdrop(arc)
	if err != nil {
		t.Fatal(err)
	}
	defer backdrop.Close()
	pickVS, pickFS, err := bgfxgpu.LoadShaders(exe, backend, "pick")
	if err != nil {
		t.Fatal(err)
	}
	picker, err := device.NewDepthPicker(pickVS, pickFS)
	if err != nil {
		t.Fatal(err)
	}
	defer picker.Close()
	depth := bgfxgpu.NewSpriteDepth(painter, picker)
	effects, err := device.NewEffects(arc)
	if err != nil {
		t.Fatal(err)
	}
	defer effects.Close()
	a := &App{
		arc: arc, assets: scene.NewPortableEffectAssets(arc, effects.Texture), cache: make(map[string]*render.Texture),
		deviceAPI: "BGFX / " + device.Backend(),
		uploadUI:  painter.Upload, uploadUIWrapped: painter.UploadWrapped, sprites: render.NewDeviceSprites(painter, depth),
	}
	defer a.sprites.Delete()
	if _, err := a.initialize(a.cfg, arc); err != nil {
		t.Fatal(err)
	}
	defer func() {
		for _, texture := range a.cache {
			texture.Delete()
		}
		for _, texture := range a.performance.systemIcons {
			texture.Delete()
		}
		a.white.Delete()
		a.font.Delete()
		a.chatTextFont.Delete()
		a.tooltipFont.Delete()
		a.tooltipHeadingFont.Delete()
		a.hud.NumberFont.Delete()
	}()
	w, h := window.GetFramebufferSize()
	a.login.ID.Text, a.login.Focus = "", 0
	a.Update(&platform.Input{Chars: []rune("Fixture"), Keys: []platform.Key{platform.KeyTab}}, w, h, 1.0/60)
	if a.login.ID.Text != "Fixture" || a.login.Focus != 1 {
		t.Fatalf("original login input did not update the App: ID=%q, focus=%d", a.login.ID.Text, a.login.Focus)
	}
	capture := device.CaptureReadback()
	defer capture.Close()
	read := func() *render.CapturedFrame {
		t.Helper()
		if err := painter.Err(); err != nil {
			t.Fatal(err)
		}
		if err := capture.Start(w, h); err != nil {
			t.Fatal(err)
		}
		frame, err := capture.Finish()
		if err != nil {
			t.Fatal(err)
		}
		if frame == nil {
			t.Fatal("BGFX returned no frame")
		}
		return frame
	}
	begin := func() {
		t.Helper()
		if !device.BeginFrame(0x263b56ff, true) {
			t.Fatal("BGFX framebuffer is unavailable")
		}
	}
	begin()
	a.drawInterface(w, h)
	loginFrame := read().Image()
	clear := color.NRGBA{R: 0x26, G: 0x3b, B: 0x56, A: 255}
	var drawn int
	for y := h / 3; y < h; y++ {
		for x := w / 4; x < 3*w/4; x++ {
			if loginFrame.NRGBAAt(x, y) != clear {
				drawn++
			}
		}
	}
	if drawn < 1000 {
		t.Fatalf("BGFX did not draw the login form over the cleared frame (%d pixels)", drawn)
	}
	begin()
	motion := scene.NewLoginMotion()
	motion.Camera.Skip()
	err = a.drawDeviceLogin(&motion, w, h, func(motion scene.LoginMotion, aspect float32, dt float64) error {
		return backdrop.Draw(device, models, particles, motion, aspect, dt)
	})
	if err != nil {
		t.Fatal(err)
	}
	sceneFrame := read().Image()
	var scenePixels int
	for y := h / 4; y < 2*h/3; y++ {
		for x := 0; x < w/4; x++ {
			pixel := sceneFrame.NRGBAAt(x, y)
			if pixel != loginFrame.NRGBAAt(x, y) && pixel != (color.NRGBA{A: 255}) {
				scenePixels++
			}
		}
	}
	if scenePixels < 1000 {
		t.Fatalf("BGFX did not present the login backdrop with the App UI (%d pixels)", scenePixels)
	}
	stage, err := device.LoadMapScene(arc, exe, backend, "select_a")
	if err != nil {
		t.Fatal(err)
	}
	defer stage.Close()
	a.state = game.New()
	a.state.Phase, a.screen = game.PhaseCharSelect, screenCharacters
	a.chars.SetChars(map[uint8]proto.CharacterSlot{0: {ID: 7, Name: "Fixture", Level: 1}})
	a.chars.Selected = 0
	var character *bgfxgpu.Character
	defer func() { character.Close() }()
	begin()
	err = a.drawDeviceSelection(w, h, stage.Height, func(eye, target render.V3, aspect float32, drawActor func() error) error {
		light := render.V3{-.513, -1, .858}
		return stage.DrawPreview(device, models.WithPlacementLight(light), particles, eye, target, aspect, a.frameDT, a.frameDT, drawActor)
	}, func(pose *scene.Character, ap scene.Appearance, matrix render.M4) error {
		var err error
		character, err = device.BindCharacter(a.assets, ap, pose)
		if err != nil {
			return err
		}
		return character.DrawPreview(models, matrix, render.V3{-.513, -1, .858})
	})
	if err != nil {
		t.Fatal(err)
	}
	if character == nil || character.Pose != a.actor || a.actorID != 7 {
		t.Fatal("selection did not draw the App's selected character pose")
	}
	lo, hi := character.DrawnBounds()
	if hi[1]-lo[1] < .1 {
		t.Fatalf("selection actor submitted no posed geometry: %v to %v", lo, hi)
	}
	selection := read().Image()
	var changed int
	for y := h / 3; y < 2*h/3; y++ {
		for x := w / 3; x < 2*w/3; x++ {
			if selection.NRGBAAt(x, y) != sceneFrame.NRGBAAt(x, y) {
				changed++
			}
		}
	}
	if changed < 1000 {
		t.Fatalf("selection did not replace the login frame (%d pixels)", changed)
	}

	creation, err := device.LoadMapScene(arc, exe, backend, "Login")
	if err != nil {
		t.Fatal(err)
	}
	defer creation.Close()
	a.creating = true
	a.create.Draft = proto.NewCharacter{Height: 2}
	begin()
	err = a.drawDeviceCreation(w, h, func(eye, target render.V3, aspect float32, drawActor func() error) error {
		return creation.DrawPreview(device, models.WithPlacementLight(render.V3{-.513, -1, .858}), particles, eye, target, aspect, a.frameDT, a.frameDT, drawActor)
	}, func(pose *scene.Character, ap scene.Appearance, aspect, fov float32) (float32, float32, error) {
		character.Close()
		var err error
		character, err = device.BindCharacter(a.assets, ap, pose)
		if err != nil {
			return 0, 0, err
		}
		center, distance := character.PortraitFrame(aspect, fov)
		return center, distance, nil
	}, func(pose *scene.Character, ap scene.Appearance, matrix render.M4) error {
		if pose != a.createActor || character.Pose != pose || ap.Height != 2 {
			t.Fatal("creation did not retain the original draft pose")
		}
		return character.DrawPreview(models, matrix, render.V3{-.513, -1, .858})
	})
	if err != nil {
		t.Fatal(err)
	}
	lo, hi = character.DrawnBounds()
	if hi[1]-lo[1] < .1 {
		t.Fatalf("creation actor submitted no posed geometry: %v to %v", lo, hi)
	}
	read()

	field, err := device.LoadMapScene(arc, exe, backend, "1")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { field.Close() }()
	a.state = game.New()
	a.state.Phase, a.state.MapID = game.PhaseInWorld, 1
	a.state.SelfID = 7
	a.state.Slots[0] = proto.CharacterSlot{ID: 7, Name: "Fixture", Level: 1, Height: 3}
	a.worldCharacterFactory = func(ap scene.Appearance, clip string) (*scene.Character, error) {
		return scene.NewCharacterPoseForClip(a.assets, ap, clip)
	}
	a.state.Self.X, a.state.Self.Y, a.state.Self.Z = 578, 78, 1762
	var loaded bool
	a.loadMap = func(id uint16) (*scene.World, error) {
		if id != 1 {
			return nil, fmt.Errorf("unexpected map %d", id)
		}
		loaded = true
		return field.Physics(a.assets)
	}
	a.enterWorld()
	if !loaded || a.wv == nil || a.wv.world == nil {
		t.Fatal("App did not enter the map through the device map loader")
	}
	defer a.wv.world.Close()
	physics := a.wv.world
	if !physics.HasTerrain() || !physics.HasPlayerCollision() {
		t.Fatal("device map is missing the shared terrain and collision state")
	}
	x, z := a.wv.pos[0], a.wv.pos[2]
	if got, want := physics.Height(x, z), field.Height(x, z); got != want {
		t.Fatalf("renderer and App terrain diverged at the spawn point: got %v, want %v", got, want)
	}

	character.Close()
	character = nil
	a.state.Entities[8] = &game.Entity{
		ID: 8, Kind: game.KindUser, X: x + 2, Y: a.wv.pos[1], Z: z,
		Shape: &proto.UserShape{ID: 8, Name: "Nearby", Height: 2},
	}
	a.state.Entities[9] = &game.Entity{ID: 9, Kind: game.KindMob, TypeID: 2009, X: x + 3, Y: a.wv.pos[1], Z: z}
	a.state.Entities[10] = &game.Entity{ID: 10, Kind: game.KindNpc, NpcType: 1, TypeID: 6, X: x - 3, Y: a.wv.pos[1], Z: z}
	var remote *bgfxgpu.Character
	defer func() { remote.Close() }()
	sceneSamples := sceneSampleCount(device.SceneMSAASamples())
	t.Logf("world depth and water test scene samples: %d", sceneSamples)
	worldTarget, err := device.NewSceneTarget(w, h, sceneSamples)
	if err != nil {
		t.Fatal(err)
	}
	defer worldTarget.Close()
	a.portraitCapture = func(ap scene.Appearance, view, projection render.M4) (*render.Texture, error) {
		portrait, err := device.NewPortraitTarget()
		if err != nil {
			return nil, err
		}
		body, err := device.LoadCharacter(a.assets, ap)
		if err == nil {
			defer body.Close()
			err = models.DrawPortrait(portrait, body, view, projection)
		}
		if err != nil {
			portrait.Close()
			return nil, err
		}
		return portrait.SnapshotTexture(), nil
	}
	defer func() { a.wv.portrait.Delete() }()
	var equipment *bgfxgpu.RenderTarget
	defer func() { equipment.Close() }()
	a.inventoryCapture = func(pose *scene.Character, ap scene.Appearance, dt float32, x, y, width, height int) error {
		var err error
		equipment, err = device.NewRenderTarget(width, height)
		if err != nil {
			return err
		}
		actor, err := device.BindCharacter(a.assets, ap, pose)
		if err != nil {
			return err
		}
		defer actor.Close()
		if err := models.DrawEquipment(equipment, actor, ap.HeightScale(), dt); err != nil {
			return err
		}
		painter.DrawTransparentTarget(equipment, float32(x), float32(y), float32(width), float32(height))
		return painter.Err()
	}
	a.inventory.open, a.inventory.bag = true, 1
	a.screen = screenWorld
	a.creating = false
	begin()
	device.BindWorldTarget(worldTarget, 0x000000ff)
	depth.SetWorldTarget(worldTarget)
	creatures := make(map[*scene.CreatureActor]*bgfxgpu.Character)
	defer func() {
		for _, body := range creatures {
			body.Close()
		}
	}()
	cameraEye, cameraTarget := a.wv.renderCamera()
	a.scene3d = &render.Scene3D{
		View: render.LookAtLH(cameraEye, cameraTarget, render.V3{0, 1, 0}),
		Proj: render.PerspectiveFovLH(nativeWorldFOV, projectionAspect(w, h), .1, 400),
	}
	ground := a.wv.pos.Add(render.V3{2, 0, 0})
	ground[1] = physics.Height(ground[0], ground[2])
	px, py, _, visible := projectLabel(ground, a.scene3d.View.Mul(a.scene3d.Proj), w, h)
	if !visible {
		t.Fatal("click-to-move fixture is outside the BGFX scene camera")
	}
	a.moveToGround(&platform.Input{MouseX: px, MouseY: py, Clicked: true}, w, h)
	if !a.wv.travel || a.wv.destination.Sub(ground).Len() > 1 ||
		a.wv.travelEffect == nil || a.wv.travelEffect.Origin != a.wv.destination {
		t.Fatalf("ground click did not anchor the BGFX marker to the selected floor: %v", a.wv.destination)
	}
	a.frameDT = .2
	var markerPackets int
	var worldFrame render.WorldFrame
	err = a.drawDeviceWorld(w, h, func(frame render.WorldFrame, drawActors func() error) error {
		worldFrame = frame
		if a.scene3d.View != frame.View || a.scene3d.Proj != frame.Projection || a.scene3d.SkyProj != frame.SkyProjection {
			t.Fatal("the scene and HUD cameras diverged before the first draw")
		}
		return field.DrawWorld(device, models, particles, frame, func() error {
			if err := drawActors(); err != nil {
				return err
			}
			return a.drawDeviceWorldEffects(func(group actorEffectSubmit) error {
				return effects.Submit(models, particles, func(submit func(scene.EffectPacket) error) error {
					return group(frame.View, func(packet scene.EffectPacket) error {
						markerPackets++
						return submit(packet)
					})
				})
			})
		}, nil, nil)
	}, func(pose *scene.Character, ap scene.Appearance, ambient float32) error {
		dst := &character
		if pose != a.wv.self {
			cached := a.wv.actors[8]
			if cached == nil || cached.character != pose {
				t.Fatal("device world received an actor unrelated to the App")
			}
			dst = &remote
		}
		var err error
		*dst, err = device.BindCharacter(a.assets, ap, pose)
		if err != nil {
			return err
		}
		return (*dst).DrawWorldPose(models, ambient)
	}, func(pose *scene.CreatureActor, _ *scene.Effect) error {
		body, err := device.LoadCreature(a.assets, pose)
		if err != nil {
			return err
		}
		creatures[pose] = body
		return body.DrawWorldPose(models, scene.CharacterAmbient)
	})
	if err != nil {
		t.Fatal(err)
	}
	if markerPackets == 0 {
		t.Fatal("click-to-move effect submitted no BGFX particles")
	}
	if character == nil || remote == nil {
		t.Fatal("world frame did not submit both player poses")
	}
	if len(creatures) != 2 || creatures[a.wv.npcs[10].actor] == nil || creatures[a.wv.mobs[9].actor] == nil {
		t.Fatal("device world did not submit the NPC and monster owned by App")
	}
	lo, hi = character.DrawnBounds()
	if hi[1]-lo[1] < .1 || lo[0] < x-5 || hi[0] > x+5 {
		t.Fatalf("world actor submitted incorrect geometry at spawn: %v to %v", lo, hi)
	}
	drawnLo, drawnHi := remote.DrawnBounds()
	pose := a.wv.actors[8].character
	lo, hi, valid := pose.WorldBounds()
	for axis := range 3 {
		if !valid || lo[axis] > drawnLo[axis] || hi[axis] < drawnHi[axis] {
			t.Fatalf("shared target bounds %v to %v do not enclose the rendered player %v to %v", lo, hi, drawnLo, drawnHi)
		}
	}
	direction := drawnLo.Add(drawnHi).Scale(.5).Sub(worldFrame.Eye).Norm()
	if _, hit := characterRayHit(pose, worldFrame.Eye, direction); !hit {
		t.Fatal("shared combat picker missed the drawn BGFX player")
	}
	for _, actor := range []*scene.Character{pose, a.wv.npcs[10].actor.Character, a.wv.mobs[9].actor.Character} {
		if anchor, valid := actor.NameAnchor(); !valid || anchor[1] <= actor.World[13] {
			t.Fatalf("rendered actor has no valid name anchor: %v", anchor)
		}
	}
	painter.DrawTarget(worldTarget, 0, 0, float32(w), float32(h))
	a.drawInterface(w, h)
	if a.graphicsAPI() != "BGFX / "+device.Backend() {
		t.Fatal("shared HUD did not select the active BGFX statistics and API")
	}
	if portrait := a.wv.portrait; portrait == nil || portrait.W != 384 || portrait.H != 384 {
		t.Fatal("world HUD did not produce the native BGFX portrait")
	}
	if equipment == nil || a.inventory.preview == nil {
		t.Fatal("opening the original inventory did not display its BGFX equipment actor")
	}
	fieldFrame := read().Image()
	var fieldPixels int
	for y := h / 3; y < 2*h/3; y++ {
		for x := w / 3; x < 2*w/3; x++ {
			pixel := fieldFrame.NRGBAAt(x, y)
			if pixel != clear && pixel != (color.NRGBA{A: 255}) {
				fieldPixels++
			}
		}
	}
	if fieldPixels < 1000 {
		t.Fatalf("world scene missing terrain or models (%d pixels)", fieldPixels)
	}

	drawInventory := func() *image.NRGBA {
		t.Helper()
		begin()
		a.sprites.Begin(w, h)
		a.drawInventory(w, h)
		a.sprites.End()
		return read().Image()
	}
	beforeDrag := drawInventory()
	oldX, oldY := a.inventoryUI.Origin(w, h)
	const left, top = 220, 140
	pressed := a.worldControls(&platform.Input{MouseX: oldX + 50, MouseY: oldY + 15, Pressed: true, MouseDown: true}, w, h)
	moved := a.worldControls(&platform.Input{MouseX: left + 50, MouseY: top + 15, MouseDown: true}, w, h)
	released := a.worldControls(&platform.Input{MouseX: left + 50, MouseY: top + 15, Clicked: true}, w, h)
	newX, newY := a.inventoryUI.Origin(w, h)
	if newX != left || newY != top || pressed.Pressed || moved.MouseDown || released.Clicked || a.windowDrag.position != nil {
		t.Fatalf("BGFX inventory drag moved to (%d, %d) or leaked input", newX, newY)
	}
	afterDrag := drawInventory()
	var titlePixels int
	for y := 8; y < 25; y++ {
		for x := 35; x < 140; x++ {
			pixel := beforeDrag.NRGBAAt(oldX+x, oldY+y)
			if pixel != clear && afterDrag.NRGBAAt(newX+x, newY+y) == pixel && afterDrag.NRGBAAt(oldX+x, oldY+y) == clear {
				titlePixels++
			}
		}
	}
	if titlePixels < 500 {
		t.Fatalf("the original inventory title did not follow the BGFX drag (%d pixels)", titlePixels)
	}

	shadowVS, shadowFS, err := bgfxgpu.LoadShaders(exe, backend, "shadow")
	if err != nil {
		t.Fatal(err)
	}
	shadow, err := device.NewSelfShadow(shadowVS, shadowFS)
	if err != nil {
		t.Fatal(err)
	}
	defer shadow.Close()
	drawShadowFrame := func(slot int) []byte {
		t.Helper()
		begin()
		device.BindWorldTarget(worldTarget, 0x000000ff)
		frame := worldFrame
		frame.DT, frame.MapEffects, frame.WaterEffects = 0, false, false
		err := field.DrawWorld(device, models, particles, frame, func() error {
			switch {
			case slot == 0:
				return shadow.DrawWorldPose(models, character, scene.CharacterAmbient, physics)
			case slot > 0:
				return shadow.DrawOtherActor(models, character, scene.CharacterAmbient, physics, slot)
			}
			return character.DrawWorldPose(models, scene.CharacterAmbient)
		}, nil, nil)
		if err != nil {
			t.Fatal(err)
		}
		painter.DrawTarget(worldTarget, 0, 0, float32(w), float32(h))
		painter.Flush()
		return read().Image().Pix
	}
	lit, shaded := drawShadowFrame(-1), drawShadowFrame(0)
	if other := drawShadowFrame(1); !bytes.Equal(shaded, other) {
		t.Fatal("nearby actor shadow differs from the local shadow for the same pose")
	}
	var darker int
	for i := 0; i < len(lit); i += 4 {
		if shaded[i] < lit[i] && shaded[i+1] <= lit[i+1] && shaded[i+2] <= lit[i+2] {
			darker++
		}
	}
	if darker < 10 {
		t.Fatalf("projected character silhouette did not darken the scene (%d pixels)", darker)
	}

	lightImage := a.assets.Texture("interface/cl.png")
	if lightImage == nil {
		t.Fatal("personal light texture is missing")
	}
	light, ok := lightImage.Resource().(*bgfxgpu.Texture)
	if !ok {
		t.Fatal("personal light texture is not owned by BGFX")
	}
	field.SetTerrainHalo(light, a.wv.visualPosition())
	lightOn := drawShadowFrame(-1)
	field.SetTerrainHalo(nil, render.V3{})
	var illuminated int
	for i := 0; i < len(lit); i += 4 {
		if lightOn[i] > lit[i] && lightOn[i+1] >= lit[i+1] && lightOn[i+2] >= lit[i+2] {
			illuminated++
		}
	}
	if illuminated < 10 {
		t.Fatalf("personal light failed to illuminate the terrain (%d pixels)", illuminated)
	}

	// UI picking can report virtual coordinates while the depth pass uses
	// the smaller physical framebuffer.
	depth.QueuePointer(3*w/2, h, 2*w, 2*h)
	for range 6 {
		begin()
		device.BindWorldTarget(worldTarget, 0x000000ff)
		a.sprites.CaptureNameDepth(w, h)
		device.EndFrame()
	}
	if !a.sprites.NameHoverVisibleAt(3*w/2, h, 2*w, 2*h, 0) {
		t.Fatal("the first pick did not find the prefetched virtual pointer depth")
	}

	a.state.Transforms = map[uint32]uint16{8: 2009}
	var forms int
	err = a.drawDeviceWorld(w, h, func(_ render.WorldFrame, drawActors func() error) error {
		return drawActors()
	}, func(*scene.Character, scene.Appearance, float32) error {
		return nil
	}, func(body *scene.CreatureActor, _ *scene.Effect) error {
		if form := a.wv.transforms[8]; form != nil && form.actor == body {
			forms++
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if !a.wv.actors[8].character.Hidden || forms != 1 {
		t.Fatal("the shared transformation did not replace the player's visible body")
	}
	delete(a.state.Transforms, 8)
	a.prepareTransforms()
	if a.wv.actors[8].character.Hidden {
		t.Fatal("the player body stayed hidden after the transformation ended")
	}

	var pool render.V3
	for x := float32(20); x < float32(physics.WLD.MapSize)-20 && pool[1] == 0; x += 10 {
		for z := float32(20); z < float32(physics.WLD.MapSize)-20; z += 10 {
			if floor, deep := physics.WaterFloor(x, z); deep && floor < -8 && physics.Height(x, z+10) < -8 {
				pool = render.V3{x, -2, z}
				break
			}
		}
	}
	fog, submerged := physics.UnderwaterFogAt(pool)
	if !submerged {
		t.Fatal("map has no deep water sample for the BGFX capture")
	}
	drawWater := func(eye, target render.V3, enabled, avatar bool, captureEffects func(render.M4) error) []byte {
		t.Helper()
		frame := worldFrame
		frame.Eye, frame.View = eye, render.LookAtLH(eye, target, render.V3{0, 1, 0})
		frame.WaterEffects, frame.MapEffects, frame.DT = enabled, false, 0
		frame.Fog, frame.Underwater = physics.UnderwaterFogAt(eye)
		if frame.Underwater {
			frame.Fog, frame.FogStart, frame.FogEnd = fog, 5, 65
		} else {
			frame.Fog, frame.FogStart, frame.FogEnd = frame.SurfaceFog, frame.SurfaceFogStart, frame.SurfaceFogEnd
		}
		begin()
		device.BindWorldTarget(worldTarget, 0x000000ff)
		if err := field.DrawWorld(device, models, particles, frame, func() error {
			if avatar {
				return character.DrawReflection(models, scene.CharacterAmbient)
			}
			return nil
		}, nil, captureEffects); err != nil {
			t.Fatal(err)
		}
		reflected := device.WaterReflectionTarget() != nil
		if reflected != (enabled && !frame.Underwater) {
			t.Fatalf("reflection target state = %v, water enabled = %v, submerged = %v", reflected, enabled, frame.Underwater)
		}
		painter.DrawTarget(worldTarget, 0, 0, float32(w), float32(h))
		painter.Flush()
		return read().Image().Pix
	}
	imagesDiffer := func(a, b []byte) bool {
		for i, value := range a {
			delta := int(value) - int(b[i])
			if delta < -1 || delta > 1 {
				return true
			}
		}
		return false
	}

	eye := pool.Add(render.V3{0, 4, 0})
	surface := eye.Add(render.V3{0, -2, 6})
	originalWorld := character.Pose.World
	character.Pose.World = render.Identity()
	character.Pose.World[12], character.Pose.World[13], character.Pose.World[14] = pool[0], .1, pool[2]+4
	// BGFX OpenGL's MSAA resolve can round a few channels by one level.
	if !imagesDiffer(drawWater(eye, surface, true, false, nil), drawWater(eye, surface, true, true, nil)) {
		t.Fatal("the first-person avatar did not affect the reflected water image")
	}
	if imagesDiffer(drawWater(eye, surface, false, false, nil), drawWater(eye, surface, false, true, nil)) {
		t.Fatal("the first-person avatar leaked into the main view with water effects disabled")
	}
	a.wv.destination = pool.Add(render.V3{0, 2.1, 4})
	a.startTravelEffect()
	a.wv.travelEffect.Update(.2)
	var reflectedPackets int
	captureMarker := func(view render.M4) error {
		return a.drawDeviceWorldEffects(func(group actorEffectSubmit) error {
			return effects.Submit(models, particles, func(submit func(scene.EffectPacket) error) error {
				return group(view, func(packet scene.EffectPacket) error {
					reflectedPackets++
					return submit(packet)
				})
			})
		})
	}
	withoutMarker := drawWater(eye, surface, true, false, nil)
	withMarker := drawWater(eye, surface, true, false, captureMarker)
	if reflectedPackets == 0 || !imagesDiffer(withoutMarker, withMarker) {
		t.Fatal("the click-to-move effect did not reach the water reflection")
	}

	character.Pose.World = originalWorld
	target := pool.Add(render.V3{0, 3, 6})
	if !imagesDiffer(drawWater(pool, target, true, false, nil), drawWater(pool, target, false, false, nil)) {
		t.Fatal("enabling the BGFX water pass did not change the submerged view")
	}

	// Exercise the shared movement controller against the map's actual water.
	a.wv.travel = false
	a.wv.pos = render.V3{pool[0], scene.SwimSurfaceY, pool[2]}
	a.wv.eye = a.wv.pos.Add(render.V3{0, .6, 0})
	a.wv.facing = render.V3{0, 0, 1}
	a.wv.firstPerson, a.wv.firstDirection = true, render.V3{0, -1, 1}.Norm()
	a.stepWorld(&platform.Input{Down: "W"}, .1, true)
	depthY := a.wv.pos[1]
	if depthY >= scene.SwimSurfaceY-.01 {
		t.Fatalf("forward with the camera pointed down did not dive: y=%v", depthY)
	}
	a.stepWorld(&platform.Input{Space: true}, .1, true)
	if a.wv.pos[1] <= depthY || a.wv.pos[1] > scene.SwimSurfaceY {
		t.Fatalf("manual ascent from y=%v reached y=%v", depthY, a.wv.pos[1])
	}

	// The original skinner keeps clockwise fronts on opaque creature armor.
	mesh, err := device.NewMesh([]render.Vertex{
		{Pos: render.V3{-.75, -.5, 1}}, {Pos: render.V3{-.75, .5, 1}}, {Pos: render.V3{-.25, -.5, 1}},
		{Pos: render.V3{.25, -.5, 1}}, {Pos: render.V3{.75, -.5, 1}}, {Pos: render.V3{.25, .5, 1}},
	}, []uint32{0, 1, 2, 3, 4, 5})
	if err != nil {
		t.Fatal(err)
	}
	defer mesh.Close()
	begin()
	device.SetWorldCamera(render.Identity(), render.PerspectiveFovLH(1.5707963, 1, .1, 10))
	texture, ok := a.white.Resource().(*bgfxgpu.Texture)
	if !ok {
		t.Fatal("test white texture is not owned by BGFX")
	}
	if err := models.Draw(mesh, bgfxgpu.StaticMaterial{Texture: texture, Unlit: true, CullBack: true}, render.Identity()); err != nil {
		t.Fatal(err)
	}
	winding := read().Image()
	if left, right := winding.NRGBAAt(w/5, h*5/8), winding.NRGBAAt(w*7/10, h*5/8); left.R < 240 || right != clear {
		t.Fatalf("clockwise creature face = %v, culled reverse face = %v", left, right)
	}

	// World alpha stays opaque even when an EFT layer writes zero alpha.
	begin()
	device.SetWorldCamera(render.Identity(), render.PerspectiveFovLH(1.5707963, 1, .1, 10))
	quad := []render.Vertex{
		{Pos: render.V3{-.5, -.5, 1}}, {Pos: render.V3{-.5, .5, 1}},
		{Pos: render.V3{.5, .5, 1}}, {Pos: render.V3{.5, -.5, 1}},
	}
	indices := []uint32{0, 1, 2, 0, 2, 3}
	if err := models.DrawEffectMesh(quad, indices, texture, [4]float32{1, 1, 1, 0}, 1, 0); err != nil {
		t.Fatal(err)
	}
	if err := models.DrawEffectMesh(quad, indices, texture, [4]float32{0, 0, 1, 1}, 6, 0); err != nil {
		t.Fatal(err)
	}
	if pixel := read().Image().NRGBAAt(w/2, h/2); pixel.B < 240 || pixel.R > 5 {
		t.Fatalf("EFT destination alpha was not opaque: %v", pixel)
	}

	// The two authored cross-fades use opposite source and destination weights.
	for _, tc := range []struct {
		source int32
		red    uint8
		blue   uint8
	}{{11, 64, 191}, {12, 191, 64}} {
		begin()
		device.SetWorldCamera(render.Identity(), render.PerspectiveFovLH(1.5707963, 1, .1, 10))
		if err := models.DrawEffectMesh(quad, indices, texture, [4]float32{0, 0, 1, 1}, 1, 0); err != nil {
			t.Fatal(err)
		}
		if err := models.DrawEffectMesh(quad, indices, texture, [4]float32{1, 0, 0, .25}, tc.source, 0); err != nil {
			t.Fatal(err)
		}
		pixel := read().Image().NRGBAAt(w/2, h/2)
		if math.Abs(float64(pixel.R)-float64(tc.red)) > 1 || math.Abs(float64(pixel.B)-float64(tc.blue)) > 1 {
			t.Errorf("EFT source blend %d: got %v, want red=%d blue=%d", tc.source, pixel, tc.red, tc.blue)
		}
	}

	t.Setenv("GX_CONFIG_DIR", t.TempDir())
	var appliedVSync bool
	client, renderer, err := NewBGFX(Config{SetVSync: func(enabled bool) {
		appliedVSync = enabled
		device.SetVSync(enabled)
	}}, arc, device, exe, backend)
	if err != nil {
		t.Fatal(err)
	}
	defer renderer.Close()
	defer client.Close()
	missingAppearance := scene.Appearance{Race: 0, Job: 3, Height: 2, Helmet: -1}
	missingPose, _ := scene.NewCharacterPoseForClip(client.assets, missingAppearance, "000_normal")
	for range 2 {
		actor, err := renderer.actor(missingPose, missingAppearance)
		if err != nil || actor != nil || !renderer.drawn[missingPose] {
			t.Fatalf("missing local actor geometry interrupted rendering: actor=%v, err=%v", actor, err)
		}
	}

	settings := &client.gameMenu.Settings
	settings.Details, settings.Glow, settings.Brightness, settings.AntiAliasing = 2, 0, 0, false
	drawClient := func() []byte {
		t.Helper()
		if err := renderer.Draw(w, h); err != nil {
			t.Fatal(err)
		}
		return read().Image().Pix
	}
	dark := drawClient()
	if !client.performance.hasDevice || client.graphicsAPI() != "BGFX / "+device.Backend() {
		t.Fatal("the login screen did not receive BGFX metrics")
	}
	secondary := client.performance.system
	if len(secondary) == 0 || secondary[len(secondary)-1].text != client.graphicsAPI() {
		t.Fatalf("secondary metrics did not identify the active graphics API: %v", secondary)
	}
	vendor, adapter := device.AdapterIDs()
	if vendor != 0 {
		want := adapterSystemInfo(vendor, adapter)
		found := false
		for _, item := range secondary {
			found = found || item == want
		}
		if !found {
			t.Fatalf("secondary metrics did not show the active adapter %v: %v", want, secondary)
		}
	}

	if sw, sh := renderer.worldTarget.Size(); sw != w || sh != h || renderer.sceneSamples != 0 {
		t.Fatalf("high-detail scene without AA = %dx%d, samples %d", sw, sh, renderer.sceneSamples)
	}
	settings.Brightness = 4
	bright := drawClient()
	var brighter int
	for i := 0; i < len(dark); i += 4 {
		if bright[i] > dark[i] && bright[i+1] >= dark[i+1] && bright[i+2] >= dark[i+2] {
			brighter++
		}
	}
	if brighter < w*h/10 {
		t.Fatalf("brightness adjustment did not affect the composed frame (%d pixels)", brighter)
	}
	settings.Glow = 2
	if bytes.Equal(bright, drawClient()) {
		t.Fatal("glow adjustment did not affect the scene")
	}
	settings.Details, settings.AntiAliasing = 0, true
	drawClient()
	if sw, sh := renderer.worldTarget.Size(); sw != w/2 || sh != h/2 || renderer.sceneSamples != sceneSampleCount(device.SceneMSAASamples()) {
		t.Fatalf("low-detail scene with AA = %dx%d, samples %d", sw, sh, renderer.sceneSamples)
	}

	targetBeforeVSync := renderer.worldTarget
	for _, enabled := range []bool{true, false} {
		settings.VSync = enabled
		client.applyClientSettings()
		if appliedVSync != enabled {
			t.Fatalf("VSync setting did not reach the BGFX device: want %v", enabled)
		}
		drawClient()
		if renderer.worldTarget != targetBeforeVSync {
			t.Fatal("changing VSync reallocated the scene target")
		}
	}

	var cape proto.InventoryItem
	for id := uint8(1); id < 80; id++ {
		if item := client.itemsItem(24, id); item != nil && item.Model == 21 {
			cape = proto.InventoryItem{Bag: 1, Slot: 0, Type: 24, TypeID: id, Count: 1}
			break
		}
	}
	if cape.Type == 0 {
		t.Fatal("emblem test cape is missing")
	}
	client.state = game.New()
	client.state.SelfID = 7
	client.state.Slots[0] = proto.CharacterSlot{ID: 7, Level: 40, Class: 5, Height: 2, Face: 1, Hair: 1}
	key := [2]uint8{1, 0}
	client.state.Inventory[key] = cape
	client.emblemPlace(key, cape)
	wx, wy := client.emblemUI.Origin(w, h)
	px, py, pw, ph := ui.EmblemPreviewArea()
	drawCape := func() []byte {
		t.Helper()
		begin()
		client.sprites.Begin(w, h)
		client.drawEmblem(w, h)
		client.sprites.End()
		frame := read().Image()
		pixels := make([]byte, 0, pw*ph*4)
		for y := wy + py; y < wy+py+ph; y++ {
			begin := frame.PixOffset(wx+px, y)
			pixels = append(pixels, frame.Pix[begin:begin+pw*4]...)
		}
		return pixels
	}
	plain := drawCape()
	preview := client.emblem.preview
	if preview == nil || renderer.previews[deviceEmblem] == nil || renderer.actors[preview] == nil {
		t.Fatal("the emblem window did not draw the cape through BGFX")
	}
	client.emblem.selection = [3]int{4, 2, 9}
	client.emblem.colors = [3]uint8{0, 6, 11}
	if bytes.Equal(plain, drawCape()) || client.emblem.preview != preview {
		t.Fatal("the emblem edit did not update the preview pixels while keeping its pose")
	}

	client.blacksmithUI.Mode = ui.ForgeLapis
	client.blacksmith.shineUntil = client.clock + .25
	begin()
	client.sprites.Begin(w, h)
	client.drawForgeShine(0, 0)
	client.sprites.End()
	forge := read().Image()
	sx, sy := client.blacksmithUI.Slot(0)
	if pixel := forge.NRGBAAt(sx+18, sy+18); pixel.R <= clear.R || pixel.G <= clear.G {
		t.Fatalf("forge success flare did not add light at the target slot: %v", pixel)
	}

	for _, kind := range []uint8{proto.WeatherRain, proto.WeatherSnow} {
		weather := weatherView{kind: kind, drops: []weatherDrop{{position: render.V3{0, 0, 4}}}}
		for _, underwater := range []bool{false, true} {
			begin()
			view := render.Identity()
			projection := render.PerspectiveFovLH(1.5707963, float32(w)/float32(h), .1, 10)
			device.SetWorldCamera(view, projection)
			if err := renderer.drawWeather(models, &weather, render.WorldFrame{View: view, Underwater: underwater}); err != nil {
				t.Fatal(err)
			}
			frame := read().Image()
			var visible bool
			for y := h / 3; y < 2*h/3 && !visible; y++ {
				for x := w / 3; x < 2*w/3; x++ {
					if frame.NRGBAAt(x, y) != clear {
						visible = true
						break
					}
				}
			}
			if visible == underwater {
				t.Fatalf("weather %d visible = %v, underwater = %v", kind, visible, underwater)
			}
		}
	}

	a.wv.sunFlare = sunFlare{strength: 1}
	for _, overcast := range []float32{0, .5} {
		a.wv.weather.blend = overcast
		begin()
		a.sprites.Begin(w, h)
		a.drawSunFlare(w, h)
		a.sprites.End()
		pixel := read().Image().NRGBAAt(w/2, h/2)
		if overcast == 0 && pixel.R <= clear.R || overcast > 0 && pixel != clear {
			t.Fatalf("sun flare at overcast %v produced %v", overcast, pixel)
		}
	}

	// Original +0 staffs cover each innate glow catalogue and do not use SEFF.
	for _, model := range []uint8{135, 136, 137, 138} {
		appearance := scene.Appearance{Race: 0, Job: 5, Height: 2, Helmet: -1, WeaponType: 12, WeaponModel: model}
		staff, err := device.LoadCharacter(client.assets, appearance)
		if err != nil {
			t.Fatal(err)
		}
		defer staff.Close()
		staff.Pose.World = render.Identity()
		view := render.LookAtLH(render.V3{0, 1, 4}, render.V3{0, 1, 0}, render.V3{0, 1, 0})
		for range 120 {
			staff.Pose.Update(1.0 / 60)
			if err := staff.Pose.SubmitWeaponEffectsPortable(view, func(scene.EffectPacket) error { return nil }); err != nil {
				t.Fatal(err)
			}
		}
		begin()
		device.SetWorldCamera(view, render.PerspectiveFovLH(.785398, float32(w)/float32(h), .1, 100))
		if err := renderer.effects.Submit(models, particles, func(submit func(scene.EffectPacket) error) error {
			return staff.Pose.SubmitWeaponEffectsPortable(view, submit)
		}); err != nil {
			t.Fatal(err)
		}
		var litPixels int
		frame := read().Image()
		for y := range h {
			for x := range w {
				pixel := frame.NRGBAAt(x, y)
				if pixel.R > clear.R+8 || pixel.G > clear.G+8 || pixel.B > clear.B+8 {
					litPixels++
				}
			}
		}
		if litPixels < 10 {
			t.Fatalf("BGFX staff %d innate glow drew only %d pixels", model, litPixels)
		}
	}

	weaponAppearance := scene.Appearance{Height: 2, Helmet: -1, WeaponType: 1, WeaponModel: 1, WeaponEnchant: 5}
	armed, err := device.LoadCharacter(client.assets, weaponAppearance)
	if err != nil {
		t.Fatal(err)
	}
	defer armed.Close()
	armed.Pose.World = render.Identity()
	armed.Pose.Update(.5)
	if records := armed.Pose.WeaponEnchantRecords(); len(records) != 1 || records[0] != 1 {
		t.Fatalf("BGFX did not attach the shared sword enchant: %v", records)
	}
	weaponView := render.LookAtLH(render.V3{0, 1, -3}, render.V3{0, 1, 0}, render.V3{0, 1, 0})
	weaponProjection := render.PerspectiveFovLH(.785398, 1, .1, 50)
	if !actorEffectsVisible(armed.Pose, weaponView, weaponProjection, [4]float32{}) {
		t.Fatal("visible enchanted actor lost its effects")
	}
	armed.Pose.World[12] = 100
	if actorEffectsVisible(armed.Pose, weaponView, weaponProjection, [4]float32{}) {
		t.Fatal("an offscreen actor retained its attached effects")
	}
	armed.Pose.World = render.Identity()
	armed.Pose.CorpseFade = 1
	if actorEffectsVisible(armed.Pose, weaponView, weaponProjection, [4]float32{}) {
		t.Fatal("an already faded actor retained its attached effects")
	}
	armed.Pose.CorpseFade = 0

	enchantParticles := func(view render.M4) []render.M4 {
		t.Helper()
		var matrices []render.M4
		err := armed.Pose.SubmitWeaponEffectsPortable(view, func(packet scene.EffectPacket) error {
			if packet.Clamp && !packet.MirrorUV && packet.Source == 4 && packet.Destination == 1 {
				matrices = append(matrices, packet.World)
			}
			return nil
		})
		if err != nil || len(matrices) == 0 {
			t.Fatalf("BGFX sword enchant produced %d particles: %v", len(matrices), err)
		}
		return matrices
	}
	direct := enchantParticles(render.Identity())
	mirror := render.Identity()
	mirror[5] = -1
	reflection := enchantParticles(mirror)
	if len(direct) != len(reflection) || direct[0] == reflection[0] {
		t.Fatal("weapon effects did not reuse the same particles with a reflected billboard basis")
	}
	for i := range direct {
		if direct[i][12] != reflection[i][12] || direct[i][13] != reflection[i][13] || direct[i][14] != reflection[i][14] {
			t.Fatal("drawing the reflection advanced the shared weapon effect")
		}
	}

	drawEquipmentEnchant := func(enabled bool) []byte {
		t.Helper()
		settings.EnchantEffects = enabled
		begin()
		client.sprites.Begin(w, h)
		if err := renderer.drawInventory(armed.Pose, weaponAppearance, 0, 100, 100, 136, 217); err != nil {
			t.Fatal(err)
		}
		client.sprites.End()
		return read().Image().Pix
	}
	withoutEquipmentEnchant := drawEquipmentEnchant(false)
	if bytes.Equal(withoutEquipmentEnchant, drawEquipmentEnchant(true)) {
		t.Fatal("inventory preview did not composite the equipped enchant")
	}

	for _, weapon := range []uint8{13, 14, 11} {
		combat := inputApp()
		combat.assets, combat.deviceProjectile = client.assets, renderer.projectile
		combat.state.SelfID = 1
		appearance := scene.Appearance{Race: 1, Job: 2, Height: 2, Helmet: -1, WeaponType: weapon}
		body, err := device.LoadCharacter(client.assets, appearance)
		if err != nil {
			t.Fatal(weapon, err)
		}
		defer body.Close()
		actor := body.Pose
		actor.World = render.Identity()
		combat.wv.self, combat.wv.selfAppearance = actor, appearance
		combat.state.Entities[2] = &game.Entity{ID: 2, Kind: game.KindMob, X: 8}
		if !actor.PlayAction(scene.AttackAction(weapon, 0), false) {
			t.Fatalf("weapon %d has no attack clip", weapon)
		}
		if !combat.startPhysicalProjectile(proto.AttackResult{Source: 1, Target: 2, HP: 10}, weapon, actor) {
			t.Fatalf("weapon %d did not queue a projectile", weapon)
		}
		for range 240 {
			actor.Update(1.0 / 120)
			combat.updatePhysicalProjectiles(1.0 / 120)
			if len(combat.wv.physicalProjectiles) != 1 {
				t.Fatalf("weapon %d lost its projectile before release", weapon)
			}
			if combat.wv.physicalProjectiles[0].released {
				break
			}
		}
		if !combat.wv.physicalProjectiles[0].released || len(combat.combatNumbers) != 0 {
			t.Fatalf("weapon %d did not defer damage until projectile arrival", weapon)
		}
		begin()
		view := render.LookAtLH(render.V3{4, 3, -8}, render.V3{4, 1, 0}, render.V3{0, 1, 0})
		device.SetWorldCamera(view, render.PerspectiveFovLH(.785398, float32(w)/float32(h), .1, 100))
		if err := combat.submitPhysicalProjectiles(); err != nil {
			t.Fatal(weapon, err)
		}
		var visible int
		frame := read().Image()
		for y := range h {
			for x := range w {
				if frame.NRGBAAt(x, y) != clear {
					visible++
				}
			}
		}
		if visible < 3 {
			t.Fatalf("weapon %d projectile rendered %d pixels", weapon, visible)
		}
		actor.ReleaseAction()
		combat.state.Entities[2].X = 11
		for i := 0; i < 120 && len(combat.wv.physicalProjectiles) > 0; i++ {
			combat.updatePhysicalProjectiles(1.0 / 120)
		}
		if len(combat.wv.physicalProjectiles) != 0 || len(combat.combatNumbers) != 1 {
			t.Fatalf("weapon %d did not deliver damage at the moving target", weapon)
		}
	}

	field.Close()
	field = nil
	device.EndFrame()
	if client.selectWorld(false) == nil || renderer.roster["select_a"] == nil {
		t.Fatal("the character stage did not load before entering the world")
	}
	if err := client.Preview("world-stream"); err != nil {
		t.Fatal(err)
	}
	drawClient()
	oldStage, oldView := renderer.live, client.scene3d.View
	if len(renderer.roster) != 0 || client.worlds["select_a"] == nil {
		t.Fatal("world entry did not release the roster graphics while retaining shared map metadata")
	}
	if oldStage == nil || client.wv.world == nil || client.wv.portrait == nil {
		t.Fatal("the source map did not render before the transition")
	}
	client.frameDT = 0
	client.state.Self.IsGM = true
	client.collisionViewCommand("/cview on")
	collisionFrame := drawClient()
	if len(client.collisionVertices) == 0 {
		t.Fatal("BGFX did not build the shared collision overlay")
	}
	client.collisionViewCommand("/cview off")
	cleanFrame := drawClient()
	var collisionPixels int
	for i := w * 4 * 40; i < len(cleanFrame); i += 4 {
		if collisionFrame[i] > 225 && collisionFrame[i+1] < 110 && collisionFrame[i+2] > 225 &&
			(cleanFrame[i] < 200 || cleanFrame[i+2] < 200) {
			collisionPixels++
		}
	}
	if collisionPixels < 5 {
		t.Fatalf("BGFX collision overlay drew only %d magenta player-outline pixels", collisionPixels)
	}

	if err := client.Preview("world-recording"); err != nil {
		t.Fatal(err)
	}
	drawClient()
	if renderer.live == oldStage || client.wv.mapID != 19 || client.scene3d.View == oldView || client.wv.portrait == nil {
		t.Fatal("the first frame on the destination map retained the old stage, camera, or HUD")
	}

	client.state = game.New()
	client.state.Phase, client.state.MapID, client.state.SelfID = game.PhaseInWorld, 15, 1
	client.state.Slots[0] = proto.CharacterSlot{ID: 1, Height: 2}
	client.state.Self.X, client.state.Self.Y, client.state.Self.Z = 175, 7.6, 26
	client.enterWorld()
	client.frameDT = 0
	dungeonBefore := drawClient()
	if client.wv.world.HasTerrain() {
		t.Fatal("map 15 should select dungeon geometry without a heightmap")
	}
	client.moveToGround(&platform.Input{MouseX: w / 2, MouseY: h/2 + h*2/15, Clicked: true}, w, h)
	if !client.wv.travel || client.wv.travelEffect == nil || client.wv.travelEffect.Origin != client.wv.destination ||
		client.wv.destination[1] > client.wv.pos[1]+.5 || client.wv.destination.Sub(client.wv.pos).Len() > 40 {
		t.Fatalf("BGFX dungeon click did not select the floor at %v from %v", client.wv.destination, client.wv.pos)
	}
	client.updateTravelEffect(.2)
	dungeonAfter := drawClient()
	if !imagesDiffer(dungeonBefore[w*4*40:], dungeonAfter[w*4*40:]) {
		t.Fatal("BGFX did not render the dungeon click-to-move effect")
	}

	if err := client.Preview("chars"); err != nil {
		t.Fatal(err)
	}
	client.state.SelfID, client.state.InventoryReady = 1, true
	slot := client.state.Slots[0]
	slot.EquipType[5], slot.EquipTypeID[5] = 1, 1
	client.state.Slots[0] = slot
	client.state.Inventory[[2]uint8{0, 5}] = proto.InventoryItem{Craft: "00000000000000000005"}
	client.chars.SetChars(client.state.Slots)
	client.frameDT = 0
	drawClient()
	if renderer.live != nil || renderer.roster["select_a"] == nil {
		t.Fatal("returning to character selection did not exchange the live map for the roster")
	}
	if client.actor == nil || len(client.actor.WeaponEnchantRecords()) == 0 {
		t.Fatal("roster fixture did not load the equipped enchant")
	}
	client.actor.ReleaseAction()
	client.actor.SetClip("000_normal")
	client.actor.Update(.8)
	settings.EnchantEffects = false
	withoutEnchant := drawClient()
	settings.EnchantEffects = true
	withEnchant := drawClient()
	if bytes.Equal(withoutEnchant[w*4*40:], withEnchant[w*4*40:]) {
		t.Fatal("character selection did not render the equipped enchant")
	}

}
