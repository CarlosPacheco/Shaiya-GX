$input v_uv, v_tint, v_viewDepth

#include <bgfx_shader.sh>
#include "world_fog.sh"

SAMPLER2D(s_mesh, 0);

void main()
{
	if (u_gxFogRange.z > .5 && v_viewDepth.y < 0.0) discard;
	gl_FragColor = gx_applyFog(texture2D(s_mesh, v_uv) * v_tint, v_viewDepth.x);
}
