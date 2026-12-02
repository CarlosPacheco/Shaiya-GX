//go:build gx_bgfx && cgo && (windows || darwin || (linux && !x11 && !wayland))

package bgfxgpu

import (
	"math"
	"path"
	"strings"

	"github.com/Spelunkern/Shaiya-GX/internal/clientlog"
	"github.com/Spelunkern/Shaiya-GX/internal/data/archive"
	img "github.com/Spelunkern/Shaiya-GX/internal/data/image"
	"github.com/Spelunkern/Shaiya-GX/internal/data/world"
	"github.com/Spelunkern/Shaiya-GX/internal/render"
	"github.com/Spelunkern/Shaiya-GX/internal/scene"
)

type placedPart struct {
	mesh           *Mesh
	texture        *Texture
	cullBack       bool
	center, extent render.V3
}

type placedInstance struct {
	parts  []placedPart
	matrix render.M4
	axis   render.V3
	speed  float32
	mani   bool
	bounds []placedBounds
}

// PlacedModels holds shared GPU meshes and all the native WLD transforms.
type PlacedModels struct {
	device     *Device
	assets     *archive.Archive
	models     map[string][]placedPart
	textures   map[string]*Texture
	instances  []placedInstance
	batch      []render.M4
	visibility placedVisibility
	drawCache  [2]placedDrawCache
}

func (d *Device) LoadPlacedModels(assets *archive.Archive, source *world.WLD) (*PlacedModels, error) {
	p := &PlacedModels{device: d, assets: assets, models: make(map[string][]placedPart), textures: make(map[string]*Texture)}
	for name, matrix := range scene.StaticPlacements(source) {
		if err := p.append(name, placedInstance{matrix: matrix}); err != nil {
			p.Close()
			return nil, err
		}
	}
	for m := range scene.ManiPlacements(scene.NewAssets(assets), source) {
		if err := p.append(m.File, placedInstance{matrix: m.Base, axis: m.Axis, speed: m.Speed, mani: true}); err != nil {
			p.Close()
			return nil, err
		}
	}
	p.visibility.build(len(p.instances), func(i int) (placedBounds, bool) {
		parts := p.instances[i].bounds
		if len(parts) == 0 {
			return placedBounds{}, false
		}
		bounds := parts[0]
		for _, part := range parts[1:] {
			bounds.include(part)
		}
		return bounds, true
	})
	return p, nil
}

func (p *PlacedModels) append(name string, inst placedInstance) error {
	if err := p.PrepareModel(name); err != nil {
		return err
	}
	if parts := p.models[strings.ToLower(name)]; len(parts) != 0 {
		inst.parts = parts
		if inst.speed == 0 {
			inst.bounds = make([]placedBounds, len(parts))
			for i, part := range parts {
				inst.bounds[i].lo, inst.bounds[i].hi = part.bounds(inst.matrix)
			}
		}
		p.instances = append(p.instances, inst)
	}
	return nil
}

// PrepareModel uploads a named SMOD into the shared placement cache.
func (p *PlacedModels) PrepareModel(name string) error {
	key := strings.ToLower(name)
	parts, cached := p.models[key]
	if !cached {
		raw, err := p.assets.ReadFile(name)
		if err != nil {
			clientlog.Warnf("SMOD %s: %v", name, err)
			p.models[key] = nil
			return nil
		}
		source, err := world.ParseSMOD(raw)
		if err != nil {
			clientlog.Warnf("SMOD %s: %v", name, err)
			p.models[key] = nil
			return nil
		}
		source, culled := scene.PrepareStaticSurfaces(source)
		for i, part := range source.Meshes {
			vertices, indices := scene.StaticMeshGeometry(part)
			if len(indices) == 0 {
				continue
			}
			texture, err := p.texture(part.Texture)
			if err != nil {
				return err
			}
			mesh, err := p.device.NewMesh(vertices, indices)
			if err != nil {
				return err
			}
			lo, hi := vertices[0].Pos, vertices[0].Pos
			for _, vertex := range vertices[1:] {
				for axis, value := range vertex.Pos {
					lo[axis] = min(lo[axis], value)
					hi[axis] = max(hi[axis], value)
				}
			}
			parts = append(parts, placedPart{mesh: mesh, texture: texture, cullBack: culled[i] && !strings.HasPrefix(key, "entity/object/"),
				center: lo.Add(hi).Scale(.5), extent: hi.Sub(lo).Scale(.5)})
			p.models[key] = parts
		}
	}
	p.models[key] = parts
	return nil
}

// DrawModel draws a prepared resource with an explicit placement and material.
func (p *PlacedModels) DrawModel(models *StaticModels, name string, matrix render.M4, material StaticMaterial) error {
	for _, part := range p.models[strings.ToLower(name)] {
		material.Texture = part.texture
		if err := models.Draw(part.mesh, material, matrix); err != nil {
			return err
		}
	}
	return nil
}

func (p *PlacedModels) texture(name string) (*Texture, error) {
	file := ""
	if name != "" {
		file = "Entity/Texture/" + scene.DDSName(path.Base(strings.ReplaceAll(name, `\`, "/")))
	}
	return uploadObjectTexture(p.device, p.assets, p.textures, file, true)
}

func uploadObjectTexture(device *Device, assets *archive.Archive, textures map[string]*Texture, file string, world bool) (*Texture, error) {
	key := strings.ToLower(file)
	if texture, ok := textures[key]; ok {
		return texture, nil
	}
	data := img.Texture{RGBA: &img.RGBA{W: 1, H: 1, Pix: []byte{255, 255, 255, 255}}}
	if file != "" {
		if raw, err := assets.ReadFile(file); err == nil {
			if decoded, err := img.DecodeResource(file, raw); err == nil {
				data = decoded
			}
		}
	}
	upload := device.UploadTexture
	if world {
		upload = device.uploadWorldTexture
	}
	texture, err := upload(data)
	if err == nil {
		textures[key] = texture
	}
	return texture, err
}

type placedDraw struct {
	instance int
	part     int
}

type placedDrawCache struct {
	frustum render.Frustum
	valid   bool
	draws   []placedDraw
}

func (p *PlacedModels) visibleParts(frustum render.Frustum, reflecting bool) []placedDraw {
	cache := &p.drawCache[0]
	if reflecting {
		cache = &p.drawCache[1]
	}
	if cache.valid && cache.frustum == frustum {
		return cache.draws
	}
	cache.draws = cache.draws[:0]
	for _, i := range p.visibility.visible(frustum, reflecting) {
		inst := &p.instances[i]
		if inst.speed != 0 {
			cache.draws = append(cache.draws, placedDraw{instance: i, part: -1})
			continue
		}
		for j, bounds := range inst.bounds {
			if bounds.visible(frustum, reflecting) {
				cache.draws = append(cache.draws, placedDraw{instance: i, part: j})
			}
		}
	}
	cache.frustum, cache.valid = frustum, true
	return cache.draws
}

func (p *PlacedModels) Draw(models *StaticModels, elapsed float64, frustum render.Frustum) error {
	var mesh *Mesh
	var material StaticMaterial
	batch := p.batch[:0]
	defer func() { p.batch = batch[:0] }()
	reflecting := models.device.reflecting
	light := models.placedLight()
	submit := func(part placedPart, inst *placedInstance, matrix render.M4) error {
		next := StaticMaterial{Texture: part.texture, CullBack: part.cullBack, AlphaRef: render.NativeWorldAlphaRef(inst.mani), LightDir: light, Ambient: 128.0 / 255}
		if part.mesh != mesh || next != material {
			if err := models.drawPlaced(mesh, material, batch); err != nil {
				return err
			}
			batch = batch[:0]
			mesh, material = part.mesh, next
		}
		batch = append(batch, matrix)
		return nil
	}
	for _, draw := range p.visibleParts(frustum, reflecting) {
		inst := &p.instances[draw.instance]
		if draw.part >= 0 {
			if err := submit(inst.parts[draw.part], inst, inst.matrix); err != nil {
				return err
			}
			continue
		}
		matrix := scene.ManiTransform(inst.matrix, inst.axis, inst.speed, elapsed)
		for _, part := range inst.parts {
			lo, hi := part.bounds(matrix)
			if (placedBounds{lo, hi}).visible(frustum, reflecting) {
				if err := submit(part, inst, matrix); err != nil {
					return err
				}
			}
		}
	}
	return models.drawPlaced(mesh, material, batch)
}

func (p placedPart) bounds(m render.M4) (minimum, maximum render.V3) {
	return transformPlacedBounds(p.center, p.extent, m)
}

func transformPlacedBounds(center, extent render.V3, m render.M4) (minimum, maximum render.V3) {
	for axis := range minimum {
		axisCenter := m[12+axis]
		var axisExtent float32
		for i := range center {
			coefficient := m[i*4+axis]
			axisCenter += center[i] * coefficient
			axisExtent += extent[i] * float32(math.Abs(float64(coefficient)))
		}
		minimum[axis], maximum[axis] = axisCenter-axisExtent-.001, axisCenter+axisExtent+.001
	}
	return
}

func (p *PlacedModels) Close() {
	if p == nil {
		return
	}
	for _, parts := range p.models {
		for _, part := range parts {
			part.mesh.Close()
		}
	}
	for _, texture := range p.textures {
		texture.Close()
	}
	clear(p.models)
	clear(p.textures)
	p.instances = nil
	p.visibility = placedVisibility{}
	p.drawCache = [2]placedDrawCache{}
}
