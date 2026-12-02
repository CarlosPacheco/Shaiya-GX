//go:build gx_bgfx && cgo && (windows || darwin || (linux && !x11 && !wayland))

package main

import (
	"github.com/Spelunkern/Shaiya-GX/internal/bgfxgpu"
	"github.com/Spelunkern/Shaiya-GX/internal/data/archive"
	"github.com/Spelunkern/Shaiya-GX/internal/data/world"
	"github.com/Spelunkern/Shaiya-GX/internal/render"
)

type probeTerrain struct {
	*bgfxgpu.FieldTerrain
	size float32
}

func loadTerrain(assets *archive.Archive, device *bgfxgpu.Device, name string) (*probeTerrain, error) {
	raw, err := assets.ReadFile("world/" + name + ".wld")
	if err != nil {
		return nil, err
	}
	wld, err := world.ParseWLD(raw)
	if err != nil {
		return nil, err
	}
	terrain, err := device.LoadFieldTerrain(assets, name, wld)
	if err != nil {
		return nil, err
	}
	return &probeTerrain{FieldTerrain: terrain, size: float32(wld.MapSize)}, nil
}

func (t *probeTerrain) close() { t.Close() }

func (t *probeTerrain) draw(device *bgfxgpu.Device, pass *bgfxgpu.Terrain, width, height int) error {
	size := t.size
	center := render.V3{size / 2, t.Height(size/2, size/2), size / 2}
	eye := center.Add(render.V3{size * .18, size * .68, -size * .72})
	view := render.LookAtLH(eye, center, render.V3{0, 1, 0})
	projection := render.PerspectiveFovLH(.85, float32(width)/float32(height), 1, size*4)
	device.SetWorldCamera(view, projection)
	return t.Draw(pass, render.ViewFrustum(view, projection))
}
