#!/bin/sh
# Regenerates the DirectX 11 shaders from the Vulkan SPIR-V, so both renderers
# run the same source. Needs spirv-cross (SPIRV_CROSS overrides the path).
set -eu
root=$(cd "$(dirname "$0")/.." && pwd)
cross=${SPIRV_CROSS:-spirv-cross}
out="$root/internal/render/d3d11/shaders"
mkdir -p "$out"
rm -f "$out"/*.hlsl
for f in "$root"/internal/render/shaders/*.spv; do
	"$cross" "$f" --hlsl --shader-model 50 --output "$out/$(basename "$f" .spv).hlsl"
done
# Direct3D 11 cannot index texture arrays dynamically: it draws unbatched.
rm -f "$out"/*_batch*.frag.hlsl "$out"/*_batch*.vert.hlsl
