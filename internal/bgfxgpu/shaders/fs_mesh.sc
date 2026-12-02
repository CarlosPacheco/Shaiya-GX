$input v_diffuse, v_texcoord0, v_texcoord1, v_viewDepth

#include <bgfx_shader.sh>
#include "world_fog.sh"

SAMPLER2D(s_mesh, 0);
SAMPLER2D(s_modelLightmap, 1);
uniform vec4 u_material;
uniform vec4 u_modelTint;

float bayer2(vec2 parity)
{
	return 2.0 * parity.x + 3.0 * parity.y - 4.0 * parity.x * parity.y;
}

void main()
{
	if (u_gxFogRange.z > .5 && v_viewDepth.y < 0.0) discard;
	if (u_material.w > 0.0)
	{
		vec2 pixel = floor(gl_FragCoord.xy);
		float rank = 4.0 * bayer2(mod(pixel, 2.0)) + bayer2(mod(floor(pixel * 0.5), 2.0));
		if (1.0 - u_material.w <= (rank + 0.5) / 16.0)
		{
			discard;
		}
	}
	vec4 color = texture2D(s_mesh, v_texcoord0);
	if (color.a <= u_material.x)
	{
		discard;
	}
	vec3 light = vec3_splat(u_material.z > 0.5 ? 1.0 : v_diffuse);
	if (u_material.y > 0.5)
	{
		light = texture2D(s_modelLightmap, v_texcoord1).rgb;
	}
	gl_FragColor = gx_applyFog(vec4(color.rgb * light, u_material.y < -0.5 ? 1.0 : color.a) * u_modelTint, v_viewDepth.x);
}
