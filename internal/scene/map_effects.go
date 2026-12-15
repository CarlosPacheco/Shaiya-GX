package scene

import (
	"fmt"
	"math"
	"path"
	"strings"

	"github.com/Spelunkern/Shaiya-GX/internal/data/effect"
	"github.com/Spelunkern/Shaiya-GX/internal/data/world"
	"github.com/Spelunkern/Shaiya-GX/internal/render"
)

func mapEffectCameraReach(proj render.M4) (float32, bool) {
	denominator := 1 - proj[10]
	if denominator >= 0 || proj[14] >= 0 || proj[0] == 0 || proj[5] == 0 {
		return 0, false
	}
	far := proj[14] / denominator
	if far <= 0 || math.IsInf(float64(far), 0) || math.IsNaN(float64(far)) {
		return 0, false
	}
	x, y := float64(1/proj[0]), float64(1/proj[5])
	return far * float32(math.Sqrt(1+x*x+y*y)), true
}

func mapEffectWithinReach(cameraReach float32, valid bool, distanceSquared, radius float32) bool {
	if !valid {
		return true
	}
	reach := cameraReach + radius
	return distanceSquared <= reach*reach
}

type mapEffect struct {
	position render.V3
	world    render.M4
	sequence int
	radius   float32
	instance *Effect
}

type mapEffects struct {
	assets    *Assets
	file      string
	library   *effect.Library
	instances []mapEffect
	active    []int
	updates   []EffectUpdate
	visible   []*Effect
	failed    map[int]bool
	radii     map[int32]float32
}

func (a *Assets) worldEffectLibrary(file string) (*effect.Library, error) {
	if a.mapEffectLibrary != nil && strings.EqualFold(a.mapEffectFile, file) {
		return a.mapEffectLibrary, nil
	}
	data, err := a.Arc.ReadFile(file)
	if err != nil {
		return nil, err
	}
	lib, err := effect.ParseEFT(data)
	if err != nil {
		return nil, err
	}
	if lib.Format != "EFT" {
		return nil, fmt.Errorf("unsupported effect library format %s", lib.Format)
	}
	a.mapEffectFile, a.mapEffectLibrary = file, lib
	return lib, nil
}

func mapEffectPath(name string) string {
	return "Effect/" + path.Base(strings.ReplaceAll(name, `\`, "/"))
}

// BuildMapEffectPreview validates an exact sequence index before constructing one effect.
func (a *Assets) BuildMapEffectPreview(name string, sequence int) (*Effect, error) {
	file := mapEffectPath(name)
	lib, err := a.worldEffectLibrary(file)
	if err != nil {
		return nil, err
	}
	if sequence < 0 || sequence >= len(lib.Sequences) {
		return nil, fmt.Errorf("EFT: sequence %d out of range", sequence)
	}
	return loadEffectLibrary(a, file, sequence, lib)
}

func (w *World) loadMapEffects(parent *Assets) {
	if len(w.WLD.Effects) == 0 || w.WLD.EffectFile == "" {
		return
	}
	file := mapEffectPath(w.WLD.EffectFile)
	lib, err := parent.worldEffectLibrary(file)
	if err != nil {
		fmt.Printf("load map effects %s: %v\n", file, err)
		return
	}
	f := &mapEffects{assets: parent.fork(), file: file, library: lib, failed: make(map[int]bool),
		radii: effectSequenceBounds(parent, lib, w.WLD.Effects)}
	f.setPlacements(w.WLD.Effects)
	w.mapFX = f
}

func (w *World) updateMapEffects(parent *Assets) {
	f := w.mapFX
	if f == nil || !strings.EqualFold(f.file, mapEffectPath(w.WLD.EffectFile)) {
		if f != nil {
			f.close()
			w.mapFX = nil
		}
		w.loadMapEffects(parent)
		return
	}
	var newSequences []world.EffectInstance
	for _, placement := range w.WLD.Effects {
		if _, ok := f.radii[placement.Effect]; !ok && placement.Effect >= 0 && int(placement.Effect) < len(f.library.Sequences) {
			newSequences = append(newSequences, placement)
		}
	}
	if len(newSequences) != 0 {
		for id, radius := range effectSequenceBounds(parent, f.library, newSequences) {
			f.radii[id] = radius
		}
	}
	f.setPlacements(w.WLD.Effects)
	f.trimTextures()
}

func (f *mapEffects) setPlacements(placements []world.EffectInstance) {
	type placementKey struct {
		transform render.M4
		sequence  int
	}
	resident := make(map[placementKey][]*Effect)
	for _, placement := range f.instances {
		if placement.instance != nil {
			key := placementKey{placement.world, placement.sequence}
			resident[key] = append(resident[key], placement.instance)
		}
	}
	clear(f.instances)
	f.instances, f.active = f.instances[:0], f.active[:0]
	for _, placement := range placements {
		radius, valid := f.radii[placement.Effect]
		if !valid {
			continue
		}
		pos := render.V3(placement.Pos)
		key := placementKey{render.Basis(pos, render.V3(placement.Fwd), render.V3(placement.Up)), int(placement.Effect)}
		entry := mapEffect{position: pos, world: key.transform, sequence: key.sequence, radius: radius}
		if matches := resident[key]; len(matches) > 0 {
			entry.instance = matches[0]
			resident[key] = matches[1:]
		}
		f.instances = append(f.instances, entry)
	}
}

// EffectCamera identifies a camera whose visible effects must remain resident.
type EffectCamera struct {
	Eye              render.V3
	View, Projection render.M4
}

// PrepareMapEffects advances effects once and keeps the union of camera views.
// Instances outside every camera's range are released; drawing is a separate
// operation and may be repeated without advancing animation.
func (w *World) PrepareMapEffects(s *render.Scene3D, eye render.V3, additional ...EffectCamera) {
	if w == nil || w.mapFX == nil {
		return
	}
	f := w.mapFX
	if s.HideMapEffects {
		f.releaseResident()
		return
	}
	type camera struct {
		eye        render.V3
		frustum    render.Frustum
		reach      float32
		validReach bool
	}
	var local [2]camera
	cameras := local[:0]
	reach, valid := mapEffectCameraReach(s.Proj)
	cameras = append(cameras, camera{eye: eye, frustum: render.ViewFrustum(s.View, s.VisibilityProjection()), reach: reach, validReach: valid})
	for _, c := range additional {
		reach, valid := mapEffectCameraReach(c.Projection)
		cameras = append(cameras, camera{eye: c.Eye, frustum: render.ViewFrustum(c.View, c.Projection), reach: reach, validReach: valid})
	}
	changed := false
	f.active = f.active[:0]
	for i := range f.instances {
		placed := &f.instances[i]
		inRange, visible := false, false
		for _, camera := range cameras {
			distance := placed.position.Sub(camera.eye)
			if mapEffectWithinReach(camera.reach, camera.validReach, distance.Dot(distance), placed.radius) {
				inRange = true
				visible = visible || camera.frustum.SphereVisible(placed.position, placed.radius)
				if visible {
					break
				}
			}
		}
		if !inRange {
			changed = changed || placed.instance != nil
			placed.instance = nil
			continue
		}
		if placed.instance == nil && visible && !f.failed[placed.sequence] {
			instance, err := loadEffectLibrary(f.assets, f.file, placed.sequence, f.library)
			changed = true
			if err != nil {
				f.failed[placed.sequence] = true
				continue
			}
			instance.SetTransform(placed.world)
			placed.instance = instance
		}
		if placed.instance == nil {
			continue
		}
		f.updates = append(f.updates, EffectUpdate{placed.instance, w.frameDT})
		f.active = append(f.active, i)
		if light := placed.instance.light; s.NightGlow > 0 && light.lit() {
			addLight(s, transformPoint(light.offset, placed.world), light.color, min(max(placed.radius*1.3, 5), 12))
		}
	}
	UpdateEffects(f.updates)
	clear(f.updates)
	f.updates = f.updates[:0]
	if changed {
		f.trimTextures()
	}
}

// RenderMapEffects uses the current camera without changing effect time or
// residency. PrepareMapEffects must include every camera used in the frame.
func (w *World) RenderMapEffects(s *render.Scene3D) {
	if w == nil || w.mapFX == nil || s.HideMapEffects {
		return
	}
	frustum := render.ViewFrustum(s.View, s.VisibilityProjection())
	f := w.mapFX
	for _, i := range f.active {
		placed := &f.instances[i]
		if placed.instance != nil && render.ClipSphereVisible(s.ClipPlane, placed.position, placed.radius) && frustum.SphereVisible(placed.position, placed.radius) && !s.OccludedSphere(placed.position, placed.radius) {
			f.visible = append(f.visible, placed.instance)
		}
	}
	DrawEffects(s, f.visible)
	clear(f.visible)
	f.visible = f.visible[:0]
}

// DrawMapEffects is the single-camera convenience path used by menu scenes.
func (w *World) DrawMapEffects(s *render.Scene3D, eye render.V3) {
	hidden := s.HideMapEffects
	s.HideMapEffects = false
	w.PrepareMapEffects(s, eye)
	w.RenderMapEffects(s)
	s.HideMapEffects = hidden
}

// Templates and live instances may share textures, even after a template is
// evicted. Keep both sets; unused resources can be released after drawing.
func (f *mapEffects) trimTextures() {
	used := make(map[*render.Texture]bool)
	keep := func(emitters []effectEmitter) {
		for _, emitter := range emitters {
			for _, texture := range emitter.textures {
				if texture != nil {
					used[texture] = true
				}
			}
		}
	}
	for _, template := range f.assets.effectTemplates {
		keep(template.emitters)
	}
	for _, placement := range f.instances {
		if placement.instance != nil {
			keep(placement.instance.emitters)
		}
	}
	for name, texture := range f.assets.textures {
		if texture != nil && used[texture] {
			continue
		}
		if texture != nil {
			texture.Delete()
		}
		delete(f.assets.textures, name)
	}
}

func (f *mapEffects) releaseResident() {
	if f.assets.effectQuad == nil && len(f.assets.textures) == 0 && len(f.assets.effectMeshes) == 0 {
		return
	}
	for i := range f.instances {
		f.instances[i].instance = nil
	}
	f.active, f.updates, f.visible = nil, nil, nil
	assets := f.assets.fork()
	f.close()
	f.assets = assets
}

func (f *mapEffects) close() {
	f.assets.CloseCharacterResources()
}

// The LH perspective matrix stores the far plane in m[14]/(1-m[10]).
// Invalid or non-perspective matrices keep a placement eligible.
func mapEffectInRange(proj render.M4, distanceSquared, radius float32) bool {
	reach, valid := mapEffectCameraReach(proj)
	return mapEffectWithinReach(reach, valid, distanceSquared, radius)
}
