//go:build gx_bgfx && cgo && (windows || darwin || (linux && !x11 && !wayland))

package bgfxgpu

import "testing"

func TestReflectionCacheExpiresAndInvalidates(t *testing.T) {
	input := reflectionState{target: &RenderTarget{}}
	cache := reflectionCache{input: input}
	if !cache.reuse(input, 1.0/60) || cache.reuse(input, 1.0/60) {
		t.Fatal("at 60 Hz exactly one frame can reuse a capture")
	}
	cache.age = 0
	moved := input
	moved.eye[0]++
	if cache.reuse(moved, 1.0/60) || cache.reuse(input, .25) {
		t.Fatal("moving the camera or a long frame must refresh the capture")
	}
}
