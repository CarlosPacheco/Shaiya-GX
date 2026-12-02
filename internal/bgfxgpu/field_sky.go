//go:build gx_bgfx && cgo && (windows || darwin || (linux && !x11 && !wayland))

package bgfxgpu

import (
	"path"
	"strings"

	"github.com/Spelunkern/Shaiya-GX/internal/data/archive"
	img "github.com/Spelunkern/Shaiya-GX/internal/data/image"
	"github.com/Spelunkern/Shaiya-GX/internal/data/world"
	"github.com/Spelunkern/Shaiya-GX/internal/render"
	"github.com/Spelunkern/Shaiya-GX/internal/scene"
)

type FieldSky struct {
	dome       *Mesh
	texture    *Texture
	overcast   *Texture
	clouds     [2]*Texture
	cloudQuads [2]*Mesh
	scroll     scene.SkyCloudScroll
}

func (d *Device) LoadFieldSky(assets *archive.Archive, wld *world.WLD) (_ *FieldSky, resultErr error) {
	name := strings.TrimSpace(wld.Sky)
	s := &FieldSky{}
	if name == "" {
		return s, nil
	}
	defer func() {
		if resultErr != nil {
			s.Close()
		}
	}()
	var err error
	s.texture, err = d.loadSkyTexture(assets, name)
	if err != nil {
		return nil, err
	}
	if _, png := assets.Lookup("Sky/sky_001.png"); png {
		s.overcast, err = d.loadSkyTexture(assets, "sky_001.bmp")
	} else if _, bmp := assets.Lookup("Sky/sky_001.bmp"); bmp {
		s.overcast, err = d.loadSkyTexture(assets, "sky_001.bmp")
	}
	if err != nil {
		return nil, err
	}
	raw, err := assets.ReadFile("Sky/sky.3DO")
	if err != nil {
		return nil, err
	}
	dome, err := world.Parse3DO(raw)
	if err != nil {
		return nil, err
	}
	vertices := make([]render.Vertex, len(dome.Vertices))
	for i, v := range dome.Vertices {
		vertices[i] = render.Vertex{Pos: render.V3(v.Pos), Normal: render.V3(v.Normal), UV: v.UV}
	}
	indices := make([]uint32, 0, len(dome.Faces)*3)
	for _, f := range dome.Faces {
		indices = append(indices, uint32(f[0]), uint32(f[1]), uint32(f[2]))
	}
	s.dome, err = d.NewMesh(vertices, indices)
	if err != nil {
		return nil, err
	}
	_, cloudIndices := scene.SkyCloudQuad(0)
	for i, asset := range [2]string{wld.CloudA, wld.CloudB} {
		name := strings.TrimSpace(asset)
		if name == "" {
			continue
		}
		if _, ok := assets.Lookup(skyTexturePath(assets, name)); !ok {
			continue
		}
		s.clouds[i], err = d.loadSkyTexture(assets, name)
		if err != nil {
			return nil, err
		}
		s.cloudQuads[i], err = d.NewAnimatedMesh(4, cloudIndices[:])
		if err != nil {
			return nil, err
		}
	}
	return s, nil
}

func skyTexturePath(assets *archive.Archive, name string) string {
	file := "Sky/" + name
	png := strings.TrimSuffix(file, path.Ext(file)) + ".png"
	if _, ok := assets.Lookup(png); ok {
		file = png
	}
	return file
}

func (d *Device) loadSkyTexture(assets *archive.Archive, name string) (*Texture, error) {
	file := skyTexturePath(assets, name)
	raw, err := assets.ReadFile(file)
	if err != nil {
		return nil, err
	}
	decoded, err := img.DecodeResource(file, raw)
	if err != nil {
		return nil, err
	}
	return d.UploadTexture(decoded)
}

// Advance scrolls the cloud layers even while a submerged camera hides them.
func (s *FieldSky) Advance(dt float32) { s.scroll.Advance(dt) }

func (s *FieldSky) Draw(device *Device, pass *StaticModels, eye render.V3, view, projection render.M4, clear uint32, overcast float32) error {
	device.BeginSky(view, projection, clear)
	if s.dome == nil {
		return nil
	}
	matrix := render.Identity()
	matrix[12], matrix[13], matrix[14] = eye[0], eye[1], eye[2]
	material := StaticMaterial{Texture: s.texture, Sky: true, Blend: true, Unlit: true, AlphaRef: -1, Clamp: true}
	if err := pass.Draw(s.dome, material, matrix); err != nil {
		return err
	}
	if overcast > 0 && s.overcast != nil {
		material.Texture = s.overcast
		pass.draw(s.dome, material, matrix, [4]float32{1, 1, 1, overcast}, 0, nil, nil)
	}
	material.Clamp = false
	tint := [4]float32{1, 1, 1, scene.SkyCloudOpacity(overcast)}
	for i, texture := range s.clouds {
		if texture == nil {
			continue
		}
		vertices, _ := scene.SkyCloudQuad(s.scroll[i])
		if err := s.cloudQuads[i].UpdateVertices(vertices[:]); err != nil {
			return err
		}
		cloud := matrix
		cloud[13] += scene.SkyCloudHeight(i)
		material.Texture = texture
		pass.draw(s.cloudQuads[i], material, cloud, tint, 0, nil, nil)
	}
	return nil
}

func (s *FieldSky) Close() {
	if s == nil {
		return
	}
	s.dome.Close()
	s.texture.Close()
	s.overcast.Close()
	for i, texture := range s.clouds {
		texture.Close()
		s.cloudQuads[i].Close()
	}
}
