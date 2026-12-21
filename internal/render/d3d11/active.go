// Package d3d11 holds the DirectX 11 renderer's Windows bindings. It talks to
// COM directly, so it needs no C++ bridge, and is independent of the Vulkan and
// OpenGL renderers.
package d3d11

var active bool

// Activate selects the DirectX 11 renderer for this process.
func Activate() { active = true }

// Active reports whether DirectX 11 draws.
func Active() bool { return active }
