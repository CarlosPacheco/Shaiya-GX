layout(binding=15) uniform usampler2D terrainLayerBlocks;
bool terrainLayerEnabled(vec2 worldXZ, uint layerBit) {
 if (layerBit == 0u) return true;
 ivec2 block = clamp(ivec2(worldXZ / 32.0), ivec2(0), textureSize(terrainLayerBlocks, 0) - 1);
 return (texelFetch(terrainLayerBlocks, block, 0).r & layerBit) != 0u;
}
