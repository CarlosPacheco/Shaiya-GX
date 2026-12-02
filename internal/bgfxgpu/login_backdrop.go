//go:build gx_bgfx && cgo && (windows || darwin || (linux && !x11 && !wayland))

package bgfxgpu

import (
	"math"

	"github.com/Spelunkern/Shaiya-GX/internal/data/archive"
	img "github.com/Spelunkern/Shaiya-GX/internal/data/image"
	"github.com/Spelunkern/Shaiya-GX/internal/data/world"
	"github.com/Spelunkern/Shaiya-GX/internal/render"
	"github.com/Spelunkern/Shaiya-GX/internal/scene"
)

const (
	loginSmokeModel = "Entity/Building/Logineffect_smoke01a.SMOD"
	loginRearModel  = "Entity/Building/login_effect_back01a.SMOD"
	loginRockModel  = "Entity/Building/Login_floatrock.SMOD"
)

type LoginBackdrop struct {
	dungeon    *DungeonGeometry
	placed     *PlacedModels
	animated   *PlacedVANI
	effects    *MapEffects
	sky        *Mesh
	skyTexture *Texture
}

func (device *Device) LoadLoginBackdrop(assets *archive.Archive) (_ *LoginBackdrop, resultErr error) {
	raw, err := assets.ReadFile("world/login3.wld")
	if err != nil {
		return nil, err
	}
	w, err := world.ParseWLD(raw)
	if err != nil {
		return nil, err
	}
	dungeon, err := device.LoadDungeonGeometry(assets, w.Layout)
	if err != nil {
		return nil, err
	}
	s := &LoginBackdrop{dungeon: dungeon}
	defer func() {
		if resultErr != nil {
			s.Close()
		}
	}()
	s.placed, err = device.LoadPlacedModels(assets, w)
	if err != nil {
		return nil, err
	}
	for _, model := range [...]string{loginSmokeModel, loginRearModel, loginRockModel} {
		if err := s.placed.PrepareModel(model); err != nil {
			return nil, err
		}
	}
	s.animated, err = device.LoadPlacedVANI(assets, w)
	if err != nil {
		return nil, err
	}
	s.effects, err = device.LoadMapEffects(assets, w)
	if err != nil {
		return nil, err
	}
	const skyFile = "Sky/login_sky.dds"
	raw, err = assets.ReadFile(skyFile)
	if err != nil {
		return nil, err
	}
	pixels, err := img.DecodeResource(skyFile, raw)
	if err != nil {
		return nil, err
	}
	s.skyTexture, err = device.UploadTexture(pixels)
	if err != nil {
		return nil, err
	}
	normal := render.V3{0, 0, -1}
	s.sky, err = device.NewMesh([]render.Vertex{
		{Pos: render.V3{-1, -1, 0}, Normal: normal, UV: [2]float32{0, 1}},
		{Pos: render.V3{-1, 1, 0}, Normal: normal, UV: [2]float32{0, 0}},
		{Pos: render.V3{1, 1, 0}, Normal: normal, UV: [2]float32{1, 0}},
		{Pos: render.V3{1, -1, 0}, Normal: normal, UV: [2]float32{1, 1}},
		{Pos: render.V3{-1, -11, 0}, Normal: normal, UV: [2]float32{0, 1}},
		{Pos: render.V3{1, -11, 0}, Normal: normal, UV: [2]float32{1, 1}},
	}, []uint32{0, 1, 2, 0, 2, 3, 4, 0, 3, 4, 3, 5})
	if err != nil {
		return nil, err
	}
	return s, nil
}

func (s *LoginBackdrop) Draw(device *Device, models *StaticModels, particles *ParticleBatches, motion scene.LoginMotion, aspect float32, dt float64) error {
	eye := motion.Camera.Eye
	view := render.LookAtLH(eye, scene.LoginTarget, render.V3{0, 1, 0})
	device.BeginSky(view, render.PerspectiveFovLH(math.Pi/4, aspect, 10, 100000), 0x000000ff)
	forward := scene.LoginTarget.Sub(eye).Norm()
	center := eye.Add(forward.Scale(8000))
	model := render.M4{10000, 0, 0, 0, 0, 5000, 0, 0, 0, 0, 1, 0, center[0], center[1], center[2], 1}
	if err := models.Draw(s.sky, StaticMaterial{Texture: s.skyTexture, LightDir: render.V3{0, -1, 0}, Ambient: 0xbb / 255.0, Sky: true, Clamp: true, AlphaRef: -1}, model); err != nil {
		return err
	}
	glow := StaticMaterial{Sky: true, Additive: true, Unlit: true, AlphaRef: -1}
	if err := s.placed.DrawModel(models, loginSmokeModel, motion.SmokeTransform(), glow); err != nil {
		return err
	}
	if err := s.placed.DrawModel(models, loginRearModel, scene.LoginRearWorld(), glow); err != nil {
		return err
	}
	projection := render.PerspectiveFovLH(math.Pi/4, aspect, 1, 400)
	device.SetWorldCamera(view, projection)
	frustum := render.ViewFrustum(view, projection)
	if err := s.dungeon.Draw(models, render.Identity(), frustum); err != nil {
		return err
	}
	if err := s.placed.Draw(models, motion.Elapsed, frustum); err != nil {
		return err
	}
	if err := s.animated.DrawOpaque(models, view, projection, motion.Elapsed); err != nil {
		return err
	}
	rock := StaticMaterial{AlphaRef: .5, LightDir: render.V3{-1, -1, -1}, Ambient: 128.0 / 255}
	if err := s.placed.DrawModel(models, loginRockModel, scene.LoginRockWorld(), rock); err != nil {
		return err
	}
	if err := s.animated.DrawBlended(models, view, projection, motion.Elapsed); err != nil {
		return err
	}
	return s.effects.Draw(models, particles, view, projection, eye, float32(dt))
}

func (s *LoginBackdrop) Close() {
	if s == nil {
		return
	}
	s.sky.Close()
	s.skyTexture.Close()
	s.effects.Close()
	s.animated.Close()
	s.placed.Close()
	s.dungeon.Close()
}
