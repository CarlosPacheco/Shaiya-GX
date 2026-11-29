package app

import (
	"testing"

	"github.com/Spelunkern/Shaiya-GX/internal/data/world"
	"github.com/Spelunkern/Shaiya-GX/internal/scene"
)

func TestDungeonToolUsesNativeDungeonGroup(t *testing.T) {
	layout := &world.WLD{
		Dungeons: world.Group{Assets: []string{"room.dg"}, Instances: []world.Instance{{Pos: world.Vec3{20, 1, 30}}}},
	}
	a := &App{editorRegionKind: 18, editorRegionIndex: 0, wv: &worldView{world: &scene.World{WLD: layout}}}
	count := 0
	a.visitLayoutRegions(func(i int, region layoutRegion) {
		count++
		if i != 0 || region.label != "0 · room.dg" || region.center[0] != 20 {
			t.Fatalf("unexpected dungeon placement: %d %+v", i, region)
		}
	})
	if count != 1 {
		t.Fatalf("visited %d placements", count)
	}
}
