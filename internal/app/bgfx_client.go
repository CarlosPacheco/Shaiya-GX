//go:build gx_bgfx && cgo && (windows || darwin || (linux && !x11 && !wayland))

package app

import (
	"fmt"
	"math"
	"strconv"
	"time"

	"github.com/Spelunkern/Shaiya-GX/internal/bgfxgpu"
	"github.com/Spelunkern/Shaiya-GX/internal/clientlog"
	"github.com/Spelunkern/Shaiya-GX/internal/data/archive"
	"github.com/Spelunkern/Shaiya-GX/internal/game"
	"github.com/Spelunkern/Shaiya-GX/internal/render"
	"github.com/Spelunkern/Shaiya-GX/internal/renderapi"
	"github.com/Spelunkern/Shaiya-GX/internal/scene"
)

type projectileModelKey struct {
	prefix     string
	typ, model uint8
}

type BGFXClient struct {
	projectiles            map[projectileModelKey]*bgfxgpu.ProjectileModel
	previews               [devicePreviewCount]*bgfxgpu.RenderTarget
	ground                 [4]*bgfxgpu.GroundItemModel
	app                    *App
	device                 *bgfxgpu.Device
	ui                     *bgfxgpu.UI
	models                 *bgfxgpu.StaticModels
	particles              *bgfxgpu.ParticleBatches
	collisionLines         *bgfxgpu.DebugLines
	effects                *bgfxgpu.Effects
	picker                 *bgfxgpu.DepthPicker
	depth                  *bgfxgpu.SpriteDepth
	selfShadow             *bgfxgpu.SelfShadow
	login                  *bgfxgpu.LoginBackdrop
	loginMotion            scene.LoginMotion
	roster                 map[string]*bgfxgpu.MapScene
	rosterTime             float64
	live                   *bgfxgpu.MapScene
	worldTarget, equipment *bgfxgpu.RenderTarget
	sceneSamples           int
	sceneGlow              *bgfxgpu.SceneGlow
	actors                 map[*scene.Character]*bgfxgpu.Character
	drawn                  map[*scene.Character]bool
	exe                    string
	backend                renderapi.Backend
}

func NewBGFX(cfg Config, arc *archive.Archive, device *bgfxgpu.Device, exe string, backend renderapi.Backend) (_ *App, _ *BGFXClient, resultErr error) {
	r := &BGFXClient{
		device: device, exe: exe, backend: backend, loginMotion: scene.NewLoginMotion(),
		projectiles: make(map[projectileModelKey]*bgfxgpu.ProjectileModel),
		roster:      make(map[string]*bgfxgpu.MapScene), actors: make(map[*scene.Character]*bgfxgpu.Character), drawn: make(map[*scene.Character]bool),
	}
	device.SetActorCulling(true)
	defer func() {
		if resultErr != nil {
			r.Close()
		}
	}()
	load := func(name string, create func([]byte, []byte) error) error {
		vertex, fragment, err := bgfxgpu.LoadShaders(exe, backend, name)
		if err != nil {
			return err
		}
		return create(vertex, fragment)
	}
	if err := load("sprite", func(v, f []byte) (err error) { r.ui, err = device.NewUI(v, f); return }); err != nil {
		return nil, nil, err
	}
	if err := load("mesh", func(v, f []byte) (err error) { r.models, err = device.NewStaticModels(v, f); return }); err != nil {
		return nil, nil, err
	}
	if err := load("skin", r.models.EnableGPUSkinning); err != nil {
		return nil, nil, err
	}
	if err := load("placed", r.models.EnablePlacedInstancing); err != nil {
		return nil, nil, err
	}
	if err := load("particles", func(v, f []byte) (err error) { r.particles, err = device.NewParticleBatches(v, f); return }); err != nil {
		return nil, nil, err
	}
	if err := load("debug_lines", func(v, f []byte) (err error) { r.collisionLines, err = bgfxgpu.NewDebugLines(v, f); return }); err != nil {
		return nil, nil, err
	}
	if err := load("pick", func(v, f []byte) (err error) { r.picker, err = device.NewDepthPicker(v, f); return }); err != nil {
		return nil, nil, err
	}
	if err := load("shadow", func(v, f []byte) (err error) { r.selfShadow, err = device.NewSelfShadow(v, f); return }); err != nil {
		return nil, nil, err
	}
	if err := load("glow", func(v, f []byte) (err error) { r.sceneGlow, err = bgfxgpu.NewSceneGlow(v, f); return }); err != nil {
		return nil, nil, err
	}
	r.effects, resultErr = device.NewEffects(arc)
	if resultErr != nil {
		return nil, nil, resultErr
	}
	r.depth = bgfxgpu.NewSpriteDepth(r.ui, r.picker)
	r.login, resultErr = device.LoadLoginBackdrop(arc)
	if resultErr != nil {
		return nil, nil, resultErr
	}

	a := &App{cfg: cfg, arc: arc, cache: make(map[string]*render.Texture), assets: scene.NewPortableEffectAssets(arc, r.effects.Texture),
		worlds: make(map[string]*scene.World), scene3d: &render.Scene3D{}, sprites: render.NewDeviceSprites(r.ui, r.depth),
		uploadUI: r.ui.Upload, uploadUIWrapped: r.ui.UploadWrapped, aaSamples: device.SceneMSAASamples(),
		deviceAPI: "BGFX / " + device.Backend(),
	}
	r.app = a
	device.EnableFrameTiming()
	a.performance.adapter = adapterSystemInfo(device.AdapterIDs())
	a.skipLoginCamera = r.loginMotion.Camera.Skip
	a.assets.GroundGeometryOnly = true
	a.loadRosterMap = func(stem string) (*scene.World, error) {
		stage, err := r.rosterMap(stem)
		if err != nil {
			return nil, err
		}
		return stage.Physics(a.assets)
	}
	a.loadMap = func(id uint16) (*scene.World, error) {
		if r.live != nil || len(r.roster) != 0 || len(r.actors) != 0 {
			r.live.Close()
			r.live = nil
			for key, stage := range r.roster {
				stage.Close()
				delete(r.roster, key)
			}
			for pose, actor := range r.actors {
				actor.Close()
				delete(r.actors, pose)
			}
			// Release the previous scene before allocating the destination.
			device.EndFrame()
		}
		stage, err := device.LoadMapScene(arc, exe, backend, strconv.Itoa(int(id)))
		if err != nil {
			return nil, err
		}
		physics, err := stage.Physics(a.assets)
		if err != nil {
			stage.Close()
			return nil, err
		}
		r.live = stage
		r.depth.ResetHoverDepth()
		return physics, nil
	}
	a.worldCharacterFactory = func(appearance scene.Appearance, clip string) (*scene.Character, error) {
		return scene.NewCharacterPoseForClip(a.assets, appearance, clip)
	}
	a.deviceProjectile = r.projectile
	a.portraitCapture = r.portrait
	a.inventoryCapture = r.drawInventory
	a.actorPreviewCapture = r.drawActorPreview
	if _, err := a.initialize(cfg, arc); err != nil {
		return nil, nil, err
	}
	return a, r, nil
}

func (r *BGFXClient) Close() {
	for _, model := range r.projectiles {
		model.Close()
	}
	for _, model := range r.ground {
		model.Close()
	}
	r.depth = nil
	r.picker.Close()
	r.selfShadow.Close()
	if r.sceneGlow != nil {
		r.sceneGlow.Close()
	}
	for _, actor := range r.actors {
		actor.Close()
	}
	for _, stage := range r.roster {
		stage.Close()
	}
	r.live.Close()
	r.login.Close()
	r.worldTarget.Close()
	r.equipment.Close()
	for _, target := range r.previews {
		target.Close()
	}
	r.effects.Close()
	r.particles.Close()
	r.collisionLines.Close()
	r.models.Close()
	if r.ui != nil {
		r.ui.Close()
	}
}

func (r *BGFXClient) projectile(kind uint8, appearance scene.Appearance) (func(render.M4) error, error) {
	var key projectileModelKey
	if kind == 11 {
		key = projectileModelKey{appearance.Prefix(), appearance.WeaponType, appearance.WeaponModel}
	}
	model := r.projectiles[key]
	if model == nil {
		var err error
		if kind == 11 {
			model, err = r.device.LoadThrownWeapon(r.app.assets, key.prefix, key.typ, key.model)
		} else {
			model, err = r.device.LoadArrow(r.app.arc)
		}
		if err != nil {
			return nil, err
		}
		r.projectiles[key] = model
	}
	return func(matrix render.M4) error { return model.Draw(r.models, matrix) }, nil
}

func (r *BGFXClient) actor(pose *scene.Character, appearance scene.Appearance) (*bgfxgpu.Character, error) {
	return r.cacheActor(pose, func() (*bgfxgpu.Character, error) {
		return r.device.BindCharacter(r.app.assets, appearance, pose)
	})
}

func (r *BGFXClient) cacheActor(pose *scene.Character, load func() (*bgfxgpu.Character, error)) (*bgfxgpu.Character, error) {
	actor, cached := r.actors[pose]
	if !cached {
		var err error
		actor, err = load()
		if err != nil {
			// A single actor that cannot load, such as one past a GPU resource
			// limit, is skipped and logged once instead of closing the client.
			clientlog.Warnf("BGFX actor: %v", err)
			actor = nil
		}
		r.actors[pose] = actor
	}
	r.drawn[pose] = true
	return actor, nil
}

func (r *BGFXClient) rosterMap(stem string) (*bgfxgpu.MapScene, error) {
	stage := r.roster[stem]
	if stage == nil {
		var err error
		stage, err = r.device.LoadMapScene(r.app.arc, r.exe, r.backend, stem)
		if err != nil {
			return nil, err
		}
		r.roster[stem] = stage
	}
	return stage, nil
}

func (r *BGFXClient) portrait(ap scene.Appearance, view, projection render.M4) (*render.Texture, error) {
	actor, err := r.device.LoadCharacter(r.app.assets, ap)
	if err != nil {
		return nil, err
	}
	defer actor.Close()
	target, err := r.device.NewPortraitTarget()
	if err != nil {
		return nil, err
	}
	if err := r.models.DrawPortrait(target, actor, view, projection); err != nil {
		target.Close()
		return nil, err
	}
	return target.SnapshotTexture(), nil
}

func (r *BGFXClient) drawInventory(pose *scene.Character, appearance scene.Appearance, dt float32, x, y, w, h int) error {
	if r.equipment == nil {
		var err error
		r.equipment, err = r.device.NewRenderTarget(w, h)
		if err != nil {
			return err
		}
	}
	actor, err := r.actor(pose, appearance)
	if err != nil || actor == nil {
		return err
	}
	pass := r.models
	if r.app.clientSettings().EnchantEffects {
		pass = pass.WithWeaponEffects(r.effects, r.particles)
	}
	if err := pass.DrawEquipment(r.equipment, actor, appearance.HeightScale(), dt); err != nil {
		return err
	}
	r.ui.DrawTransparentTarget(r.equipment, float32(x), float32(y), float32(w), float32(h))
	return r.ui.Err()
}

func (r *BGFXClient) creature(pose *scene.CreatureActor) (*bgfxgpu.Character, error) {
	return r.cacheActor(pose.Character, func() (*bgfxgpu.Character, error) {
		return r.device.LoadCreature(r.app.assets, pose)
	})
}

func (r *BGFXClient) drawActorPreview(p deviceActorPreview, dt float32) error {
	target := r.previews[p.kind]
	if target == nil {
		var err error
		target, err = r.device.NewRenderTarget(p.w, p.h)
		if err != nil {
			return err
		}
		r.previews[p.kind] = target
	}
	var actor *bgfxgpu.Character
	var err error
	if p.vehicle != nil {
		actor, err = r.creature(p.vehicle)
	} else {
		actor, err = r.actor(p.actor, p.appearance)
	}
	if err != nil || actor == nil {
		return err
	}
	pass := r.models
	settings := r.app.clientSettings()
	if p.kind == deviceInspect && settings.OtherEnchantEffects || p.kind != deviceInspect && settings.EnchantEffects {
		pass = pass.WithWeaponEffects(r.effects, r.particles)
	}
	switch p.kind {
	case deviceInspect:
		err = pass.DrawInspect(target, actor, p.appearance.HeightScale(), dt)
	case deviceMall:
		err = pass.DrawMall(target, actor, p.appearance.HeightScale(), dt, p.yaw, p.vehicle != nil)
	case deviceAppearance:
		err = r.models.DrawAppearance(target, actor, p.scale, p.offsetX, p.offsetY, dt)
	case deviceEmblem:
		if err := r.device.SetCloakEmblem(actor, r.app.assets, p.emblem); err != nil {
			return err
		}
		err = pass.DrawEmblem(target, actor, p.appearance.HeightScale(), dt, p.yaw)
	}
	if err != nil {
		return err
	}
	r.ui.DrawTransparentTarget(target, float32(p.x), float32(p.y), float32(p.w), float32(p.h))
	return r.ui.Err()
}

// Draw submits one frame of the same App driven by the shared client loop.
func (r *BGFXClient) Draw(w, h int) error {
	if r.app.screen != screenWorld && r.live != nil {
		r.live.Close()
		r.live = nil
		r.device.EndFrame()
	}
	if !r.device.BeginFrame(0x000000ff, true) {
		return nil
	}
	started := time.Now()
	defer func() { r.app.performance.drawCPU = time.Since(started) }()
	stats := r.device.FrameTiming()
	r.app.performance.sampleDevice(r.app.frameDT, deviceGPUFrame{
		Milliseconds: stats.GPU, Frame: stats.GPUFrame, Draws: int(stats.Draws), Bytes: stats.VRAM, Capacity: stats.Capacity,
	})
	settings := r.app.clientSettings()
	sw, sh := scaledSize(w, h, settings.Details)
	samples := 0
	if settings.AntiAliasing {
		samples = sceneSampleCount(r.app.aaSamples)
	}
	width, height := r.worldTarget.Size()
	if width != sw || height != sh || r.sceneSamples != samples {
		target, err := r.device.NewSceneTarget(sw, sh, samples)
		if err != nil {
			return err
		}
		r.worldTarget.Close()
		r.worldTarget, r.sceneSamples = target, samples
	}
	r.device.BindWorldTarget(r.worldTarget, 0x000000ff)
	if r.app.screen != screenWorld || r.app.loading.active {
		r.depth.SetWorldTarget(nil)
	}
	clear(r.drawn)
	err := r.draw(w, h)
	for pose, actor := range r.actors {
		if !r.drawn[pose] {
			actor.Close()
			delete(r.actors, pose)
		}
	}
	if err != nil {
		return err
	}
	level := settings.Glow
	if r.app.loading.active {
		level = 0
	}
	if err := r.sceneGlow.CompositeScene(r.worldTarget, w, h, level, false); err != nil {
		return err
	}
	r.sceneGlow.PresentBrightness(settings.Brightness)
	return r.ui.Err()
}

func (r *BGFXClient) draw(w, h int) error {
	a := r.app
	if a.loading.active && !a.loading.started {
		a.drawMapLoading(w, h)
		return nil
	}
	switch a.screen {
	case screenLogin, screenServers:
		return a.drawDeviceLogin(&r.loginMotion, w, h, func(motion scene.LoginMotion, aspect float32, dt float64) error {
			return r.login.Draw(r.device, r.models, r.particles, motion, aspect, dt)
		})
	case screenCharacters:
		if a.state == nil || a.state.Phase == game.PhaseFaction {
			a.drawInterface(w, h)
			return nil
		}
		return r.drawRoster(w, h)
	case screenWorld:
		return r.drawLive(w, h)
	}
	return fmt.Errorf("unknown client screen %v", a.screen)
}

func (r *BGFXClient) drawRoster(w, h int) error {
	a := r.app
	stem := "select_a"
	if a.creating {
		stem = "Login"
	} else if a.state.Faction.Faction == 1 {
		stem = "select_b"
	}
	stage, err := r.rosterMap(stem)
	if err != nil {
		return err
	}
	r.rosterTime += a.frameDT
	light := render.V3{-.513, -1, .858}
	var view render.M4
	drawMap := func(eye, target render.V3, aspect float32, actor func() error) error {
		view = render.LookAtLH(eye, target, render.V3{0, 1, 0})
		return stage.DrawPreview(r.device, r.models.WithPlacementLight(light), r.particles, eye, target, aspect, r.rosterTime, a.frameDT, actor)
	}
	var receivers *scene.World
	if !a.creating {
		receivers = a.selectWorld(a.state.Faction.Faction == 1)
	}
	drawActor := func(pose *scene.Character, appearance scene.Appearance, matrix render.M4) error {
		actor, err := r.actor(pose, appearance)
		if err != nil || actor == nil {
			return err
		}
		if err := r.selfShadow.DrawPreview(r.models, actor, matrix, light, receivers); err != nil {
			return err
		}
		if !a.clientSettings().EnchantEffects {
			return nil
		}
		return r.effects.Submit(r.models, r.particles, func(submit func(scene.EffectPacket) error) error {
			return pose.SubmitWeaponEffectsPortable(view, submit)
		})
	}
	if a.creating {
		return a.drawDeviceCreation(w, h, drawMap, func(pose *scene.Character, appearance scene.Appearance, aspect, fov float32) (float32, float32, error) {
			actor, err := r.actor(pose, appearance)
			if err != nil {
				return 0, 0, err
			}
			if actor == nil {
				return 1, 0, nil
			}
			center, distance := actor.PortraitFrame(aspect, fov)
			return center, distance, nil
		}, drawActor)
	}
	return a.drawDeviceSelection(w, h, stage.Height, drawMap, drawActor)
}

func (r *BGFXClient) drawLive(w, h int) error {
	a := r.app
	stage := r.live
	if a.wv != nil && a.wv.world != nil && a.wv.world == a.worlds["select_a"] {
		var err error
		stage, err = r.rosterMap("select_a")
		if err != nil {
			return err
		}
	}
	if stage == nil || a.wv == nil {
		if a.loading.active {
			a.drawMapLoading(w, h)
		}
		return nil
	}
	sw, sh := r.worldTarget.Size()
	var view render.WorldFrame
	var silhouettes int
	shadowSlots := make(map[*scene.Character]int)
	otherShadows := a.clientSettings().OtherShadows
	drawBody := func(actor *bgfxgpu.Character, ambient float32) error {
		if slot := shadowSlots[actor.Pose]; slot != 0 {
			return r.selfShadow.DrawOtherActor(r.models, actor, ambient, a.wv.world, slot)
		}
		return actor.DrawWorldPose(r.models, ambient)
	}
	var capturedEffects []actorEffectSubmit
	queueCaptureEffect := func(pose *scene.Character, effect actorEffectSubmit) {
		capturedEffects = append(capturedEffects, func(camera render.M4, submit func(scene.EffectPacket) error) error {
			if !actorEffectsVisible(pose, camera, view.Projection, [4]float32{0, 1, 0, 0}) {
				return nil
			}
			return effect(camera, submit)
		})
	}
	drawActorEffects := func(pose *scene.Character, effect actorEffectSubmit) error {
		if r.device.HasWaterCapture() {
			queueCaptureEffect(pose, effect)
		}
		if !actorEffectsVisible(pose, view.View, view.Projection, [4]float32{}) {
			return nil
		}
		return r.effects.Submit(r.models, r.particles, func(submit func(scene.EffectPacket) error) error {
			return effect(view.View, submit)
		})
	}
	drawWorldEffects := func(view render.M4) error {
		return a.drawDeviceWorldEffects(func(group actorEffectSubmit) error {
			return r.effects.Submit(r.models, r.particles, func(submit func(scene.EffectPacket) error) error {
				return group(view, submit)
			})
		})
	}
	err := a.drawDeviceWorld(sw, sh, func(frame render.WorldFrame, drawActors func() error) error {
		view = frame
		var halo *bgfxgpu.Texture
		if a.wv.personalLight && a.wv.self != nil && !a.state.Self.Concealed && a.wv.world.HasTerrain() {
			if texture := a.assets.Texture("interface/cl.png"); texture != nil {
				halo, _ = texture.Resource().(*bgfxgpu.Texture)
			}
		}
		stage.SetTerrainHalo(halo, a.wv.visualPosition())
		if otherShadows {
			silhouettes = a.prepareOtherShadows(frame.Eye)
			for i, caster := range a.wv.blobs.candidates[:silhouettes] {
				shadowSlots[caster.character] = i + 1
			}
		}
		var surfacePass *bgfxgpu.StaticModels
		err := stage.DrawWorld(r.device, r.models, r.particles, frame, func() error {
			a.prepareGroundItems()
			for kind, batch := range a.wv.groundBatches {
				if len(batch) == 0 {
					continue
				}
				if r.ground[kind] == nil {
					var err error
					r.ground[kind], err = r.device.LoadGroundItem(a.arc, kind)
					if err != nil {
						return err
					}
				}
				r.ground[kind].Draw(r.models, batch, a.wv.groundColors[kind])
			}
			if err := drawActors(); err != nil {
				return err
			}
			if a.wv.firstPerson && r.device.HasWaterCapture() {
				if err := r.drawFirstPersonReflection(queueCaptureEffect); err != nil {
					return err
				}
			}
			if otherShadows {
				if b := a.prepareBlobs(a.wv.blobs.candidates[silhouettes:]); b != nil {
					if texture, ok := b.texture.Resource().(*bgfxgpu.Texture); ok {
						if err := r.models.DrawEffectMesh(b.vertices, b.indices, texture, [4]float32{0, 0, 0, 1}, 4, 5); err != nil {
							return err
						}
					}
				}
			}
			return drawWorldEffects(frame.View)
		}, func(surface *bgfxgpu.StaticModels) error {
			surfacePass = surface
			return r.effects.Submit(surface, r.particles, func(submit func(scene.EffectPacket) error) error {
				for _, effect := range a.wv.waterPresentation.effects {
					if err := effect.SubmitPortable(frame.View, submit); err != nil {
						return err
					}
				}
				return nil
			})
		}, func(captureView render.M4) error {
			err := r.effects.Submit(r.models, r.particles, func(submit func(scene.EffectPacket) error) error {
				for _, effect := range capturedEffects {
					if err := effect(captureView, submit); err != nil {
						return err
					}
				}
				return nil
			})
			if err != nil {
				return err
			}
			return drawWorldEffects(captureView)
		})
		if err != nil {
			return err
		}
		if err := r.drawWeather(surfacePass, &a.wv.weather, frame); err != nil {
			return err
		}
		return r.collisionLines.Draw(surfacePass, a.collisionOverlayVertices())
	}, func(pose *scene.Character, appearance scene.Appearance, ambient float32) error {
		actor, err := r.actor(pose, appearance)
		if err != nil || actor == nil {
			return err
		}
		settings := a.clientSettings()
		showEffects := settings.OtherEnchantEffects
		if pose == a.wv.self {
			showEffects = settings.EnchantEffects
		}
		if pose == a.wv.self && (!a.wv.personalLight || !a.wv.world.HasTerrain()) && pose == a.selfShadowActor() {
			err = r.selfShadow.DrawWorldPose(r.models, actor, ambient, a.wv.world)
		} else {
			err = drawBody(actor, ambient)
		}
		if err != nil || !showEffects {
			return err
		}
		return drawActorEffects(pose, pose.SubmitWeaponEffectsPortable)
	}, func(pose *scene.CreatureActor, marker *scene.Effect) error {
		actor, err := r.creature(pose)
		if err != nil || actor == nil {
			return err
		}
		if err := drawBody(actor, scene.CharacterAmbient); err != nil {
			return err
		}
		if marker == nil && !pose.HasDrawEffects() {
			return nil
		}
		return drawActorEffects(pose.Character, func(camera render.M4, submit func(scene.EffectPacket) error) error {
			if err := pose.SubmitEffectsPortable(camera, submit); err != nil {
				return err
			}
			if marker != nil {
				return marker.SubmitPortable(camera, submit)
			}
			return nil
		})
	})
	if err != nil {
		return err
	}
	if a.loading.active {
		a.drawMapLoading(w, h)
		return r.ui.Err()
	}
	r.depth.SetWorldTarget(r.worldTarget)
	uiW, uiH := w, h
	if scale := a.uiScale(w, h); scale < 1 {
		uiW, uiH = int(math.Round(float64(w)/scale)), int(math.Round(float64(h)/scale))
	}
	r.depth.QueuePointer(a.lastMouseX, a.lastMouseY, uiW, uiH)
	a.drawInterface(w, h)
	return r.ui.Err()
}

func actorEffectsVisible(pose *scene.Character, view, projection render.M4, clip [4]float32) bool {
	return !pose.Hidden && pose.CorpseFade < 1 && pose.Visible(render.ViewFrustum(view, projection), clip)
}

func (r *BGFXClient) drawFirstPersonReflection(queueEffect func(*scene.Character, actorEffectSubmit)) error {
	a, v := r.app, r.app.wv
	drawCreature := func(pose *scene.CreatureActor) error {
		actor, err := r.creature(pose)
		if err != nil || actor == nil {
			return err
		}
		if pose.HasDrawEffects() {
			queueEffect(pose.Character, pose.SubmitEffectsPortable)
		}
		return actor.DrawReflection(r.models, scene.CharacterAmbient)
	}
	if v.selfMount != nil {
		if err := drawCreature(v.selfMount.CreatureActor); err != nil {
			return err
		}
	}
	if form := v.transforms[a.state.SelfID]; form != nil && form.actor != nil {
		if err := drawCreature(form.actor); err != nil {
			return err
		}
	}
	ambient := scene.CharacterAmbient
	if v.personalLight {
		ambient = 1
	}
	for _, pose := range []*scene.Character{v.self, v.selfGhost} {
		if pose == nil || pose.Hidden {
			continue
		}
		actor, err := r.actor(pose, v.selfAppearance)
		if err != nil {
			return err
		}
		if actor == nil {
			continue
		}
		if a.clientSettings().EnchantEffects {
			queueEffect(pose, pose.SubmitWeaponEffectsPortable)
		}
		if err := actor.DrawReflection(r.models, ambient); err != nil {
			return err
		}
	}
	return nil
}

func (r *BGFXClient) drawWeather(pass *bgfxgpu.StaticModels, weather *weatherView, frame render.WorldFrame) error {
	if frame.Underwater || len(weather.drops) == 0 {
		return nil
	}
	p := weather.precipitation()
	texture := r.app.assets.Texture(p.texture)
	if texture == nil {
		return nil
	}
	gpuTexture, ok := texture.Resource().(*bgfxgpu.Texture)
	if !ok {
		return fmt.Errorf("weather texture %s is not owned by BGFX", p.texture)
	}
	weather.billboards(frame.View, frame.Eye, p)
	return pass.DrawEffectMesh(weather.vertices, weather.indices, gpuTexture, p.tint(), 4, p.destination)
}
