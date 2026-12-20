// Package shaders contains GX's sprite shader sources and their Vulkan modules.
package glshaders

import _ "embed"

// Target SPIR-V 1.5 so GLSL discard remains OpKill without optional device features.

//go:embed sprite.vert
var SpriteVertex string

//go:embed sprite.frag
var SpriteFragment string


