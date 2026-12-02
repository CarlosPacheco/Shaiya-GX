$input a_position, a_texcoord0, i_data0, i_data1, i_data2, i_data3, i_data4
$output v_uv, v_tint, v_viewDepth

#include <bgfx_shader.sh>

void main()
{
	mat4 world = mtxFromCols(i_data0, i_data1, i_data2, i_data3);
	vec4 position = mul(world, vec4(a_position, 1.0));
	v_viewDepth = vec2(mul(u_view, position).z, position.y);
	gl_Position = mul(u_viewProj, position);
	v_uv = a_texcoord0;
	v_tint = i_data4;
}
