package app

import (
	"slices"
	"testing"

	"github.com/Spelunkern/Shaiya-GX/internal/render"
)

func TestLayoutActorsOnlyVisitActiveNearbyCells(t *testing.T) {
	a := &App{wv: &worldView{cameraEye: render.V3{39, 1, 39}}}
	a.SetWorldLayoutTools(false, false, 7, 0)
	if err := a.LoadLayoutActors([]byte(`{"kind":7,"actors":[{"id":1,"pos":[-80,0,-80,0]},{"id":2,"pos":[119,0,119,0]},{"id":3,"pos":[120,0,0,0]},{"id":4,"pos":[-81,0,0,0]}]}`)); err != nil {
		t.Fatal(err)
	}
	var seen []uint16
	a.visitNearbyLayoutActors(func(entry layoutActor) { seen = append(seen, entry.ID) })
	if !slices.Equal(seen, []uint16{1, 2}) {
		t.Fatalf("nearby actors %v", seen)
	}
	a.SetWorldLayoutTools(false, false, 0, -1)
	a.visitNearbyLayoutActors(func(entry layoutActor) { t.Errorf("inactive actor %d", entry.ID) })
}
