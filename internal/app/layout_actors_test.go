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

func TestLayoutPatrolMarksWaypointsAndCursor(t *testing.T) {
	a := &App{editorRegionKind: 8}
	if err := a.LoadLayoutActors([]byte(`{"kind":8,"drawing":true,"route":[[1,2,3],[4,2,6]]}`)); err != nil {
		t.Fatal(err)
	}
	a.SetPortalPreview(render.V3{6, 2, 8}, render.V3{8, 4, 10}, true)
	lines := a.appendLayoutPatrol(nil)
	if len(lines) != 12 || lines[8].Position != (render.V3{1, 2.25, 3}) ||
		lines[9].Position != (render.V3{4, 2.25, 6}) ||
		lines[11].Position != (render.V3{7, 2.25, 9}) {
		t.Fatalf("unexpected patrol vertices: %v", lines)
	}
}
