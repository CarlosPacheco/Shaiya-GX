$input v_texcoord0, v_texcoord1, v_viewDepth, v_halo

#include <bgfx_shader.sh>
#include "world_fog.sh"

SAMPLER2D(s_lightmap, 0);
SAMPLER2D(s_blocks, 1);
SAMPLER2D(s_mask0, 2);
SAMPLER2D(s_tile0, 3);
SAMPLER2D(s_mask1, 4);
SAMPLER2D(s_tile1, 5);
SAMPLER2D(s_mask2, 6);
SAMPLER2D(s_tile2, 7);
SAMPLER2D(s_mask3, 8);
SAMPLER2D(s_tile3, 9);
SAMPLER2D(s_mask4, 10);
SAMPLER2D(s_tile4, 11);
SAMPLER2D(s_mask5, 12);
SAMPLER2D(s_tile5, 13);
SAMPLER2D(s_mask6, 14);
SAMPLER2D(s_tile6, 15);
uniform vec4 u_terrainLayers[7];

// The original pass stores each layer into an RGBA8 framebuffer.
vec3 quantizeColor(vec3 color)
{
	return floor(clamp(color, 0.0, 1.0) * 255.0 + 0.5) / 255.0;
}

vec3 terrainColor(vec3 tile, vec3 light, float depth)
{
	return gx_applyFog(vec4(tile * light, 1.0), depth).rgb;
}

// Direct3D leaves implicit derivatives undefined inside data-dependent branches,
// which corrupted mip selection. Derivatives are taken once, outside every
// branch, and each fetch uses them explicitly.
#define COMPOSITE_LAYER(N, MASK, TILE) \
	if (u_terrainLayers[N].x > 0.0 && (blockSide <= 0.0 || u_terrainLayers[N].y <= 0.0 || mod(floor(bits / u_terrainLayers[N].y), 2.0) > 0.0)) { \
		float alpha = texture2DGrad(MASK, v_texcoord0, maskDx, maskDy).a; \
		if (alpha > 7.5 / 255.0) { \
			vec3 tile = texture2DGrad(TILE, v_texcoord1 / u_terrainLayers[N].x, tileDx / u_terrainLayers[N].x, tileDy / u_terrainLayers[N].x).rgb; \
			color = quantizeColor(mix(color, terrainColor(tile, light, v_viewDepth.x), alpha)); \
		} \
	}

void main()
{
	if (u_gxFogRange.z > .5 && v_viewDepth.y < 0.0) discard;
	vec2 maskDx = dFdx(v_texcoord0);
	vec2 maskDy = dFdy(v_texcoord0);
	vec2 tileDx = dFdx(v_texcoord1);
	vec2 tileDy = dFdy(v_texcoord1);
	vec3 light = texture2D(s_lightmap, v_texcoord0).rgb;
	vec3 base = texture2D(s_tile0, v_texcoord1 / u_terrainLayers[0].x).rgb;
	float blockSide = u_terrainLayers[0].w;
	float bits = 255.0;
	if (blockSide > 0.0)
	{
		vec2 blockUV = (floor(v_texcoord1 / 32.0) + 0.5) / blockSide;
		bits = floor(texture2DLod(s_blocks, blockUV, 0.0).r * 255.0 + 0.5);
	}
	vec3 color = quantizeColor(terrainColor(base, light, v_viewDepth.x));
	COMPOSITE_LAYER(1, s_mask1, s_tile1)
	COMPOSITE_LAYER(2, s_mask2, s_tile2)
	COMPOSITE_LAYER(3, s_mask3, s_tile3)
	COMPOSITE_LAYER(4, s_mask4, s_tile4)
	COMPOSITE_LAYER(5, s_mask5, s_tile5)
	COMPOSITE_LAYER(6, s_mask6, s_tile6)
	gl_FragColor = vec4(color, 1.0);
}
