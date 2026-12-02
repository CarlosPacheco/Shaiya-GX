//go:build gx_bgfx && cgo && (windows || darwin || (linux && !x11 && !wayland))

package bgfxgpu

import (
	"fmt"
	"path"
	"strings"

	"github.com/Spelunkern/Shaiya-GX/internal/data/archive"
	gximage "github.com/Spelunkern/Shaiya-GX/internal/data/image"
	"github.com/Spelunkern/Shaiya-GX/internal/data/world"
	"github.com/Spelunkern/Shaiya-GX/internal/render"
	"github.com/Spelunkern/Shaiya-GX/internal/scene"
)

type fieldTerrainSection struct {
	mesh             *Mesh
	layers           []TerrainLayer
	lightmap         *Texture
	minimum, maximum render.V3
}

type FieldTerrain struct {
	geometry *scene.World
	sections []fieldTerrainSection
	textures map[string]*Texture
	blocks   *Texture
}

func (device *Device) LoadFieldTerrain(assets *archive.Archive, name string, parsed *world.WLD) (_ *FieldTerrain, retErr error) {
	var err error
	if parsed.Dungeon {
		return nil, fmt.Errorf("%s is a dungeon", name)
	}
	t := &FieldTerrain{geometry: &scene.World{WLD: parsed}, textures: make(map[string]*Texture)}
	defer func() {
		if retErr != nil {
			t.Close()
		}
	}()
	texture := func(file string) (*Texture, error) {
		key := strings.ToLower(file)
		if existing, ok := t.textures[key]; ok {
			return existing, nil
		}
		if _, ok := assets.Lookup(file); !ok {
			t.textures[key] = nil
			return nil, nil
		}
		raw, err := assets.ReadFile(file)
		if err != nil {
			return nil, err
		}
		decoded, err := gximage.DecodeResource(file, raw)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", file, err)
		}
		uploaded, err := device.uploadWorldTexture(decoded)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", file, err)
		}
		t.textures[key] = uploaded
		return uploaded, nil
	}
	if side, blockBits := parsed.TerrainLayerBlocks(); side != 0 {
		pixels := make([]byte, 4*len(blockBits))
		for i, bit := range blockBits {
			pixels[i*4], pixels[i*4+3] = bit, 255
		}
		t.blocks, err = device.UploadTexture(gximage.Texture{RGBA: &gximage.RGBA{W: side, H: side, Pix: pixels}})
		if err != nil {
			return nil, err
		}
	}
	for g := range t.geometry.TerrainGeometry() {
		assetStem := scene.TerrainSectionAssetStem(name, g.X, g.Z)
		lightmap, err := texture(assetStem + "_L.dds")
		if err != nil {
			return nil, err
		}
		section := fieldTerrainSection{lightmap: lightmap}
		for i, layer := range parsed.Layers {
			if strings.TrimSpace(layer.Texture) == "" {
				continue
			}
			tile, err := texture("Terrain/Detail/" + scene.DDSName(path.Base(layer.Texture)))
			if err != nil {
				return nil, err
			}
			mask, err := texture(fmt.Sprintf("%s_A%d.dds", assetStem, i))
			if err != nil {
				return nil, err
			}
			if tile != nil && mask != nil {
				section.layers = append(section.layers, TerrainLayer{Mask: mask, Tile: tile, TileSize: layer.TileSize, LayerBit: 1 << i})
			}
		}
		if len(section.layers) == 0 {
			continue
		}
		section.mesh, err = device.NewMesh(g.Vertices, g.Indices)
		if err != nil {
			return nil, err
		}
		section.minimum, section.maximum = g.Vertices[0].Pos, g.Vertices[0].Pos
		for _, vertex := range g.Vertices[1:] {
			for axis, value := range vertex.Pos {
				section.minimum[axis] = min(section.minimum[axis], value)
				section.maximum[axis] = max(section.maximum[axis], value)
			}
		}
		t.sections = append(t.sections, section)
	}
	if len(t.sections) == 0 {
		return nil, fmt.Errorf("no textured terrain sections for field %s", name)
	}
	return t, nil
}

func (t *FieldTerrain) Close() {
	for _, s := range t.sections {
		s.mesh.Close()
	}
	for _, texture := range t.textures {
		texture.Close()
	}
	t.blocks.Close()
}

func (t *FieldTerrain) Height(x, z float32) float32 { return t.geometry.Height(x, z) }

func (t *FieldTerrain) Draw(pass *Terrain, frustum render.Frustum) error {
	for _, section := range t.sections {
		if !frustum.BoxVisible(section.minimum, section.maximum) {
			continue
		}
		if err := pass.Draw(section.mesh, section.layers, section.lightmap, t.blocks); err != nil {
			return err
		}
		pass.drawHalo(section)
	}
	return nil
}
