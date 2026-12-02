//go:build gx_bgfx && cgo && (windows || darwin || (linux && !x11 && !wayland))

package bgfxgpu

import (
	"path"
	"strings"

	"github.com/Spelunkern/Shaiya-GX/internal/clientlog"
	"github.com/Spelunkern/Shaiya-GX/internal/data/archive"
	gximage "github.com/Spelunkern/Shaiya-GX/internal/data/image"
	"github.com/Spelunkern/Shaiya-GX/internal/data/world"
	"github.com/Spelunkern/Shaiya-GX/internal/render"
	"github.com/Spelunkern/Shaiya-GX/internal/scene"
)

type FieldWater struct {
	mesh       *Mesh
	definition *world.WTR
	frames     []*Texture
	fallback   *Texture
	normals    [2]*Texture
	pass       *waterPass
	textures   map[string]*Texture
	tint       [4]float32
	size       float32
}

func (d *Device) LoadFieldWater(assets *archive.Archive, layout *world.WLD, shaders func() ([]byte, []byte, error)) (_ *FieldWater, resultErr error) {
	name := path.Base(strings.ReplaceAll(layout.Layout, `\`, "/"))
	if layout.Dungeon || !strings.EqualFold(path.Ext(name), ".wtr") || layout.MapSize == 0 {
		return nil, nil
	}
	w := &FieldWater{size: float32(layout.MapSize), tint: [4]float32{.12, .32, .42, 1}, textures: make(map[string]*Texture)}
	defer func() {
		if resultErr != nil {
			w.Close()
		}
	}()
	file := "Entity/Water/" + name
	raw, err := assets.ReadFile(file)
	if err == nil {
		w.definition, err = world.ParseWTR(raw)
	}
	var span float32
	if err != nil {
		clientlog.Warnf("water %s: %v", file, err)
	} else {
		def := w.definition
		span = w.size / def.TileSize
		w.tint = [4]float32{float32(def.ARGB>>16&255) / 255, float32(def.ARGB>>8&255) / 255, float32(def.ARGB&255) / 255, float32(def.ARGB>>24) / 255}
		for _, name := range def.Textures {
			file := "Entity/Water/" + scene.DDSName(path.Base(strings.ReplaceAll(name, `\`, "/")))
			key := strings.ToLower(file)
			texture, loaded := w.textures[key]
			if !loaded {
				texture, err = d.loadWaterFrame(assets, file)
				if err != nil {
					clientlog.Warnf("water frame %s: %v", file, err)
				}
				w.textures[key] = texture
			}
			w.frames = append(w.frames, texture)
		}
	}
	if len(w.frames) > 0 {
		for i, name := range [...]string{"WaterBumps1.tga", "WaterBumps2.tga"} {
			file := "Entity/Water/" + name
			if _, ok := assets.Lookup(file); !ok {
				file = name
			}
			if raw, err := assets.ReadFile(file); err == nil {
				if height, err := gximage.DecodeTGA(raw); err == nil {
					if normals := gximage.WaterNormals(height); normals != nil {
						w.normals[i], err = d.UploadTexture(gximage.Texture{RGBA: normals})
						if err != nil {
							return nil, err
						}
					}
				}
			}
		}
		if w.normals[0] != nil && w.normals[1] != nil {
			vs, fs, err := shaders()
			if err != nil {
				return nil, err
			}
			w.pass, err = newWaterPass(vs, fs)
			if err != nil {
				return nil, err
			}
		}
	}

	needFallback := len(w.frames) == 0
	for _, frame := range w.frames {
		needFallback = needFallback || frame == nil
	}
	if needFallback {
		w.fallback, err = d.UploadTexture(gximage.Texture{RGBA: &gximage.RGBA{W: 1, H: 1, Pix: []byte{31, 82, 107, 255}}})
		if err != nil {
			return nil, err
		}
	}
	s := w.size
	w.mesh, err = d.NewMesh([]render.Vertex{
		{Pos: render.V3{0, 0, 0}, UV: [2]float32{0, 0}},
		{Pos: render.V3{s, 0, 0}, UV: [2]float32{span, 0}},
		{Pos: render.V3{s, 0, s}, UV: [2]float32{span, -span}},
		{Pos: render.V3{0, 0, s}, UV: [2]float32{0, -span}},
	}, []uint32{0, 1, 2, 0, 2, 3})
	if err != nil {
		return nil, err
	}
	return w, nil
}

func (d *Device) loadWaterFrame(assets *archive.Archive, file string) (*Texture, error) {
	raw, err := assets.ReadFile(file)
	if err != nil {
		return nil, err
	}
	decoded, err := gximage.DecodeResource(file, raw)
	if err != nil {
		return nil, err
	}
	return d.UploadTexture(decoded)
}

// UnderwaterFog detects a submerged camera above the terrain.
func (w *FieldWater) UnderwaterFog(eye render.V3, terrain *FieldTerrain) (render.V3, bool) {
	if w == nil || terrain == nil || eye[1] >= 0 || eye[0] < 0 || eye[0] > w.size || eye[2] < 0 || eye[2] > w.size ||
		eye[1] < terrain.Height(eye[0], eye[2]) {
		return render.V3{}, false
	}
	return scene.UnderwaterFogColor(w.tint), true
}

func (w *FieldWater) Draw(pass *StaticModels, view, projection render.M4, elapsed float64, waterEffects bool) (*StaticModels, error) {
	if w == nil {
		return pass, nil
	}
	region, visible := waterSurfaceRegion(w.size, view.Mul(projection), waterRefractionOffset)
	if !visible {
		return pass, nil
	}
	if len(w.frames) > 0 {
		if frame := w.frames[w.definition.FrameAt(elapsed)]; frame != nil {
			if waterEffects && w.pass != nil && pass.device.worldTarget != nil {
				if !pass.device.waterTransmission {
					if err := pass.device.copyWaterBackground(region); err != nil {
						return nil, err
					}
				}
				pass.device.bindWaterSurface(view, projection)
				w.pass.draw(pass.device, w, frame, elapsed)
				translucent := *pass
				translucent.translucent = true
				return &translucent, nil
			}
			pass.draw(w.mesh, StaticMaterial{Texture: frame, AlphaRef: 0, Blend: true, Unlit: true},
				render.Identity(), w.tint, 0, nil, nil)
			return pass, nil
		}
	}
	pass.draw(w.mesh, StaticMaterial{Texture: w.fallback, AlphaRef: -1, Unlit: true},
		render.Identity(), [4]float32{1, 1, 1, 1}, 0, nil, nil)
	return pass, nil
}

func (w *FieldWater) Close() {
	if w == nil {
		return
	}
	w.pass.close()
	for _, normal := range w.normals {
		normal.Close()
	}
	w.mesh.Close()
	w.fallback.Close()
	for _, texture := range w.textures {
		texture.Close()
	}
}
