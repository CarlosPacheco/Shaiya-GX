//go:build gx_bgfx && cgo && (windows || darwin || (linux && !x11 && !wayland))

package bgfxgpu

import (
	"cmp"
	"path"
	"slices"
	"strings"

	"github.com/Spelunkern/Shaiya-GX/internal/clientlog"
	"github.com/Spelunkern/Shaiya-GX/internal/data/archive"
	"github.com/Spelunkern/Shaiya-GX/internal/data/world"
	"github.com/Spelunkern/Shaiya-GX/internal/render"
	"github.com/Spelunkern/Shaiya-GX/internal/scene"
)

type vaniPart struct {
	mesh    *Mesh
	texture *Texture
	poses   [][]world.Vertex
	scratch []render.Vertex
}

type vaniModel struct {
	parts        []vaniPart
	center       render.V3
	radius       float32
	interval     int32
	frame, count int
	unlit        bool
}

type vaniInstance struct {
	model  *vaniModel
	matrix render.M4
	center render.V3
}

type vaniDepth struct {
	index int
	depth float32
}

// PlacedVANI shares one dynamic vertex stream per animated resource.
type PlacedVANI struct {
	models                    map[string]*vaniModel
	textures                  map[string]*Texture
	opaque, blended           []vaniInstance
	opaqueIndex, blendedIndex placedVisibility
	visible                   []vaniDepth
	batch                     []render.M4
}

func (d *Device) LoadPlacedVANI(assets *archive.Archive, wld *world.WLD) (_ *PlacedVANI, resultErr error) {
	v := &PlacedVANI{models: make(map[string]*vaniModel), textures: make(map[string]*Texture)}
	defer func() {
		if resultErr != nil {
			v.Close()
		}
	}()
	resolver := scene.NewAssets(assets)
	for p := range scene.VANIPlacements(wld) {
		key := strings.ToLower(p.File)
		model, cached := v.models[key]
		if !cached {
			raw, err := assets.ReadFile(p.File)
			if err != nil {
				clientlog.Warnf("VANI %s: %v", p.File, err)
				v.models[key] = nil
				continue
			}
			parsed, err := world.ParseVANI(raw)
			if err != nil {
				clientlog.Warnf("VANI %s: %v", p.File, err)
				v.models[key] = nil
				continue
			}
			model = &vaniModel{center: render.V3(parsed.Center), radius: parsed.Radius, count: parsed.FrameCount, interval: parsed.FrameMilliseconds, frame: -1,
				unlit: strings.EqualFold(path.Base(p.File), "Login_effect_water01a.VANI")}
			v.models[key] = model
			for _, part := range parsed.Meshes {
				indices := scene.VANIMeshIndices(part.Faces)
				if len(indices) == 0 {
					continue
				}
				file, _ := resolver.FindTextureFile(part.Texture)
				tex, err := uploadObjectTexture(d, assets, v.textures, file, true)
				if err != nil {
					return nil, err
				}
				mesh, err := d.NewAnimatedMesh(len(part.Frames[0]), indices)
				if err != nil {
					return nil, err
				}
				model.parts = append(model.parts, vaniPart{mesh: mesh, texture: tex, poses: part.Frames, scratch: make([]render.Vertex, len(part.Frames[0]))})
			}
		}
		if model == nil || len(model.parts) == 0 {
			continue
		}
		c, m := model.center, p.Matrix
		center := render.V3{
			c[0]*m[0] + c[1]*m[4] + c[2]*m[8] + m[12],
			c[0]*m[1] + c[1]*m[5] + c[2]*m[9] + m[13],
			c[0]*m[2] + c[1]*m[6] + c[2]*m[10] + m[14],
		}
		instance := vaniInstance{model: model, matrix: p.Matrix, center: center}
		if p.Blended {
			v.blended = append(v.blended, instance)
		} else {
			v.opaque = append(v.opaque, instance)
		}
	}
	buildVANIVisibility(&v.opaqueIndex, v.opaque)
	buildVANIVisibility(&v.blendedIndex, v.blended)
	return v, nil
}

func buildVANIVisibility(index *placedVisibility, instances []vaniInstance) {
	index.build(len(instances), func(i int) (placedBounds, bool) {
		inst := instances[i]
		r := inst.model.radius
		if r <= 0 {
			return placedBounds{}, false
		}
		// A small border keeps the AABB conservative at a tangent frustum plane.
		extent := render.V3{r + .001, r + .001, r + .001}
		return placedBounds{inst.center.Sub(extent), inst.center.Add(extent)}, true
	})
}

func (m *vaniModel) update(elapsed float64) error {
	frame := scene.VANIFrame(elapsed, m.count, m.interval)
	if frame == m.frame {
		return nil
	}
	for _, part := range m.parts {
		scene.FillVANIVertices(part.scratch, part.poses[frame])
		if err := part.mesh.UpdateVertices(part.scratch); err != nil {
			return err
		}
	}
	m.frame = frame
	return nil
}

func (v *PlacedVANI) DrawOpaque(pass *StaticModels, view, projection render.M4, elapsed float64) error {
	return v.draw(pass, view, projection, elapsed, false)
}

func (v *PlacedVANI) DrawBlended(pass *StaticModels, view, projection render.M4, elapsed float64) error {
	return v.draw(pass, view, projection, elapsed, true)
}

func (v *PlacedVANI) draw(pass *StaticModels, view, projection render.M4, elapsed float64, blended bool) error {
	frustum := render.ViewFrustum(view, projection)
	v.visible = v.visible[:0]
	visible := func(inst vaniInstance) bool {
		return inst.model.radius <= 0 || frustum.SphereVisible(inst.center, inst.model.radius)
	}
	var mesh *Mesh
	var batchMaterial StaticMaterial
	batch := v.batch[:0]
	defer func() { v.batch = batch[:0] }()
	flush := func() error { return pass.drawPlaced(mesh, batchMaterial, batch) }
	draw := func(inst vaniInstance, blended bool) error {
		if err := inst.model.update(elapsed); err != nil {
			return err
		}
		material := StaticMaterial{AlphaRef: render.NativeWorldAlphaRef(false), LightDir: pass.placedLight(), Ambient: 128.0 / 255, Blend: blended}
		if blended {
			material.AlphaRef = -1
			if inst.model.unlit {
				material.Unlit = true
			}
		}
		for _, part := range inst.model.parts {
			material.Texture = part.texture
			if part.mesh != mesh || material != batchMaterial {
				if err := flush(); err != nil {
					return err
				}
				mesh, batchMaterial = part.mesh, material
				batch = batch[:0]
			}
			batch = append(batch, inst.matrix)
		}
		return nil
	}
	if !blended {
		hits := v.opaqueIndex.visible(frustum, false)
		for _, i := range hits {
			inst := v.opaque[i]
			if visible(inst) {
				if err := draw(inst, false); err != nil {
					return err
				}
			}
		}
		return flush()
	}
	for _, i := range v.blendedIndex.visible(frustum, false) {
		inst := v.blended[i]
		if visible(inst) {
			p := inst.center
			depth := p[0]*view[2] + p[1]*view[6] + p[2]*view[10]
			v.visible = append(v.visible, vaniDepth{i, depth})
		}
	}
	slices.SortFunc(v.visible, func(a, b vaniDepth) int {
		if order := cmp.Compare(b.depth, a.depth); order != 0 {
			return order
		}
		return cmp.Compare(a.index, b.index)
	})
	for _, hit := range v.visible {
		if err := draw(v.blended[hit.index], true); err != nil {
			return err
		}
	}
	return flush()
}

func (v *PlacedVANI) Close() {
	if v == nil {
		return
	}
	for _, m := range v.models {
		if m == nil {
			continue
		}
		for _, p := range m.parts {
			p.mesh.Close()
		}
	}
	for _, t := range v.textures {
		t.Close()
	}
	clear(v.models)
	clear(v.textures)
	v.opaque, v.blended, v.visible = nil, nil, nil
	v.opaqueIndex, v.blendedIndex = placedVisibility{}, placedVisibility{}
}
