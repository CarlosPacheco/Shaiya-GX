$input a_position, a_texcoord0, a_texcoord1
$output v_texcoord0, v_texcoord1, v_viewDepth

#include <bgfx_shader.sh>

void main()
{
	v_viewDepth = vec2(mul(u_view, vec4(a_position, 1.0)).z, a_position.y);
	gl_Position = mul(u_viewProj, vec4(a_position, 1.0));
	v_texcoord0 = a_texcoord0;
	v_texcoord1 = a_texcoord1;
}
