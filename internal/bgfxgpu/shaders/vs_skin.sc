$input a_position, a_normal, a_texcoord0, a_texcoord1, a_indices, a_weight
$output v_diffuse, v_texcoord0, v_texcoord1, v_viewDepth

#include <bgfx_shader.sh>

#define GX_MAX_BONES 96

uniform vec4 u_light;
// Three columns per bone: x = dot(v, row0), y = dot(v, row1), z = dot(v, row2).
uniform vec4 u_bones[GX_MAX_BONES * 3];

void main()
{
	vec4 p = vec4(a_position, 1.0);
	vec4 n = vec4(a_normal, 0.0);
	vec3 position = vec3(0.0, 0.0, 0.0);
	vec3 normal = vec3(0.0, 0.0, 0.0);
	for (int i = 0; i < 3; i++)
	{
		float weight = a_weight[i];
		if (weight > 0.0)
		{
			int bone = int(a_indices[i] + 0.5) * 3;
			position += weight * vec3(dot(p, u_bones[bone]), dot(p, u_bones[bone + 1]), dot(p, u_bones[bone + 2]));
			normal += weight * vec3(dot(n, u_bones[bone]), dot(n, u_bones[bone + 1]), dot(n, u_bones[bone + 2]));
		}
	}
	vec4 local = vec4(position, 1.0);
	v_viewDepth = vec2(mul(u_modelView, local).z, mul(u_model[0], local).y);
	gl_Position = mul(u_modelViewProj, local);
	vec3 world = normalize(mul(u_model[0], vec4(normal, 0.0)).xyz);
	v_diffuse = clamp(u_light.w + max(0.0, dot(world, -normalize(u_light.xyz))), 0.0, 1.0);
	v_texcoord0 = a_texcoord0;
	v_texcoord1 = a_texcoord1;
}
