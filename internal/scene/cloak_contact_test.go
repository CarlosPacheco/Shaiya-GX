package scene

import (
	"testing"

	"github.com/Spelunkern/Shaiya-GX/internal/data/model"
	"github.com/Spelunkern/Shaiya-GX/internal/render"
)

func TestCloakContactSlidesAlongBackAndKeepsAnchors(t *testing.T) {
	identity := render.Identity()
	rest := []render.V3{{-.2, .9, .18}, {.2, .9, .18}, {-.15, .4, -.02}, {.15, .4, -.02}}
	p := newClothPhysics(rest, 2, 2, 0)
	p.pins[0], p.pins[1] = true, true
	p.velocity[2] = render.V3{1, -.5, -2}
	p.velocity[3] = render.V3{-1, -.5, 2}
	pins := []model.CloakPin{{Vertex: 0, Offset: rest[0]}, {Vertex: 1, Offset: rest[1]}}
	parts := []*skinPart{{
		bodyForCloth: true,
		bones:        []render.M4{identity},
		bounds:       []boneBounds{{min: render.V3{-.2, 0, -.12}, max: render.V3{.2, 1, .18}, used: true}},
	}}
	contact := newCloakContact(p, pins, parts)
	if contact == nil {
		t.Fatal("missing cloak contact")
	}
	contact.apply(p, identity, []render.M4{identity}, contact.folds)
	for i := range 2 {
		if p.positions[i] != rest[i] {
			t.Fatalf("anchor %d moved to %v", i, p.positions[i])
		}
	}
	for i := 2; i < len(rest); i++ {
		v := p.positions[i]
		if v[0] != rest[i][0] || v[1] != rest[i][1] || v[2] < .20 {
			t.Fatalf("point %d should move only behind the body, got %v", i, v)
		}
	}
	if p.velocity[2] != (render.V3{1, -.5, 0}) || p.velocity[3] != (render.V3{-1, -.5, 2}) {
		t.Fatalf("contact should remove only inward velocity, got %v", p.velocity[2:])
	}
	p.mode = 1
	if newCloakContact(p, pins, parts) != nil {
		t.Fatal("mode 1 must keep its original solver")
	}
}
