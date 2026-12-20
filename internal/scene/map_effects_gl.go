package scene

import (
	"github.com/Spelunkern/Shaiya-GX/internal/render"
	"math"
)

func mapEffectCameraReach(proj render.M4) (float32, bool) {
	denominator := 1 - proj[10]
	if denominator >= 0 || proj[14] >= 0 || proj[0] == 0 || proj[5] == 0 {
		return 0, false
	}
	far := proj[14] / denominator
	if far <= 0 || math.IsInf(float64(far), 0) || math.IsNaN(float64(far)) {
		return 0, false
	}
	x, y := float64(1/proj[0]), float64(1/proj[5])
	return far * float32(math.Sqrt(1+x*x+y*y)), true
}

func mapEffectWithinReach(cameraReach float32, valid bool, distanceSquared, radius float32) bool {
	if !valid {
		return true
	}
	reach := cameraReach + radius
	return distanceSquared <= reach*reach
}
