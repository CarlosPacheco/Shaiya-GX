package app

import (
	"github.com/Spelunkern/Shaiya-GX/internal/data/sdata"
	"github.com/Spelunkern/Shaiya-GX/internal/render"
	"github.com/Spelunkern/Shaiya-GX/internal/scene"
)

func (a *App) buildWorldCharacter(appearance scene.Appearance, clip string) (*scene.Character, error) {
	if a.worldCharacterFactory != nil {
		return a.worldCharacterFactory(appearance, clip)
	}
	return scene.BuildCharacter(a.assets, appearance, clip)
}

func (a *App) buildWorldMonster(id uint16) (*scene.CreatureActor, error) {
	if a.worldCharacterFactory != nil {
		return a.assets.BuildMonsterPose(id)
	}
	return a.assets.BuildMonster(id)
}

func (a *App) buildWorldNPC(def sdata.NPC) (*scene.CreatureActor, error) {
	if a.worldCharacterFactory != nil {
		return a.assets.BuildNPCPose(def)
	}
	return a.assets.BuildNPC(def)
}

func (a *App) buildWorldVehicle(race, shape uint8) (*scene.Vehicle, error) {
	if a.worldCharacterFactory != nil {
		return a.assets.BuildVehiclePose(race, shape)
	}
	return a.assets.BuildVehicle(race, shape)
}

func (v *worldView) renderCamera() (render.V3, render.V3) {
	if v.cameraReady {
		return v.cameraEye, v.cameraTarget
	}
	return v.eye, v.target()
}

func (v *worldView) renderDistance(visualDistance int) (scale, far float32) {
	scale = [...]float32{.5, .75, 1}[visualDistance]
	far = max(200, max(400, v.world.FogEnd)*scale)
	if v.world.WLD != nil && v.world.WLD.Dungeon {
		far = max(far, v.world.WLD.FogEnd*scale)
	}
	return scale, far
}

func (a *App) drawDeviceWorld(w, h int, drawMap func(render.WorldFrame, func() error) error,
	drawActor func(*scene.Character, scene.Appearance, float32) error,
	drawCreature func(*scene.CreatureActor, *scene.Effect) error) error {
	v := a.wv
	if v == nil || v.world == nil || w <= 0 || h <= 0 {
		return nil
	}
	eye, target := v.renderCamera()
	settings := a.clientSettings()
	distanceScale, far := v.renderDistance(settings.VisualDistance)
	aspect := projectionAspect(w, h)
	forward := target.Sub(eye)
	forward[1] = 0
	if length := forward.Len(); length > 0 {
		forward = forward.Scale(20 / length)
	}
	v.weather.update(a.weatherForView(), float32(a.frameDT), eye.Add(forward).Add(render.V3{0, 15, 0}))
	fog, near, end := v.weather.fog(v.world.FogColor, v.world.FogStart*distanceScale, v.world.FogEnd*distanceScale)
	surfaceFog, surfaceNear, surfaceEnd := fog, near, end
	color, underwater := v.world.UnderwaterFogAt(eye)
	if underwater {
		fog, near, end = color, 5, 65
	}
	v.world.Update(float32(a.frameDT))
	a.assets.ClothPasses = 1
	if settings.Water && v.world.HasWater() {
		a.assets.ClothPasses = 2
	}
	a.vehicle.effectBudget = 2
	a.prepareSelfForDraw()
	a.prepareRemotePlayers()
	a.attachVehiclePassengers()
	if drawCreature != nil {
		a.updatePendingNumbers()
		a.prepareMonsters()
		a.prepareTransforms()
		a.prepareNPCs()
	}
	a.updateWorldEffects()
	frame := render.WorldFrame{
		Eye: eye, View: render.LookAtLH(eye, target, render.V3{0, 1, 0}),
		Projection:    render.PerspectiveFovLH(nativeWorldFOV, aspect, .1, far),
		SkyProjection: render.PerspectiveFovLH(nativeWorldFOV, aspect, 10, 100000),
		Fog:           fog, FogStart: near, FogEnd: end, Overcast: v.weather.blend, Underwater: underwater,
		WaterEffects: settings.Water, SurfaceFog: surfaceFog, SurfaceFogStart: surfaceNear, SurfaceFogEnd: surfaceEnd,
		Elapsed: v.world.DynamicTime(), DT: a.frameDT, MapEffects: settings.MapEffects,
	}
	if a.scene3d == nil {
		a.scene3d = &render.Scene3D{}
	}
	a.scene3d.View, a.scene3d.Proj, a.scene3d.SkyProj = frame.View, frame.Projection, frame.SkyProjection
	a.scene3d.ViewportW, a.scene3d.ViewportH = w, h
	hasSky := v.world.WLD != nil && v.world.WLD.Sky != ""
	v.sunFlare.update(v.world, eye, frame.View, frame.SkyProjection, far, float32(a.frameDT), hasSky && !underwater)
	return drawMap(frame, func() error {
		if drawCreature != nil && v.selfMount != nil && !v.firstPerson {
			if err := drawCreature(v.selfMount.CreatureActor, nil); err != nil {
				return err
			}
		}
		if v.self != nil && !v.firstPerson {
			ambient := scene.CharacterAmbient
			if v.personalLight {
				ambient = 1
			}
			if err := drawActor(v.self, v.selfAppearance, ambient); err != nil {
				return err
			}
			if v.selfGhost != nil {
				if err := drawActor(v.selfGhost, v.selfAppearance, ambient); err != nil {
					return err
				}
			}
		}
		for _, actor := range v.actors {
			if drawCreature != nil && actor.mount != nil {
				if err := drawCreature(actor.mount.CreatureActor, nil); err != nil {
					return err
				}
			}
			if actor.character != nil {
				if err := drawActor(actor.character, actor.appearance, scene.CharacterAmbient); err != nil {
					return err
				}
			}
			if actor.ghost != nil {
				if err := drawActor(actor.ghost, actor.appearance, scene.CharacterAmbient); err != nil {
					return err
				}
			}
		}
		if drawCreature != nil {
			for _, monster := range v.mobs {
				if monster.actor != nil {
					if err := drawCreature(monster.actor, nil); err != nil {
						return err
					}
				}
			}
			for id, form := range v.transforms {
				if form.actor != nil && (id != a.state.SelfID || !v.firstPerson) {
					if err := drawCreature(form.actor, nil); err != nil {
						return err
					}
				}
			}
			for _, npc := range v.npcs {
				if npc.actor != nil {
					if err := drawCreature(npc.actor, npc.questEffect); err != nil {
						return err
					}
				}
			}
		}
		return nil
	})
}

func (a *App) updateWorldEffects() {
	a.updateRunEffects()
	a.updateCastEffects()
	a.updateTravelEffect(float32(a.frameDT))
	a.updateResolvedEffects()
	if a.wv.effect != nil {
		a.wv.effect.Update(float32(a.frameDT))
	}
}

type actorEffectSubmit func(render.M4, func(scene.EffectPacket) error) error

func (a *App) drawDeviceWorldEffects(draw func(actorEffectSubmit) error) error {
	v := a.wv
	defer v.clearQueuedEffects()
	a.queueRunEffects()
	a.queueCastEffects()
	// Flush the earlier effects before projectile geometry writes depth.
	if len(v.visibleEffects) != 0 {
		if err := draw(v.submitQueuedEffects); err != nil {
			return err
		}
		v.clearQueuedEffects()
	}
	if err := a.submitPhysicalProjectiles(); err != nil {
		return err
	}
	a.queueResolvedEffects()
	if v.travel && v.travelEffect != nil {
		v.visibleEffects = append(v.visibleEffects, v.travelEffect)
	}
	if v.effect != nil {
		v.visibleEffects = append(v.visibleEffects, v.effect)
	}
	if len(v.visibleEffects) != 0 {
		return draw(v.submitQueuedEffects)
	}
	return nil
}

func (v *worldView) submitQueuedEffects(view render.M4, submit func(scene.EffectPacket) error) error {
	for _, instance := range v.visibleEffects {
		if err := instance.SubmitPortable(view, submit); err != nil {
			return err
		}
	}
	return nil
}
