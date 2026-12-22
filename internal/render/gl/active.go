package gl

var active bool

// Activate selects the OpenGL 3.3 compatibility renderer for this process.
func Activate() { active = true }

// Active reports whether OpenGL draws; otherwise Vulkan does.
func Active() bool { return active }
