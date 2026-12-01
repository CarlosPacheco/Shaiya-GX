package scene

import (
	"testing"

	"github.com/Spelunkern/Shaiya-GX/internal/render"
)

func budgetCharacter(z float32) *Character {
	c := &Character{World: render.Identity(), cloak: &cloakInstance{}}
	c.World[14] = z
	return c
}

func TestCrowdClothBudgetKeepsNearestAtFullDetail(t *testing.T) {
	s := &render.Scene3D{View: render.Identity()}
	var crowd []*Character
	for i := range crowdClothBudget + 10 {
		crowd = append(crowd, budgetCharacter(float32(100-i))) // nearest last
	}
	crowd = append(crowd, nil)
	rankCrowdCloth(crowd, s)
	for i, c := range crowd[:len(crowd)-1] {
		if want := i < 10; c.cloak.overBudget != want {
			t.Fatalf("cape %d at %v: overBudget=%v", i, c.World[14], c.cloak.overBudget)
		}
	}
	// A cape just inside the budget keeps it against a slightly nearer one.
	edge := crowd[10]
	crowd[9].World[14] = edge.World[14] - .5
	rankCrowdCloth(crowd, s)
	if edge.cloak.overBudget || !crowd[9].cloak.overBudget {
		t.Fatal("budget border flickered without a clear distance change")
	}
}

func TestClothLerpEasesBetweenUpdates(t *testing.T) {
	c := &cloakInstance{vertices: make([]render.Vertex, 2)}
	c.vertices[0].Pos, c.vertices[1].Pos = render.V3{2, 0, 0}, render.V3{0, 4, 0}
	from := []render.V3{{0, 0, 0}, {0, 0, 0}}
	c.beginLerp(from, 1, .1)
	if c.vertices[0].Pos != (render.V3{}) {
		t.Fatal("lerp did not start from the previous surface")
	}
	version := c.version
	c.applyLerp(1.05)
	if got := c.vertices[1].Pos; got != (render.V3{0, 2, 0}) || c.version == version {
		t.Fatalf("halfway surface %v", got)
	}
	c.applyLerp(2)
	if c.vertices[0].Pos != (render.V3{2, 0, 0}) || c.lerping {
		t.Fatal("lerp did not settle on the updated surface")
	}
}
