$input v_projected, v_depthHeight

#include <bgfx_shader.sh>
#include "world_fog.sh"

SAMPLER2D(s_shadowMask, 0);

void main()
{
	if ((u_gxFogRange.z > 0.5 && v_depthHeight.y < 0.0) ||
	    any(lessThan(v_projected, vec2_splat(0.0))) ||
	    any(greaterThan(v_projected, vec2_splat(1.0))))
		discard;
	float nearFog = u_gxFogRange.x;
	float farFog = u_gxFogRange.y;
	float visibility = farFog > nearFog ? clamp((farFog - v_depthHeight.x) / (farFog - nearFog), 0.0, 1.0) : 1.0;
	gl_FragColor = vec4(0.0, 0.0, 0.0, texture2D(s_shadowMask, v_projected).a * 0.45 * visibility);
}
