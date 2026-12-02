//go:build gx_bgfx && cgo && (windows || darwin || (linux && !x11 && !wayland))

package bgfxgpu

import (
	"math"

	"github.com/Spelunkern/Shaiya-GX/internal/clientlog"
	"github.com/Spelunkern/Shaiya-GX/internal/data/archive"
	"github.com/Spelunkern/Shaiya-GX/internal/data/world"
	"github.com/Spelunkern/Shaiya-GX/internal/render"
	"github.com/Spelunkern/Shaiya-GX/internal/renderapi"
	"github.com/Spelunkern/Shaiya-GX/internal/scene"
)

type mapDungeonPlacement struct {
	geometry *DungeonGeometry
	matrix   render.M4
}

// MapScene owns GPU resources for a single native field or dungeon.
type MapScene struct {
	layout            *world.WLD
	terrain           *FieldTerrain
	water             *FieldWater
	dungeons          map[string]*DungeonGeometry
	dungeonPlacements []mapDungeonPlacement
	sky               *FieldSky
	pass              *Terrain
	placed            *PlacedModels
	animated          *PlacedVANI
	effects           *MapEffects
}

func (device *Device) LoadMapScene(assets *archive.Archive, exe string, backend renderapi.Backend, stem string) (_ *MapScene, resultErr error) {
	raw, err := assets.ReadFile("world/" + stem + ".wld")
	if err != nil {
		return nil, err
	}
	wld, err := world.ParseWLD(raw)
	if err != nil {
		return nil, err
	}
	s := &MapScene{layout: wld}
	defer func() {
		if resultErr != nil {
			s.Close()
		}
	}()
	s.dungeons = make(map[string]*DungeonGeometry)
	loadDungeon := func(name string, matrix render.M4) error {
		geometry := s.dungeons[name]
		if geometry == nil {
			var err error
			geometry, err = device.LoadDungeonGeometry(assets, name)
			if err != nil {
				return err
			}
			s.dungeons[name] = geometry
		}
		s.dungeonPlacements = append(s.dungeonPlacements, mapDungeonPlacement{geometry, matrix})
		return nil
	}
	if wld.Dungeon {
		if err := loadDungeon(wld.Layout, render.Identity()); err != nil {
			return nil, err
		}
	} else {
		for name, matrix := range scene.PlacedDungeonTransforms(wld) {
			if err := loadDungeon(name, matrix); err != nil {
				clientlog.Warnf("placed dungeon %s: %v", name, err)
			}
		}
		vs, fs, err := LoadShaders(exe, backend, "terrain")
		if err != nil {
			return nil, err
		}
		s.pass, err = device.NewTerrain(vs, fs)
		if err != nil {
			return nil, err
		}
		vs, fs, err = LoadShaders(exe, backend, "terrain_layers")
		if err != nil {
			return nil, err
		}
		if err := s.pass.enableLayerBatching(vs, fs); err != nil {
			return nil, err
		}
		s.terrain, err = device.LoadFieldTerrain(assets, stem, wld)
		if err != nil {
			return nil, err
		}
	}
	s.water, err = device.LoadFieldWater(assets, wld, func() ([]byte, []byte, error) {
		return LoadShaders(exe, backend, "water")
	})
	if err != nil {
		return nil, err
	}
	s.sky, err = device.LoadFieldSky(assets, wld)
	if err != nil {
		return nil, err
	}
	s.placed, err = device.LoadPlacedModels(assets, wld)
	if err != nil {
		return nil, err
	}
	s.animated, err = device.LoadPlacedVANI(assets, wld)
	if err != nil {
		return nil, err
	}
	s.effects, err = device.LoadMapEffects(assets, wld)
	if err != nil {
		return nil, err
	}
	return s, nil
}

// Physics builds the same scene.World used by App locomotion and camera.
func (s *MapScene) Physics(assets *scene.Assets) (*scene.World, error) {
	return scene.LoadWorldPhysics(assets, s.layout)
}

func (s *MapScene) Height(x, z float32) float32 {
	if s.terrain == nil {
		return 0
	}
	return s.terrain.Height(x, z)
}

// DrawPreview draws the roster or creation stage around the actor submitted by App.
func (s *MapScene) DrawPreview(device *Device, meshes *StaticModels, particles *ParticleBatches, eye, target render.V3, aspect float32, elapsed, dt float64, drawActor func() error) error {
	frame := render.WorldFrame{
		Eye:           eye,
		View:          render.LookAtLH(eye, target, render.V3{0, 1, 0}),
		Projection:    render.PerspectiveFovLH(math.Pi/4, aspect, .1, 400),
		SkyProjection: render.PerspectiveFovLH(math.Pi/4, aspect, 10, 100000),
		Elapsed:       elapsed, DT: dt, MapEffects: true,
	}
	if !s.layout.Dungeon || s.layout.HasDungeonFog() {
		frame.Fog = render.V3(s.layout.FogColor).Scale(1.0 / 255)
		frame.FogStart, frame.FogEnd = s.layout.FogStart, s.layout.FogEnd
	}
	return s.DrawWorld(device, meshes, particles, frame, drawActor, nil, nil)
}

// SetTerrainHalo supplies the original personal-light texture for the terrain pass.
func (s *MapScene) SetTerrainHalo(texture *Texture, feet render.V3) {
	if s.pass == nil {
		return
	}
	s.pass.halo, s.pass.haloCenter = texture, feet
	if texture != nil {
		s.pass.haloProjector = render.TerrainHaloProjector(feet)
	}
}

// DrawWorld submits the map and actor batches with the shared App camera.
func (s *MapScene) DrawWorld(device *Device, meshes *StaticModels, particles *ParticleBatches, frame render.WorldFrame, drawActors func() error, drawSurfaceEffects func(*StaticModels) error, drawCaptureEffects func(render.M4) error) error {
	device.SetWorldFog(frame.Fog, frame.FogStart, frame.FogEnd)
	s.sky.Advance(float32(frame.DT))
	clear := uint32(0x000000ff)
	if frame.Underwater || frame.Overcast > 0 {
		clear = waterCaptureColor(frame.Fog)
	}
	if frame.Underwater {
		device.BeginSky(frame.View, frame.SkyProjection, clear)
	} else if err := s.sky.Draw(device, meshes, frame.Eye, frame.View, frame.SkyProjection, clear, frame.Overcast); err != nil {
		return err
	}
	device.SetWorldCamera(frame.View, frame.Projection)
	if err := s.drawOpaque(meshes, frame.View, frame.Projection, frame.Elapsed); err != nil {
		return err
	}
	mainCamera := scene.EffectCamera{Eye: frame.Eye, View: frame.View, Projection: frame.Projection}
	var captureCamera scene.EffectCamera
	var captureCull render.M4
	if frame.WaterEffects {
		clear := waterCaptureColor(frame.SurfaceFog)
		device.SetWorldFog(frame.SurfaceFog, frame.SurfaceFogStart, frame.SurfaceFogEnd)
		err := s.water.CaptureWaterSurface(device, frame.Eye, frame.View, frame.Projection, clear, frame.Underwater, frame.Overcast, frame.DT,
			func(eye render.V3, view, cull render.M4, redraw bool) error {
				captureCamera = scene.EffectCamera{Eye: eye, View: view, Projection: frame.Projection}
				captureCull = cull
				if !redraw {
					return nil
				}
				if err := s.sky.Draw(device, meshes, eye, view, frame.SkyProjection, clear, frame.Overcast); err != nil {
					return err
				}
				return s.drawOpaque(meshes, view, cull, frame.Elapsed)
			})
		device.SetWorldFog(frame.Fog, frame.FogStart, frame.FogEnd)
		if err != nil {
			return err
		}
	}
	if err := drawActors(); err != nil {
		return err
	}
	surface, err := s.water.Draw(meshes, frame.View, frame.Projection, frame.Elapsed, frame.WaterEffects)
	if err != nil {
		return err
	}
	if frame.MapEffects {
		if captureCamera.Projection != (render.M4{}) {
			s.effects.Prepare(float32(frame.DT), mainCamera, captureCamera)
		} else {
			s.effects.Prepare(float32(frame.DT), mainCamera)
		}
	}
	if err := device.FinishWaterCapture(func() error {
		device.SetWorldFog(frame.SurfaceFog, frame.SurfaceFogStart, frame.SurfaceFogEnd)
		defer device.SetWorldFog(frame.Fog, frame.FogStart, frame.FogEnd)
		if drawCaptureEffects != nil {
			if err := drawCaptureEffects(captureCamera.View); err != nil {
				return err
			}
		}
		if err := s.animated.DrawBlended(meshes, captureCamera.View, captureCull, frame.Elapsed); err != nil {
			return err
		}
		if frame.MapEffects {
			return s.effects.DrawPrepared(meshes, particles, captureCamera)
		}
		return nil
	}); err != nil {
		return err
	}
	if err := s.animated.DrawBlended(surface, frame.View, frame.Projection, frame.Elapsed); err != nil {
		return err
	}
	if drawSurfaceEffects != nil {
		if err := drawSurfaceEffects(surface); err != nil {
			return err
		}
	}
	if frame.MapEffects {
		return s.effects.DrawPrepared(surface, particles, mainCamera)
	}
	return nil
}

func waterCaptureColor(fog render.V3) uint32 {
	return uint32(fog[0]*255+.5)<<24 | uint32(fog[1]*255+.5)<<16 | uint32(fog[2]*255+.5)<<8 | 255
}

func (s *MapScene) drawOpaque(meshes *StaticModels, view, projection render.M4, elapsed float64) error {
	frustum := render.ViewFrustum(view, projection)
	if s.terrain != nil {
		if err := s.terrain.Draw(s.pass, frustum); err != nil {
			return err
		}
	}
	for _, placement := range s.dungeonPlacements {
		if err := placement.geometry.Draw(meshes, placement.matrix, frustum); err != nil {
			return err
		}
	}
	if err := s.placed.Draw(meshes, elapsed, frustum); err != nil {
		return err
	}
	return s.animated.DrawOpaque(meshes, view, projection, elapsed)
}

func (s *MapScene) Close() {
	if s == nil {
		return
	}
	s.effects.Close()
	s.water.Close()
	for _, geometry := range s.dungeons {
		geometry.Close()
	}
	s.sky.Close()
	s.animated.Close()
	s.placed.Close()
	if s.terrain != nil {
		s.terrain.Close()
	}
	s.pass.Close()
}
