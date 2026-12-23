#!/bin/sh
# Regenerates the DirectX 11 shaders from the Vulkan SPIR-V, so both renderers
# run the same source. Needs spirv-cross (SPIRV_CROSS overrides the path).
set -eu
root=$(cd "$(dirname "$0")/.." && pwd)
cross=${SPIRV_CROSS:-spirv-cross}
out="$root/internal/render/d3d11/shaders"
mkdir -p "$out"
# packed_map.* are written by hand.
find "$out" -name '*.hlsl' ! -name 'packed_map.*' -delete
for f in "$root"/internal/render/shaders/*.spv; do
	name=$(basename "$f" .spv)
	case $name in *_batch*|*_clip*|terrain_overlay*|effect_keys*|effect_packed*) continue ;; esac
	flip=""
	case $name in *.vert) flip="--flip-vert-y" ;; esac
	# Images are stored bottom-up like the Vulkan passes; presentation flips.
	"$cross" "$f" --hlsl --shader-model 50 $flip --output "$out/$name.hlsl"
done
# The overlay pass indexes its textures by layer: unroll the loop, move them past
# the other registers and share one sampler for masks and one for tiles.
"$cross" "$root/internal/render/shaders/terrain_overlay.vert.spv" --hlsl --shader-model 50 --flip-vert-y --output "$out/terrain_overlay.vert.hlsl"
"$cross" "$root/internal/render/shaders/terrain_overlay.frag.spv" --hlsl --shader-model 50 --output "$out/terrain_overlay.frag.hlsl"
sed -i -e 's/overlayTextures\[16\] : register(t0)/overlayTextures[16] : register(t16)/' \
	-e 's/SamplerState _overlayTextures_sampler\[16\] : register(s0);/SamplerState overlayMaskSampler : register(s12);\nSamplerState overlayTileSampler : register(s13);/' \
	-e 's/\(float mask = overlayTextures\[[_0-9]*\]\.Sample(\)_overlayTextures_sampler\[[_0-9]*\]/\1overlayMaskSampler/' \
	-e 's/_overlayTextures_sampler\[[_0-9]*\]/overlayTileSampler/g' \
	-e 's/^\( *\)for (int layer = 0; layer < 7; layer++)/\1[unroll]\n&/' "$out/terrain_overlay.frag.hlsl"
# Direct3D has one register file per resource kind: move the sprite mask and
# depth past the eight-texture array.
sed -i -e 's/register(t1)/register(t8)/' -e 's/register(s1)/register(s8)/' \
	-e 's/register(t2)/register(t9)/' -e 's/register(s2)/register(s9)/' "$out/sprite.frag.hlsl"
# Coloured instancing needs one attribute fewer: read both UVs from TEXCOORD2.
sed -i -e 's/float2 uv : TEXCOORD2;/float4 uvPair : TEXCOORD2;/' -e '/float2 uv2 : TEXCOORD3;/d' \
	-e 's/ uv = stage_input.uv;/ uv = stage_input.uvPair.xy;/' -e 's/ uv2 = stage_input.uv2;/ uv2 = stage_input.uvPair.zw;/' \
	internal/render/d3d11/shaders/scene_colored.vert.hlsl
