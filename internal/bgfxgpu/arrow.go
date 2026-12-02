//go:build gx_bgfx && cgo && (windows || darwin || (linux && !x11 && !wayland))

package bgfxgpu

import (
	"github.com/Spelunkern/Shaiya-GX/internal/data/archive"
	"github.com/Spelunkern/Shaiya-GX/internal/render"
	"github.com/Spelunkern/Shaiya-GX/internal/scene"
)

// ProjectileModel owns the geometry and material of one ranged weapon model.
type ProjectileModel struct {
	mesh     *Mesh
	texture  *Texture
	alphaRef float32
}

func (d *Device) LoadArrow(assets *archive.Archive) (*ProjectileModel, error) {
	vertices, indices, err := scene.ArrowGeometry(assets.ReadFile)
	if err != nil {
		return nil, err
	}
	return d.loadProjectileModel(assets, vertices, indices, scene.ArrowTexture, true)
}

func (d *Device) LoadThrownWeapon(assets *scene.Assets, prefix string, typ, model uint8) (*ProjectileModel, error) {
	spec, err := assets.HeldItem(prefix, typ, model, false)
	if err != nil {
		return nil, err
	}
	return d.loadProjectileModel(assets.Arc, spec.Vertices, spec.Indices, spec.Texture, spec.Cutout)
}

func (d *Device) loadProjectileModel(assets *archive.Archive, vertices []render.Vertex, indices []uint32, file string, cutout bool) (*ProjectileModel, error) {
	mesh, err := d.NewMesh(vertices, indices)
	if err != nil {
		return nil, err
	}
	texture, err := uploadObjectTexture(d, assets, make(map[string]*Texture), file, false)
	if err != nil {
		mesh.Close()
		return nil, err
	}
	alpha := float32(-1)
	if cutout {
		alpha = .5
	}
	return &ProjectileModel{mesh: mesh, texture: texture, alphaRef: alpha}, nil
}

func (a *ProjectileModel) Draw(models *StaticModels, transform render.M4) error {
	return models.Draw(a.mesh, StaticMaterial{Texture: a.texture, AlphaRef: a.alphaRef, LightDir: render.V3{-1, -1, -1}, Ambient: 128.0 / 255}, transform)
}

func (a *ProjectileModel) Close() {
	if a != nil {
		a.mesh.Close()
		a.texture.Close()
	}
}
