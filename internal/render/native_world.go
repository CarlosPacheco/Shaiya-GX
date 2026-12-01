package render

import "math"

// NativeWorldAlphaRef translates ALPHAFUNC=GREATEREQUAL to the shared shader's
// strict-greater discard. Game.exe 0x44867a uses 80 for normal SMOD; 0x5a4090
// uses 8 for dungeon geometry and the MAni pass at 0x44846a.
func NativeWorldAlphaRef(mani bool) float32 {
	value := float32(80) / 255
	if mani {
		value = float32(8) / 255
	}
	return math.Nextafter32(value, 0)
}

// NativeCreatureAlphaRef is the opaque monster/pet pass's inherited alpha
// test. Core 0x4396d0 enables it and 0x5746d2 sets GREATER_EQUAL 8.
func NativeCreatureAlphaRef() float32 {
	return math.Nextafter32(float32(8)/255, 0)
}
