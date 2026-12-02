package shaders

import (
	_ "embed"
	"strings"
)

//go:generate glslc --target-env=vulkan1.3 --target-spv=spv1.5 -DGX_VULKAN -o scene.vert.spv scene.vert
//go:generate glslc --target-env=vulkan1.3 --target-spv=spv1.5 -DGX_VULKAN -o scene.frag.spv scene.frag
//go:generate glslc --target-env=vulkan1.3 --target-spv=spv1.5 -DGX_VULKAN -o skin.vert.spv skin.vert
//go:generate glslc --target-env=vulkan1.3 --target-spv=spv1.5 -DGX_VULKAN -DGX_FRAGMENT_CLIP -o scene_clip.vert.spv scene.vert
//go:generate glslc --target-env=vulkan1.3 --target-spv=spv1.5 -DGX_VULKAN -DGX_FRAGMENT_CLIP -o scene_clip.frag.spv scene.frag
//go:generate glslc --target-env=vulkan1.3 --target-spv=spv1.5 -DGX_VULKAN -DGX_FRAGMENT_CLIP -o skin_clip.vert.spv skin.vert
//go:generate glslc --target-env=vulkan1.3 --target-spv=spv1.5 -DGX_VULKAN -DGX_SKIN_CROWD -o skin_crowd.vert.spv skin.vert
//go:generate glslc --target-env=vulkan1.3 --target-spv=spv1.5 -DGX_VULKAN -DGX_SKIN_CROWD -DGX_FRAGMENT_CLIP -o skin_crowd_clip.vert.spv skin.vert
//go:generate glslc --target-env=vulkan1.3 --target-spv=spv1.5 -o map.vert.spv map.vert
//go:generate glslc --target-env=vulkan1.3 --target-spv=spv1.5 -o map.frag.spv map.frag
//go:generate glslc --target-env=vulkan1.3 --target-spv=spv1.5 -DGX_FRAGMENT_CLIP -o map_clip.vert.spv map.vert
//go:generate glslc --target-env=vulkan1.3 --target-spv=spv1.5 -DGX_FRAGMENT_CLIP -o map_clip.frag.spv map.frag
//go:generate glslc --target-env=vulkan1.3 --target-spv=spv1.5 -DGX_VULKAN -DGX_INSTANCED -o scene_instanced.vert.spv scene.vert
//go:generate glslc --target-env=vulkan1.3 --target-spv=spv1.5 -DGX_VULKAN -DGX_INSTANCED -DGX_FRAGMENT_CLIP -o scene_instanced_clip.vert.spv scene.vert
//go:generate glslc --target-env=vulkan1.3 --target-spv=spv1.5 -DGX_INSTANCED -o map_instanced.vert.spv map.vert
//go:generate glslc --target-env=vulkan1.3 --target-spv=spv1.5 -DGX_INSTANCED -DGX_FRAGMENT_CLIP -o map_instanced_clip.vert.spv map.vert
//go:generate glslc --target-env=vulkan1.3 --target-spv=spv1.5 -DGX_INSTANCED -DGX_MAP_BATCH -o map_batch.vert.spv map.vert
//go:generate glslc --target-env=vulkan1.3 --target-spv=spv1.5 -DGX_MAP_BATCH -o map_batch.frag.spv map.frag
//go:generate glslc --target-env=vulkan1.3 --target-spv=spv1.5 -DGX_INSTANCED -DGX_MAP_BATCH -DGX_FRAGMENT_CLIP -o map_batch_clip.vert.spv map.vert
//go:generate glslc --target-env=vulkan1.3 --target-spv=spv1.5 -DGX_MAP_BATCH -DGX_FRAGMENT_CLIP -o map_batch_clip.frag.spv map.frag
//go:generate glslc --target-env=vulkan1.3 --target-spv=spv1.5 -DGX_VULKAN -DGX_INSTANCED -DGX_INSTANCE_COLOR -o scene_colored.vert.spv scene.vert
//go:generate glslc --target-env=vulkan1.3 --target-spv=spv1.5 -DGX_VULKAN -DGX_INSTANCE_COLOR -o scene_colored.frag.spv scene.frag
//go:generate glslc --target-env=vulkan1.3 --target-spv=spv1.5 -DGX_VULKAN -DGX_INSTANCED -DGX_INSTANCE_COLOR -DGX_FRAGMENT_CLIP -o scene_colored_clip.vert.spv scene.vert
//go:generate glslc --target-env=vulkan1.3 --target-spv=spv1.5 -DGX_VULKAN -DGX_INSTANCE_COLOR -DGX_FRAGMENT_CLIP -o scene_colored_clip.frag.spv scene.frag

//go:generate glslc --target-env=vulkan1.3 --target-spv=spv1.5 -DGX_VULKAN -DGX_TERRAIN_OVERLAY -o terrain_overlay.vert.spv scene.vert
//go:generate glslc --target-env=vulkan1.3 --target-spv=spv1.5 -DGX_VULKAN -DGX_TERRAIN_OVERLAY -o terrain_overlay.frag.spv scene.frag
//go:generate glslc --target-env=vulkan1.3 --target-spv=spv1.5 -DGX_VULKAN -DGX_TERRAIN_OVERLAY -DGX_FRAGMENT_CLIP -o terrain_overlay_clip.vert.spv scene.vert
//go:generate glslc --target-env=vulkan1.3 --target-spv=spv1.5 -DGX_VULKAN -DGX_TERRAIN_OVERLAY -DGX_FRAGMENT_CLIP -o terrain_overlay_clip.frag.spv scene.frag

//go:generate glslc --target-env=vulkan1.3 --target-spv=spv1.5 -DGX_VULKAN -DGX_INSTANCED -DGX_INSTANCE_COLOR -DGX_EFFECT_BATCH -o effect_batch.vert.spv scene.vert
//go:generate glslc --target-env=vulkan1.3 --target-spv=spv1.5 -DGX_VULKAN -DGX_INSTANCE_COLOR -DGX_EFFECT_BATCH -o effect_batch.frag.spv scene.frag
//go:generate glslc --target-env=vulkan1.3 --target-spv=spv1.5 -DGX_VULKAN -DGX_INSTANCED -DGX_INSTANCE_COLOR -DGX_EFFECT_BATCH -DGX_FRAGMENT_CLIP -o effect_batch_clip.vert.spv scene.vert
//go:generate glslc --target-env=vulkan1.3 --target-spv=spv1.5 -DGX_VULKAN -DGX_INSTANCE_COLOR -DGX_EFFECT_BATCH -DGX_FRAGMENT_CLIP -o effect_batch_clip.frag.spv scene.frag

//go:generate glslc --target-env=vulkan1.3 --target-spv=spv1.5 -DGX_VULKAN -DGX_SKIN_BATCH -DGX_SKIN_CROWD -o skin_batch.vert.spv skin.vert
//go:generate glslc --target-env=vulkan1.3 --target-spv=spv1.5 -DGX_VULKAN -DGX_SKIN_BATCH -o skin_batch.frag.spv scene.frag
//go:generate glslc --target-env=vulkan1.3 --target-spv=spv1.5 -DGX_VULKAN -DGX_SKIN_BATCH -DGX_SKIN_CROWD -DGX_FRAGMENT_CLIP -o skin_batch_clip.vert.spv skin.vert
//go:generate glslc --target-env=vulkan1.3 --target-spv=spv1.5 -DGX_VULKAN -DGX_SKIN_BATCH -DGX_FRAGMENT_CLIP -o skin_batch_clip.frag.spv scene.frag

//go:generate glslc --target-env=vulkan1.3 --target-spv=spv1.5 -DGX_VULKAN -DGX_INSTANCED -DGX_INSTANCE_COLOR -DGX_EFFECT_KEYS -o effect_keys.vert.spv scene.vert
//go:generate glslc --target-env=vulkan1.3 --target-spv=spv1.5 -DGX_VULKAN -DGX_INSTANCED -DGX_INSTANCE_COLOR -DGX_EFFECT_KEYS -DGX_FRAGMENT_CLIP -o effect_keys_clip.vert.spv scene.vert

//go:generate glslc --target-env=vulkan1.3 --target-spv=spv1.5 -DGX_VULKAN -DGX_INSTANCED -DGX_CLOTH_INSTANCED -o cloth_instanced.vert.spv scene.vert
//go:generate glslc --target-env=vulkan1.3 --target-spv=spv1.5 -DGX_VULKAN -DGX_INSTANCED -DGX_CLOTH_INSTANCED -DGX_FRAGMENT_CLIP -o cloth_instanced_clip.vert.spv scene.vert

//go:embed cloth_instanced.vert.spv
var ClothInstancedVertexSPIRV []byte

//go:embed cloth_instanced_clip.vert.spv
var ClothInstancedClipVertexSPIRV []byte

//go:generate glslc --target-env=vulkan1.3 --target-spv=spv1.5 -DGX_VULKAN -DGX_CLOTH_BATCH -DGX_INSTANCED -DGX_CLOTH_INSTANCED -o cloth_batch.vert.spv scene.vert
//go:embed cloth_batch.vert.spv
var ClothBatchVertexSPIRV []byte

//go:generate glslc --target-env=vulkan1.3 --target-spv=spv1.5 -DGX_VULKAN -DGX_CLOTH_BATCH -o cloth_batch.frag.spv scene.frag
//go:embed cloth_batch.frag.spv
var ClothBatchFragmentSPIRV []byte

//go:generate glslc --target-env=vulkan1.3 --target-spv=spv1.5 -DGX_VULKAN -DGX_CLOTH_BATCH -DGX_INSTANCED -DGX_CLOTH_INSTANCED -DGX_FRAGMENT_CLIP -o cloth_batch_clip.vert.spv scene.vert
//go:embed cloth_batch_clip.vert.spv
var ClothBatchClipVertexSPIRV []byte

//go:generate glslc --target-env=vulkan1.3 --target-spv=spv1.5 -DGX_VULKAN -DGX_CLOTH_BATCH -DGX_FRAGMENT_CLIP -o cloth_batch_clip.frag.spv scene.frag
//go:embed cloth_batch_clip.frag.spv
var ClothBatchClipFragmentSPIRV []byte

//go:generate glslc --target-env=vulkan1.3 --target-spv=spv1.5 -DGX_VULKAN -DGX_INSTANCED -DGX_INSTANCE_COLOR -DGX_EFFECT_BATCH -DGX_EFFECT_PACKED_KEYS -o effect_packed_keys.vert.spv scene.vert
//go:generate glslc --target-env=vulkan1.3 --target-spv=spv1.5 -DGX_VULKAN -DGX_INSTANCED -DGX_INSTANCE_COLOR -DGX_EFFECT_BATCH -DGX_EFFECT_PACKED_KEYS -DGX_FRAGMENT_CLIP -o effect_packed_keys_clip.vert.spv scene.vert

//go:embed effect_packed_keys.vert.spv
var EffectPackedKeysVertexSPIRV []byte

//go:embed effect_packed_keys_clip.vert.spv
var EffectPackedKeysClipVertexSPIRV []byte

//go:generate glslc --target-env=vulkan1.3 --target-spv=spv1.5 -DGX_VULKAN -DGX_EQUIPMENT_BATCH -DGX_INSTANCED -o equipment_batch.vert.spv scene.vert
//go:embed equipment_batch.vert.spv
var EquipmentBatchVertexSPIRV []byte

//go:generate glslc --target-env=vulkan1.3 --target-spv=spv1.5 -DGX_VULKAN -DGX_EQUIPMENT_BATCH -o equipment_batch.frag.spv scene.frag
//go:embed equipment_batch.frag.spv
var EquipmentBatchFragmentSPIRV []byte

//go:generate glslc --target-env=vulkan1.3 --target-spv=spv1.5 -DGX_VULKAN -DGX_EQUIPMENT_BATCH -DGX_FRAGMENT_CLIP -DGX_INSTANCED -o equipment_batch_clip.vert.spv scene.vert
//go:embed equipment_batch_clip.vert.spv
var EquipmentBatchClipVertexSPIRV []byte

//go:generate glslc --target-env=vulkan1.3 --target-spv=spv1.5 -DGX_VULKAN -DGX_EQUIPMENT_BATCH -DGX_FRAGMENT_CLIP -o equipment_batch_clip.frag.spv scene.frag
//go:embed equipment_batch_clip.frag.spv
var EquipmentBatchClipFragmentSPIRV []byte

//go:embed scene.vert
var sceneVertex string

//go:embed scene.frag
var sceneFragment string

//go:embed skin.vert
var skinVertex string

//go:embed scene_uniforms.glsl
var sceneUniforms string

//go:embed terrain_layer_blocks.glsl
var TerrainLayerBlocks string

//go:embed scene.vert.spv
var SceneVertexSPIRV []byte

//go:embed scene.frag.spv
var SceneFragmentSPIRV []byte

//go:embed skin.vert.spv
var SkinVertexSPIRV []byte

//go:embed scene_clip.vert.spv
var SceneClipVertexSPIRV []byte

//go:embed scene_clip.frag.spv
var SceneClipFragmentSPIRV []byte

//go:embed skin_clip.vert.spv
var SkinClipVertexSPIRV []byte

//go:embed skin_crowd.vert.spv
var SkinCrowdVertexSPIRV []byte

//go:embed skin_crowd_clip.vert.spv
var SkinCrowdClipVertexSPIRV []byte

//go:embed map.vert.spv
var MapVertexSPIRV []byte

//go:embed map.frag.spv
var MapFragmentSPIRV []byte

//go:embed map_clip.vert.spv
var MapClipVertexSPIRV []byte

//go:embed map_clip.frag.spv
var MapClipFragmentSPIRV []byte

//go:embed scene_instanced.vert.spv
var SceneInstancedVertexSPIRV []byte

//go:embed scene_instanced_clip.vert.spv
var SceneInstancedClipVertexSPIRV []byte

//go:embed map_instanced.vert.spv
var MapInstancedVertexSPIRV []byte

//go:embed map_instanced_clip.vert.spv
var MapInstancedClipVertexSPIRV []byte

//go:embed map_batch.vert.spv
var MapBatchVertexSPIRV []byte

//go:embed map_batch.frag.spv
var MapBatchFragmentSPIRV []byte

//go:embed map_batch_clip.vert.spv
var MapBatchClipVertexSPIRV []byte

//go:embed map_batch_clip.frag.spv
var MapBatchClipFragmentSPIRV []byte

//go:embed scene_colored.vert.spv
var SceneColoredVertexSPIRV []byte

//go:embed scene_colored.frag.spv
var SceneColoredFragmentSPIRV []byte

//go:embed scene_colored_clip.vert.spv
var SceneColoredClipVertexSPIRV []byte

//go:embed scene_colored_clip.frag.spv
var SceneColoredClipFragmentSPIRV []byte

//go:embed terrain_overlay.vert.spv
var TerrainOverlayVertexSPIRV []byte

//go:embed terrain_overlay.frag.spv
var TerrainOverlayFragmentSPIRV []byte

//go:embed terrain_overlay_clip.vert.spv
var TerrainOverlayClipVertexSPIRV []byte

//go:embed terrain_overlay_clip.frag.spv
var TerrainOverlayClipFragmentSPIRV []byte

//go:embed effect_batch.vert.spv
var EffectBatchVertexSPIRV []byte

//go:embed effect_batch.frag.spv
var EffectBatchFragmentSPIRV []byte

//go:embed effect_batch_clip.vert.spv
var EffectBatchClipVertexSPIRV []byte

//go:embed effect_batch_clip.frag.spv
var EffectBatchClipFragmentSPIRV []byte

//go:embed skin_batch.vert.spv
var SkinBatchVertexSPIRV []byte

//go:embed skin_batch.frag.spv
var SkinBatchFragmentSPIRV []byte

//go:embed skin_batch_clip.vert.spv
var SkinBatchClipVertexSPIRV []byte

//go:embed skin_batch_clip.frag.spv
var SkinBatchClipFragmentSPIRV []byte

//go:embed effect_keys.vert.spv
var EffectKeysVertexSPIRV []byte

//go:embed effect_keys_clip.vert.spv
var EffectKeysClipVertexSPIRV []byte

// OpenGL consumes a single source string. GLSLC handles these includes directly.
var sceneIncludes = strings.NewReplacer(
	`#include "scene_uniforms.glsl"`, sceneUniforms,
	`#include "terrain_layer_blocks.glsl"`, TerrainLayerBlocks,
)

var (
	SceneVertex   = sceneIncludes.Replace(sceneVertex)
	SceneFragment = sceneIncludes.Replace(sceneFragment)
	SkinVertex    = sceneIncludes.Replace(skinVertex)
)
