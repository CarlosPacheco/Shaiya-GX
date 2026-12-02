//go:build gx_bgfx && cgo && (windows || darwin || (linux && !x11 && !wayland))

package bgfxgpu

import (
	"fmt"
	"path"
	"strings"

	"github.com/Spelunkern/Shaiya-GX/internal/data/archive"
	img "github.com/Spelunkern/Shaiya-GX/internal/data/image"
	"github.com/Spelunkern/Shaiya-GX/internal/data/world"
	"github.com/Spelunkern/Shaiya-GX/internal/render"
	"github.com/Spelunkern/Shaiya-GX/internal/scene"
)

type dungeonPart struct {
	mesh           *Mesh
	material       StaticMaterial
	center, extent render.V3
}

// DungeonGeometry holds the GPU data for a native lightmapped DG layout.
type DungeonGeometry struct {
	parts    []dungeonPart
	textures map[string]*Texture
}

func (d *Device) LoadDungeonGeometry(assets *archive.Archive, layout string) (_ *DungeonGeometry, resultErr error) {
	raw, err := assets.ReadFile("world/dungeon/" + layout)
	if err != nil {
		return nil, err
	}
	source, err := world.ParseDG(raw)
	if err != nil {
		return nil, err
	}
	g := &DungeonGeometry{textures: make(map[string]*Texture)}
	defer func() {
		if resultErr != nil {
			g.Close()
		}
	}()
	lookup := scene.NewAssets(assets)
	texture := func(file string) (*Texture, error) {
		if found := g.textures[file]; found != nil {
			return found, nil
		}
		var pixels img.Texture
		if file == "" {
			pixels = img.Texture{RGBA: &img.RGBA{W: 1, H: 1, Pix: []byte{255, 255, 255, 255}}}
		} else {
			raw, err := assets.ReadFile(file)
			if err != nil {
				return nil, err
			}
			pixels, err = img.DecodeResource(file, raw)
			if err != nil {
				return nil, fmt.Errorf("%s: %w", file, err)
			}
		}
		t, err := d.UploadTexture(pixels)
		if err == nil {
			g.textures[file] = t
		}
		return t, err
	}

	stem := strings.TrimSuffix(layout, path.Ext(layout))
	var walkErr error
	source.Root.Walk(func(node *world.DGNode) {
		if walkErr != nil {
			return
		}
		for _, group := range node.Groups {
			file := ""
			if group.Texture >= 0 && int(group.Texture) < len(source.Textures) {
				file, _ = lookup.FindTextureFile(source.Textures[group.Texture])
			}
			diffuse, err := texture(file)
			if err != nil {
				walkErr = err
				return
			}
			for _, part := range group.Meshes {
				vertices, indices := scene.DGMeshGeometry(part)
				if len(indices) == 0 {
					continue
				}
				material := StaticMaterial{Texture: diffuse, Ambient: 1, LightDir: render.V3{0, -1, 0}, AlphaRef: render.NativeWorldAlphaRef(true)}
				if part.Lightmap >= 0 && part.Lightmap < source.Lightmaps {
					name := fmt.Sprintf("world/dungeon/%s/%s_L%d.dds", stem, stem, part.Lightmap)
					if _, exists := assets.Lookup(name); exists {
						material.Lightmap, err = texture(name)
						if err != nil {
							walkErr = err
							return
						}
					}
				}
				mesh, err := d.NewMesh(vertices, indices)
				if err != nil {
					walkErr = err
					return
				}
				bounds := placedBounds{lo: vertices[0].Pos, hi: vertices[0].Pos}
				for _, v := range vertices[1:] {
					bounds.include(placedBounds{lo: v.Pos, hi: v.Pos})
				}
				g.parts = append(g.parts, dungeonPart{mesh: mesh, material: material,
					center: bounds.lo.Add(bounds.hi).Scale(.5), extent: bounds.hi.Sub(bounds.lo).Scale(.5)})
			}
		}
	})
	if walkErr != nil {
		return nil, walkErr
	}
	return g, nil
}

func (g *DungeonGeometry) Draw(pass *StaticModels, matrix render.M4, frustum render.Frustum) error {
	for _, part := range g.parts {
		lo, hi := transformPlacedBounds(part.center, part.extent, matrix)
		if !(placedBounds{lo, hi}).visible(frustum, pass.device.reflecting && !pass.device.waterTransmission) {
			continue
		}
		if err := pass.Draw(part.mesh, part.material, matrix); err != nil {
			return err
		}
	}
	return nil
}

func (g *DungeonGeometry) Close() {
	for _, part := range g.parts {
		part.mesh.Close()
	}
	for _, texture := range g.textures {
		texture.Close()
	}
	g.parts = nil
	clear(g.textures)
}
