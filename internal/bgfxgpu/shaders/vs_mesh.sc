$input a_position, a_normal, a_texcoord0, a_texcoord1
$output v_diffuse, v_texcoord0, v_texcoord1, v_viewDepth

#include <bgfx_shader.sh>

uniform vec4 u_light;

void main()
{
	v_viewDepth = vec2(mul(u_modelView, vec4(a_position, 1.0)).z, mul(u_model[0], vec4(a_position, 1.0)).y);
	gl_Position = mul(u_modelViewProj, vec4(a_position, 1.0));
	vec3 normal = normalize(mul(u_model[0], vec4(a_normal, 0.0)).xyz);
	v_diffuse = clamp(u_light.w + max(0.0, dot(normal, -normalize(u_light.xyz))), 0.0, 1.0);
	v_texcoord0 = a_texcoord0;
	v_texcoord1 = a_texcoord1;
}
