// Package shaders contains GX's sprite shader sources and their Vulkan modules.
package shaders

import _ "embed"

// Target SPIR-V 1.5 so GLSL discard remains OpKill without optional device features.
//go:generate glslc --target-env=vulkan1.3 --target-spv=spv1.5 -DGX_VULKAN -o sprite.vert.spv sprite.vert
//go:generate glslc --target-env=vulkan1.3 --target-spv=spv1.5 -DGX_VULKAN -o sprite.frag.spv sprite.frag

//go:embed sprite.vert
var SpriteVertex string

//go:embed sprite.frag
var SpriteFragment string

//go:embed sprite.vert.spv
var SpriteVertexSPIRV []byte

//go:embed sprite.frag.spv
var SpriteFragmentSPIRV []byte
