package render

import "github.com/Spelunkern/Shaiya-GX/internal/render/gl"

// OpenGL reports whether this process draws with the OpenGL 3.3 compatibility
// renderer; otherwise it draws with Vulkan. Code outside render asks here
// instead of reaching into the OpenGL bindings.
func OpenGL() bool { return gl.Active() }

// Core33 reports an OpenGL context limited to 3.3 features.
func Core33() bool { return gl.Core33 }
