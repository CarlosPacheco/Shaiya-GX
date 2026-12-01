package mapgeometry

import (
	"testing"

	"github.com/Spelunkern/Shaiya-GX/internal/collision"
)

func TestNativeGroundRaysDownFromTwoHundred(t *testing.T) {
	g := &Geometry{}
	g.Reindex()
	floor := func(y float64) {
		g.Add(collision.Triangle{{0, y, 0}, {0, y, 10}, {10, y, 0}})
		g.Add(collision.Triangle{{10, y, 10}, {10, y, 0}, {0, y, 10}})
	}
	if got := g.NativeGround(5, 5); got != 0 {
		t.Fatal("no surface must give 0", got)
	}
	floor(20)
	floor(60)
	floor(250) // above the ray origin
	if got := g.NativeGround(5, 5); got != 60 {
		t.Fatal("want the highest surface below 200", got)
	}
}
