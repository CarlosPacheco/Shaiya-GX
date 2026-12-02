//go:build gx_bgfx && cgo && (windows || darwin || (linux && !x11 && !wayland))

package bgfxgpu

import (
	"github.com/Spelunkern/Shaiya-GX/internal/data/archive"
	img "github.com/Spelunkern/Shaiya-GX/internal/data/image"
	"github.com/Spelunkern/Shaiya-GX/internal/render"
	"github.com/Spelunkern/Shaiya-GX/internal/scene"
)

type GroundItemModel struct {
	mesh    *Mesh
	texture *Texture
}

func (d *Device) LoadGroundItem(assets *archive.Archive, kind int) (*GroundItemModel, error) {
	vertices, indices, _, file, err := scene.ReadGroundModel(assets.ReadFile, kind)
	if err != nil {
		return nil, err
	}
	raw, err := assets.ReadFile(file)
	if err != nil {
		return nil, err
	}
	texture, err := img.DecodeResource(file, raw)
	if err != nil {
		return nil, err
	}
	tex, err := d.uploadTexture(texture, 0)
	if err != nil {
		return nil, err
	}
	mesh, err := d.NewMesh(vertices, indices)
	if err != nil {
		tex.Close()
		return nil, err
	}
	return &GroundItemModel{mesh: mesh, texture: tex}, nil
}

func (m *GroundItemModel) Draw(pass *StaticModels, matrices []render.M4, colors [][4]float32) {
	for i, matrix := range matrices {
		pass.DrawGroundItem(m.mesh, m.texture, matrix, colors[i][0])
	}
}

func (m *GroundItemModel) Close() {
	if m != nil {
		m.mesh.Close()
		m.texture.Close()
	}
}
