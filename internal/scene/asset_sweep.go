package scene

import (
	"strings"
	"time"
	"weak"

	"github.com/Spelunkern/Shaiya-GX/internal/render"
)

// Character, creature and equipment resources are shared through the asset
// caches and outlive the actors that loaded them. Every actor is tracked by a
// weak pointer; whoever still holds one (world, preview, portrait, inspect)
// keeps its meshes and textures. SweepActorResources releases the rest.

// sweptTexturePrefixes are the texture families loaded only by actors and
// their equipment. Interface, effect, emblem and world textures stay cached.
var sweptTexturePrefixes = []string{"character/", "monster/", "npc/", "vehicle/", "item/dds/", "cloak/clothtexture/"}

func (s *Assets) trackActor(c *Character) {
	s.liveActors = append(s.liveActors, weak.Make(c))
}

type actorResources struct {
	meshes   map[*render.SkinMesh]bool
	items    map[*Part]bool
	cloaks   map[*cloakGeometry]bool
	textures map[*render.Texture]bool
}

func (r *actorResources) part(p *skinPart) {
	if p != nil {
		r.meshes[p.mesh] = true
		r.textures[p.tex] = true
	}
}

func (c *Character) markResources(r *actorResources) {
	for _, p := range c.parts {
		r.part(p)
	}
	for _, p := range c.poseParts {
		r.part(p)
	}
	r.part(c.head)
	for _, a := range c.attachments {
		if a.part != nil {
			r.items[a.part] = true
			r.textures[a.part.Tex] = true
		}
	}
	if c.cloak != nil && c.cloak.geometry != nil {
		g := c.cloak.geometry
		r.cloaks[g] = true
		r.textures[g.texture] = true
		r.part(g.shoulder)
	}
}

// SweepActorResources frees cached actor meshes, equipment and textures that
// no living character uses. Call it on the render thread; the result is the
// number of cache entries released.
func (s *Assets) SweepActorResources() int {
	for _, resource := range s.actorRetirement {
		resource.Delete()
	}
	s.actorRetirement = nil
	return s.sweepActorResources(func(resource actorResource) { resource.Delete() })
}

type actorResource interface{ Delete() }

// ScheduleActorSweep removes unused entries from the cache before retiring
// their GPU objects. A later request cannot revive a queued object.
func (s *Assets) ScheduleActorSweep() {
	s.sweepActorResources(func(resource actorResource) {
		s.actorRetirement = append(s.actorRetirement, resource)
	})
}

// RetireActorResources gives destruction a per-frame budget. Vulkan objects
// still referenced by submitted draws keep their existing reference counts.
func (s *Assets) RetireActorResources() bool {
	if len(s.actorRetirement) == 0 {
		return false
	}
	deadline := time.Now().Add(time.Millisecond)
	count := 0
	for count < min(len(s.actorRetirement), 4) {
		s.actorRetirement[count].Delete()
		count++
		if !time.Now().Before(deadline) {
			break
		}
	}
	clear(s.actorRetirement[:count])
	s.actorRetirement = s.actorRetirement[count:]
	if len(s.actorRetirement) == 0 {
		s.actorRetirement = nil
	}
	return true
}

func (s *Assets) sweepActorResources(retire func(actorResource)) int {
	r := &actorResources{meshes: map[*render.SkinMesh]bool{}, items: map[*Part]bool{}, cloaks: map[*cloakGeometry]bool{}, textures: map[*render.Texture]bool{}}
	live := s.liveActors[:0]
	for _, ref := range s.liveActors {
		if c := ref.Value(); c != nil {
			c.markResources(r)
			live = append(live, ref)
		}
	}
	clear(s.liveActors[len(live):])
	s.liveActors = live
	// Ground drops and arrows reuse item textures outside any actor.
	for _, g := range s.groundModels {
		if g != nil {
			r.textures[g.Part.Tex] = true
		}
	}
	if p := s.itemParts["physical:arrow"]; p != nil {
		r.items[p] = true
		r.textures[p.Tex] = true
	}
	freed := 0
	for key, p := range s.parts {
		if p != nil && !r.meshes[p.mesh] {
			retire(p.mesh)
			delete(s.parts, key)
			freed++
		}
	}
	for key, p := range s.itemParts {
		if p != nil && !r.items[p] {
			retire(p.Mesh)
			delete(s.itemParts, key)
			freed++
		}
	}
	for key, g := range s.cloaks {
		if g != nil && !r.cloaks[g] {
			if g.mesh != nil {
				retire(g.mesh)
			}
			// The shared shoulder is owned by s.parts and swept there.
			delete(s.cloaks, key)
			freed++
		}
	}
	for key, t := range s.textures {
		if t == nil || r.textures[t] || !sweptTexture(key) {
			continue
		}
		retire(t)
		delete(s.textures, key)
		freed++
	}
	return freed
}

func sweptTexture(key string) bool {
	// Wrapped model textures use a separate cache key for the same asset path.
	key = strings.TrimPrefix(key, "model:")
	for _, prefix := range sweptTexturePrefixes {
		if strings.HasPrefix(key, prefix) {
			return true
		}
	}
	return false
}

// LiveActorResourcesIntact reports whether every mesh and texture used by a
// living character still exists on the GPU (a sweep must never free one).
func (s *Assets) LiveActorResourcesIntact() bool {
	r := &actorResources{meshes: map[*render.SkinMesh]bool{}, items: map[*Part]bool{}, cloaks: map[*cloakGeometry]bool{}, textures: map[*render.Texture]bool{}}
	for _, ref := range s.liveActors {
		if c := ref.Value(); c != nil {
			c.markResources(r)
		}
	}
	for m := range r.meshes {
		if m != nil && m.Count == 0 {
			return false
		}
	}
	for p := range r.items {
		if p.Mesh != nil && p.Mesh.Count == 0 {
			return false
		}
	}
	for t := range r.textures {
		if t != nil && !t.Valid() {
			return false
		}
	}
	return true
}

// Dungeons and eager fields load their models and textures into the shared
// caches. They are registered while open; closing one releases what no
// other open world (the login backdrop, the creation room) still uses.
func (w *World) shareAssets(a *Assets) {
	w.shared = a
	if a.openWorlds == nil {
		a.openWorlds = map[*World]bool{}
	}
	a.openWorlds[w] = true
}

type worldResources struct {
	models   map[*Model]bool
	textures map[*render.Texture]bool
}

func (w *World) markResources(r *worldResources) {
	model := func(m *Model) {
		if m == nil {
			return
		}
		r.models[m] = true
		for _, p := range m.Parts {
			r.textures[p.Tex] = true
		}
	}
	for _, o := range w.Objects {
		model(o.Model)
	}
	for _, rotor := range w.rotors {
		model(rotor.model)
	}
	for _, section := range w.Sections {
		r.textures[section.Lightmap] = true
		for _, layer := range section.Layers {
			r.textures[layer.Tile] = true
			r.textures[layer.Mask] = true
		}
	}
	w.Sky.visitTextures(func(t *render.Texture) {
		r.textures[t] = true
	})
	for _, p := range w.dg {
		r.textures[p.tex] = true
		r.textures[p.lightmap] = true
	}
	for _, v := range w.vanis {
		for _, p := range v.parts {
			r.textures[p.texture] = true
		}
	}
}

// releaseShared runs before Close drops the world's own references.
func (w *World) releaseShared() {
	a := w.shared
	if a == nil {
		return
	}
	w.shared = nil
	delete(a.openWorlds, w)
	mine := &worldResources{models: map[*Model]bool{}, textures: map[*render.Texture]bool{}}
	w.markResources(mine)
	others := &worldResources{models: map[*Model]bool{}, textures: map[*render.Texture]bool{}}
	for other := range a.openWorlds {
		other.markResources(others)
	}
	for key, m := range a.models {
		if m != nil && mine.models[m] && !others.models[m] {
			m.delete()
			delete(a.models, key)
		}
	}
	for key, t := range a.textures {
		if t != nil && mine.textures[t] && !others.textures[t] {
			t.Delete()
			delete(a.textures, key)
		}
	}
}
