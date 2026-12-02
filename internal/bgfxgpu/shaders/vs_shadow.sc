$input a_position
$output v_projected, v_depthHeight

#include <bgfx_shader.sh>

uniform mat4 u_shadowProjector;
uniform vec4 u_shadowParams;

void main()
{
	vec4 worldPosition = vec4(a_position, 1.0);
	gl_Position = mul(u_viewProj, worldPosition);
	gl_Position.z += u_shadowParams.y * gl_Position.w;
	vec4 projected = mul(u_shadowProjector, worldPosition);
	v_projected = projected.xy / projected.w * vec2(0.5, u_shadowParams.x) + 0.5;
	v_depthHeight = vec2(mul(u_view, worldPosition).z, worldPosition.y);
}
