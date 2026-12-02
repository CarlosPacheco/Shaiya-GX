$input v_texcoord0, v_viewDepth

#include <bgfx_shader.sh>
#include "world_fog.sh"

SAMPLER2D(s_waterFrame, 0);
SAMPLER2D(s_waterBackground, 1);
SAMPLER2D(s_waterNormalA, 2);
SAMPLER2D(s_waterNormalB, 3);
SAMPLER2D(s_waterReflection, 4);
uniform vec4 u_waterTint;
uniform vec4 u_waterParams; // time, tile size, bottom-left origin, capture mode

void main()
{
	vec4 surface = texture2D(s_waterFrame, v_texcoord0) * u_waterTint;
	if (surface.a <= 0.0)
	{
		discard;
	}
	float time = u_waterParams.x;
	vec2 base = v_texcoord0 * (u_waterParams.y * (2000.0 / 4096.0));
	vec2 wave = texture2D(s_waterNormalA, base * .15 + vec2(0, time * .045)).xy * .65;
	wave += texture2D(s_waterNormalA, base * .17 + vec2(0, time * .015)).xy * .45;
	wave += texture2D(s_waterNormalB, base * .50 + vec2(0, time * .090)).xy * .16;
	wave += texture2D(s_waterNormalB, base * .55 + vec2(0, time * .030)).xy * .14;
	wave -= vec2(.7, .7);
	vec2 offset = wave * (.07 / max(v_viewDepth, .1));
	if (u_waterParams.z < .5)
	{
		offset.y = -offset.y;
	}
	vec2 uv = (gl_FragCoord.xy - u_viewRect.xy) / u_viewRect.zw;
	if (u_waterParams.w < -.5)
	{
		vec3 transmitted = texture2D(s_waterReflection, uv + offset).rgb;
		gl_FragColor = gx_applyFog(vec4(mix(surface.rgb, transmitted, .5), surface.a), v_viewDepth);
		return;
	}
	vec3 refraction = texture2D(s_waterBackground, uv + offset).rgb;
	if (u_waterParams.w > .5)
	{
		vec2 reflectedOffset = (wave + vec2(0, -.25)) * (-.128 / max(v_viewDepth, .1));
		if (u_waterParams.z < .5) reflectedOffset.y = -reflectedOffset.y;
		vec3 reflection = texture2D(s_waterReflection, uv + reflectedOffset).rgb;
		refraction = mix(mix(refraction, reflection, .5), vec3(.25,.62,.40), .05);
	}
	gl_FragColor = gx_applyFog(vec4(mix(surface.rgb, refraction, .5), surface.a), v_viewDepth);
}
