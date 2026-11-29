package scene

import (
	"testing"

	"github.com/Spelunkern/Shaiya-GX/internal/data/world"
	"github.com/Spelunkern/Shaiya-GX/internal/render"
)

func TestLayoutAudioListenerUsesPlayerHeight(t *testing.T) {
	field := &World{
		WLD: &world.WLD{MapSize: 2}, side: 2, step: 2,
		heights: []float32{4, 4, 4, 4},
	}
	eye := render.V3{1, 38, 1}
	if pos := field.LayoutAudioListener(eye); pos != (render.V3{1, 4, 1}) {
		t.Fatalf("field audio listener: %v", pos)
	}
	if pos := field.LayoutAudioListener(render.V3{3, 38, 1}); pos[1] != 38 {
		t.Fatalf("listener outside the field was clamped: %v", pos)
	}
	field.water = &waterSurface{}
	field.heights = []float32{-4, -4, -4, -4}
	if pos := field.LayoutAudioListener(eye); pos[1] != waterSurfaceY {
		t.Fatalf("swimming audio listener: %v", pos)
	}
}
