package scene

import (
	"strings"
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
// no living character uses. Call it on the GL thread; the result is the
// number of GPU objects released. Packed crowd buffers that index meshes by
// pointer must be rebuilt by the caller when anything was released.
func (s *Assets) SweepActorResources() int {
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
			p.mesh.Delete()
			delete(s.parts, key)
			freed++
		}
	}
	for key, p := range s.itemParts {
		if p != nil && !r.items[p] {
			p.Mesh.Delete()
			delete(s.itemParts, key)
			freed++
		}
	}
	for key, g := range s.cloaks {
		if g != nil && !r.cloaks[g] {
			if g.mesh != nil {
				g.mesh.Delete()
			}
			if g.shoulder != nil && !r.meshes[g.shoulder.mesh] {
				g.shoulder.mesh.Delete()
			}
			delete(s.cloaks, key)
			freed++
		}
	}
	for key, t := range s.textures {
		if t == nil || r.textures[t] || !sweptTexture(key) {
			continue
		}
		t.Delete()
		delete(s.textures, key)
		freed++
	}
	return freed
}

func sweptTexture(key string) bool {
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
		if t != nil && t.ID == 0 {
			return false
		}
	}
	return true
}
