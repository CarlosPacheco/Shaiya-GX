package glshaders

import (
	_ "embed"
	"strings"
)

//go:embed scene.vert
var sceneVertex string

//go:embed scene.frag
var sceneFragment string

//go:embed skin.vert
var skinVertex string

//go:embed scene_uniforms.glsl
var sceneUniforms string

//go:embed painted_sky.glsl
var paintedSky string

// The Vulkan renderer reads the sky colours and the day's light from its
// uniform block; here they are loose uniforms.
var skyUniforms = strings.NewReplacer("gx.projector", "skyPalette", "gx.dayLift", "dayLift")

//go:embed terrain_layer_blocks.glsl
var TerrainLayerBlocks string

// OpenGL consumes a single source string. GLSLC handles these includes directly.
var sceneIncludes = strings.NewReplacer(
	`#include "scene_uniforms.glsl"`, sceneUniforms,
	`#include "terrain_layer_blocks.glsl"`, TerrainLayerBlocks,
	`#include "painted_sky.glsl"`, skyUniforms.Replace(paintedSky),
)

var (
	SceneVertex   = sceneIncludes.Replace(sceneVertex)
	SceneFragment = sceneIncludes.Replace(sceneFragment)
	SkinVertex    = sceneIncludes.Replace(skinVertex)
)
