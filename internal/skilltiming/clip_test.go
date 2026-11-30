package skilltiming

import "testing"

func TestSpinClipFloorIsItsCadence(t *testing.T) {
	for _, id := range []uint16{38, 156} {
		if got := ClipFloor(id); got != SpinCadence {
			t.Fatalf("skill %d floor %v, want %v", id, got, SpinCadence)
		}
	}
}
