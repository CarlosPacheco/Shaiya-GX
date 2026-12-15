package skilltiming

import "time"

// oneSecond lists the instant skills that would otherwise repeat faster than
// the fastest basic attack at high attack speed.
var oneSecond = map[uint16]bool{
	29: true, 47: true, 65: true, 66: true, 98: true, 99: true, 101: true, 103: true,
	109: true, 110: true, 115: true, 124: true, 137: true, 138: true, 144: true, 146: true,
	187: true, 314: true, 315: true, 316: true, 317: true, 318: true, 319: true,
}

// Minimum is the shortest time before the action that follows skillID, or zero.
func Minimum(skillID uint16) time.Duration {
	if oneSecond[skillID] {
		return time.Second
	}
	return 0
}

// ClipFloor returns the dedicated instant animation duration for skillID, never
// below Minimum. The caller uses the active definition to decide whether the
// cast path applies. Other weapon swings and skills without a generated clip
// return zero.
func ClipFloor(skillID uint16) time.Duration {
	if Spin(skillID) {
		return SpinCadence
	}
	return max(Minimum(skillID), time.Duration(clipMilliseconds[skillID])*time.Millisecond)
}
