$input a_position, a_texcoord0, a_texcoord1
$output v_texcoord0, v_texcoord1, v_viewDepth, v_halo

#include <bgfx_shader.sh>

uniform vec4 u_terrain;
uniform mat4 u_terrainHalo;

void main()
{
	v_viewDepth = vec2(mul(u_view, vec4(a_position, 1.0)).z, a_position.y);
	gl_Position = mul(u_viewProj, vec4(a_position, 1.0));
	v_texcoord0 = a_texcoord0;
	v_texcoord1 = u_terrain.x < 0.0 ? a_position.xz : a_texcoord1;
	v_halo = u_terrain.x < 0.0 ? mul(u_terrainHalo, vec4(a_position, 1.0)) : vec4_splat(0.0);
}
