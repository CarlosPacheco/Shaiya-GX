package app

import (
	"testing"

	"github.com/Spelunkern/Shaiya-GX/internal/data/world"
	"github.com/Spelunkern/Shaiya-GX/internal/render"
)

func TestLayoutRegionPickingUsesFacesInFrontOfCamera(t *testing.T) {
	ray, eye := render.V3{0, 0, 1}, render.V3{}
	box := layoutRegion{box: world.Box{Min: world.Vec3{-100, -100, -100}, Max: world.Vec3{100, 100, 100}}}
	if distance, hit := box.pick(eye, ray); !hit || distance != 100 {
		t.Fatalf("enclosing box exit = %v, %v", distance, hit)
	}
	sphere := layoutRegion{sphere: true, center: render.V3{0, 0, 10}, radius: 2}
	if distance, hit := sphere.pick(eye, ray); !hit || distance != 8 {
		t.Fatalf("sphere entry = %v, %v", distance, hit)
	}
	if _, hit := sphere.pick(eye, ray.Scale(-1)); hit {
		t.Fatal("sphere behind the camera was picked")
	}
}
