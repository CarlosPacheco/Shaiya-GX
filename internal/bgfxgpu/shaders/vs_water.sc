$input a_position, a_texcoord0
$output v_texcoord0, v_viewDepth

#include <bgfx_shader.sh>

void main()
{
	vec4 position = vec4(a_position, 1.0);
	gl_Position = mul(u_modelViewProj, position);
	v_viewDepth = mul(u_modelView, position).z;
	v_texcoord0 = a_texcoord0;
}
