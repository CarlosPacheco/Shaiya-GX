//go:build gx_bgfx && cgo && (windows || darwin || (linux && !x11 && !wayland))

package bgfxgpu

import (
	"strings"

	"github.com/Spelunkern/Shaiya-GX/internal/data/archive"
	img "github.com/Spelunkern/Shaiya-GX/internal/data/image"
	"github.com/Spelunkern/Shaiya-GX/internal/data/world"
	"github.com/Spelunkern/Shaiya-GX/internal/render"
	"github.com/Spelunkern/Shaiya-GX/internal/scene"
)

// Effects owns the bgfx meshes and textures for portable EFT submissions.
type Effects struct {
	instances []particleInstance
	device    *Device
	assets    *archive.Archive
	textures  map[effectTextureKey]*render.Texture
	quads     [2]*Mesh
	geometry  map[uint64]*Mesh
}

type effectTextureKey struct {
	file  string
	world bool
}

type MapEffects struct {
	*Effects
	sim *scene.PortableMapEffects
}

func (d *Device) NewEffects(assets *archive.Archive) (*Effects, error) {
	f := &Effects{device: d, assets: assets, textures: map[effectTextureKey]*render.Texture{}, geometry: map[uint64]*Mesh{}}
	for i := range f.quads {
		vertices, indices := scene.EffectQuadGeometry(i != 0)
		mesh, err := d.NewMesh(vertices, indices)
		if err != nil {
			f.Close()
			return nil, err
		}
		f.quads[i] = mesh
	}
	return f, nil
}

func (d *Device) LoadMapEffects(assets *archive.Archive, wld *world.WLD) (*MapEffects, error) {
	f, err := d.NewEffects(assets)
	if err != nil {
		return nil, err
	}
	sim, err := scene.LoadPortableMapEffects(assets, wld, f.Texture)
	if err != nil {
		f.Close()
		return nil, err
	}
	return &MapEffects{f, sim}, nil
}

func (f *Effects) Texture(file string, world bool) *render.Texture {
	key := effectTextureKey{strings.ToLower(file), world}
	if tex, ok := f.textures[key]; ok {
		return tex
	}
	raw, err := f.assets.ReadFile(file)
	if err != nil {
		f.textures[key] = nil
		return nil
	}
	decoded, err := img.DecodeResource(file, raw)
	if err != nil {
		f.textures[key] = nil
		return nil
	}
	upload := f.device.UploadTexture
	if world {
		upload = f.device.uploadWorldTexture
	}
	texture, err := upload(decoded)
	if err != nil {
		f.textures[key] = nil
		return nil
	}
	width, height := texture.Size()
	f.textures[key] = render.NewExternalTexture(width, height, texture)
	return f.textures[key]
}

func (f *MapEffects) Draw(pass *StaticModels, batches *ParticleBatches, view, projection render.M4, eye render.V3, dt float32) error {
	return f.Submit(pass, batches, func(submit func(scene.EffectPacket) error) error {
		return f.sim.Draw(view, projection, eye, dt, submit)
	})
}

func (f *MapEffects) Prepare(dt float32, cameras ...scene.EffectCamera) {
	f.sim.Prepare(dt, cameras...)
}

func (f *MapEffects) DrawPrepared(pass *StaticModels, batches *ParticleBatches, camera scene.EffectCamera) error {
	return f.Submit(pass, batches, func(submit func(scene.EffectPacket) error) error {
		return f.sim.Submit(camera, submit)
	})
}

func (f *Effects) Submit(pass *StaticModels, batches *ParticleBatches, draw func(func(scene.EffectPacket) error) error) error {
	var meshBatch *Mesh
	var materialBatch StaticMaterial
	var source, destination int32
	instances := f.instances[:0]
	flush := func() error {
		if len(instances) == 0 {
			return nil
		}
		err := batches.draw(pass, meshBatch, materialBatch, source, destination, instances)
		instances = instances[:0]
		return err
	}
	err := draw(func(packet scene.EffectPacket) error {
		texture, ok := packet.Texture.Resource().(*Texture)
		if !ok {
			return nil
		}
		material := StaticMaterial{Texture: texture, Unlit: true, AlphaRef: -1, Clamp: packet.Clamp}
		var mesh *Mesh
		switch {
		case packet.GeometryID == 0 && packet.MirrorUV:
			mesh = f.quads[1]
		case packet.GeometryID == 0:
			mesh = f.quads[0]
		case !packet.Animated:
			mesh = f.geometry[packet.GeometryID]
			if mesh == nil {
				var err error
				mesh, err = f.device.NewMesh(packet.Vertices, packet.Indices)
				if err != nil {
					return err
				}
				f.geometry[packet.GeometryID] = mesh
			}
		}
		if mesh == nil || mesh != meshBatch || material != materialBatch || source != packet.Source || destination != packet.Destination {
			if err := flush(); err != nil {
				return err
			}
			meshBatch, materialBatch, source, destination = mesh, material, packet.Source, packet.Destination
		}
		if mesh == nil {
			return pass.drawEffect(nil, packet.Vertices, packet.Indices, material, packet.World, packet.Color, packet.Source, packet.Destination)
		}
		instances = append(instances, particleInstance{world: packet.World, color: packet.Color})
		return nil
	})
	if err == nil {
		err = flush()
	}
	f.instances = instances[:0]
	return err
}

func (f *MapEffects) Close() {
	if f != nil {
		f.Effects.Close()
	}
}

func (f *Effects) Close() {
	if f == nil {
		return
	}
	for _, t := range f.textures {
		t.Delete()
	}
	for _, m := range f.geometry {
		m.Close()
	}
	for _, m := range f.quads {
		m.Close()
	}
	clear(f.textures)
	clear(f.geometry)
	f.quads = [2]*Mesh{}
}
