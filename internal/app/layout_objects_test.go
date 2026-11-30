package app

import (
	"testing"

	"github.com/Spelunkern/Shaiya-GX/internal/data/world"
	"github.com/Spelunkern/Shaiya-GX/internal/render"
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

func TestLadderFaceFollowsPlacementYaw(t *testing.T) {
	low, high := render.V3{-1, 0, -.1}, render.V3{1, 5, .1}
	position := render.V3{10, 2, 20}
	for _, yaw := range []float64{0, 90, 180, 270} {
		forward := RotateLayoutYaw(render.V3{0, 0, 1}, yaw)
		transform := render.Basis(position, forward, render.V3{0, 1, 0})
		vertices := appendLadderFace(nil, transform, low, high)
		if len(vertices) == 0 {
			t.Fatalf("yaw %.0f: no climbable face", yaw)
		}
		for _, vertex := range vertices {
			if vertex.Position.Sub(position).Dot(forward) <= .1 || vertex.Color[1] != 1 {
				t.Fatalf("yaw %.0f: expected green vertex on the approach side: %+v", yaw, vertex)
			}
		}
		if vertices := appendLadderFace(nil, transform, low, render.V3{3, 1, 1}); len(vertices) != 0 {
			t.Fatal("non-climbable Object has a face marker")
		}
	}
}
