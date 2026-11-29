package main

import (
	"math"
	"testing"
)

func TestPlacementKeysTapAndHold(t *testing.T) {
	var placement placementAdjustment
	placement.update(1|8, 0)
	if placement.height != .1 || placement.yaw != 5 {
		t.Fatalf("tap = height %v, yaw %v", placement.height, placement.yaw)
	}
	placement.update(1|8, .2)
	if math.Abs(placement.height-.7) > 1e-6 || placement.yaw != 15 {
		t.Fatalf("hold = height %v, yaw %v", placement.height, placement.yaw)
	}
	placement.update(0, 0)
	placement.update(2|4, 0)
	if math.Abs(placement.height-.6) > 1e-6 || placement.yaw != 10 {
		t.Fatalf("opposite tap = height %v, yaw %v", placement.height, placement.yaw)
	}
}
