$input v_color0, v_label, v_texcoord0

#include <bgfx_shader.sh>

SAMPLER2D(s_tex, 0);
SAMPLER2D(s_worldDepth, 1);
uniform vec4 u_depthSettings;

void main()
{
	if (u_depthSettings.z > 0.5)
	{
		vec2 uv = vec2(v_texcoord0.x, mix(v_texcoord0.y, 1.0 - v_texcoord0.y, u_depthSettings.x));
		vec2 dx = dFdx(uv), dy = dFdy(uv);
		vec4 face = vec4_splat(0.0);
		for (int y = 0; y < 4; ++y)
		{
			for (int x = 0; x < 4; ++x)
			{
				vec2 offset = (vec2(float(x), float(y)) + 0.5) / 4.0 - 0.5;
				face += texture2D(s_tex, clamp(uv + offset.x * dx + offset.y * dy, vec2_splat(0.0), vec2_splat(1.0)));
			}
		}
		if (u_depthSettings.z < 1.5)
		{
			face.a *= texture2D(s_worldDepth, v_texcoord0).a;
		}
		else
		{
			face.a *= 1.0 - smoothstep(0.88, 0.96, length((v_texcoord0 - vec2_splat(0.5)) * 2.0));
		}
		gl_FragColor = face * (1.0 / 16.0) * v_color0;
		return;
	}
	if (v_label.z >= 0.0)
	{
		vec2 uv = vec2(v_label.x, mix(v_label.y, 1.0 - v_label.y, u_depthSettings.x));
		float depth = texture2D(s_worldDepth, uv).r;
		depth = mix(depth, 1.0 - depth, u_depthSettings.y);
		if (depth + 0.000001 < v_label.z)
		{
			discard;
		}
	}
	vec4 color = texture2D(s_tex, v_texcoord0) * v_color0;
	if (u_depthSettings.w > 0.5)
	{
		color.rgb = vec3_splat(dot(color.rgb, vec3(0.299, 0.587, 0.114)));
	}
	gl_FragColor = color;
}
