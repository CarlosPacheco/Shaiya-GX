$input a_position, a_normal, a_texcoord0, a_texcoord1, i_data0, i_data1, i_data2, i_data3
$output v_diffuse, v_texcoord0, v_texcoord1, v_viewDepth

#include <bgfx_shader.sh>

uniform vec4 u_light;

void main()
{
	mat4 model = mtxFromCols(i_data0, i_data1, i_data2, i_data3);
	vec4 world = mul(model, vec4(a_position, 1.0));
	v_viewDepth = vec2(mul(u_view, world).z, world.y);
	gl_Position = mul(u_viewProj, world);
	vec3 normal = normalize(mul(model, vec4(a_normal, 0.0)).xyz);
	v_diffuse = clamp(u_light.w + max(0.0, dot(normal, -normalize(u_light.xyz))), 0.0, 1.0);
	v_texcoord0 = a_texcoord0;
	v_texcoord1 = a_texcoord1;
}
