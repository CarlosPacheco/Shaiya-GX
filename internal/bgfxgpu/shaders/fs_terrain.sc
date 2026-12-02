$input v_texcoord0, v_texcoord1, v_viewDepth, v_halo

#include <bgfx_shader.sh>
#include "world_fog.sh"

SAMPLER2D(s_mask, 0);
SAMPLER2D(s_tile, 1);
SAMPLER2D(s_lightmap, 2);
SAMPLER2D(s_blocks, 3);
uniform vec4 u_terrain;

void main()
{
	if (u_gxFogRange.z > .5 && v_viewDepth.y < 0.0) discard;
	if (u_terrain.x < 0.0)
	{
		if (any(greaterThan(abs(v_texcoord1 - u_terrain.yz), vec2_splat(u_terrain.w))) || v_halo.w <= 0.0) discard;
		vec2 uv = v_halo.xy / v_halo.w * vec2(9.8, -9.8) + 0.5;
		if (any(lessThan(uv, vec2_splat(0.0))) || any(greaterThan(uv, vec2_splat(1.0)))) discard;
		vec4 halo = texture2D(s_mask, uv);
		if (u_gxFogRange.y > u_gxFogRange.x)
			halo.a *= clamp((u_gxFogRange.y - v_viewDepth.x) / (u_gxFogRange.y - u_gxFogRange.x), 0.0, 1.0);
		gl_FragColor = halo;
		return;
	}
	float alpha = texture2D(s_mask, v_texcoord0).a;
	if (alpha <= u_terrain.y)
	{
		discard;
	}
	if (u_terrain.z > 0.0 && u_terrain.w > 0.0)
	{
		vec2 blockUV = (floor(v_texcoord1 / 32.0) + 0.5) / u_terrain.w;
		float bits = floor(texture2D(s_blocks, blockUV).r * 255.0 + 0.5);
		if (mod(floor(bits / u_terrain.z), 2.0) == 0.0)
		{
			discard;
		}
	}
	vec3 tile = texture2D(s_tile, v_texcoord1 / u_terrain.x).rgb;
	vec3 light = texture2D(s_lightmap, v_texcoord0).rgb;
	gl_FragColor = gx_applyFog(vec4(tile * light, alpha), v_viewDepth.x);
}
