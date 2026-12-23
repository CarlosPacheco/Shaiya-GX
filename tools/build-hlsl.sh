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
	name=$(basename "$f" .spv)
	case $name in *_batch*|*_clip*|terrain_overlay*|effect_keys*|effect_packed*) continue ;; esac
	flip=""
	case $name in *.vert) flip="--flip-vert-y" ;; esac
	# Images are stored bottom-up like the Vulkan passes; presentation flips.
	"$cross" "$f" --hlsl --shader-model 50 $flip --output "$out/$name.hlsl"
done
# Direct3D has one register file per resource kind: move the sprite mask and
# depth past the eight-texture array.
sed -i -e 's/register(t1)/register(t8)/' -e 's/register(s1)/register(s8)/' \
	-e 's/register(t2)/register(t9)/' -e 's/register(s2)/register(s9)/' "$out/sprite.frag.hlsl"
# Coloured instancing needs one attribute fewer: read both UVs from TEXCOORD2.
sed -i -e 's/float2 uv : TEXCOORD2;/float4 uvPair : TEXCOORD2;/' -e '/float2 uv2 : TEXCOORD3;/d' \
	-e 's/ uv = stage_input.uv;/ uv = stage_input.uvPair.xy;/' -e 's/ uv2 = stage_input.uv2;/ uv2 = stage_input.uvPair.zw;/' \
	internal/render/d3d11/shaders/scene_colored.vert.hlsl
