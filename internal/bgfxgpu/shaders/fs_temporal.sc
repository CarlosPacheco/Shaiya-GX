$input v_uv

#include <bgfx_shader.sh>

SAMPLER2D(s_temporalColor, 0);
SAMPLER2D(s_temporalDepth, 1);
SAMPLER2D(s_historyColor, 2);
SAMPLER2D(s_historyDepth, 3);
uniform mat4 u_reprojection;
// Pixel size, whether history is valid, and the depth at infinity.
uniform vec4 u_temporal;
// Projection jitter in NDC and render-target origin.
uniform vec4 u_temporalJitter;

float luma(vec3 color)
{
	return dot(color, vec3(.299, .587, .114));
}

void main()
{
	vec2 px = u_temporal.xy;
	float ySign = 2.0 * u_temporalJitter.z - 1.0;
	vec2 stableUV = vec2(v_uv.x, mix(v_uv.y, 1.0 - v_uv.y, u_temporalJitter.z));
	vec2 jitter = u_temporalJitter.xy * vec2(1.0, ySign);
	vec2 uv = clamp(stableUV + jitter * .5, px * .5, vec2_splat(1.0) - px * .5);
	float depth = texture2D(s_temporalDepth, uv).r;
	vec3 color = texture2D(s_temporalColor, uv).rgb;
	gl_FragDepth = depth;
	vec2 ndc = (uv * 2.0 - 1.0) * vec2(1.0, ySign);
	vec4 clip = mul(u_reprojection, vec4(ndc, depth, 1.0));
	float weight = 0.0;
	vec3 history = color;
	if (u_temporal.z > .5 && clip.w > 0.0)
	{
		vec3 previous = clip.xyz / clip.w;
		vec2 huv = previous.xy * vec2(.5, .5 * ySign) + .5;
		bool inside = all(greaterThanEqual(huv, px * .5))
			&& all(lessThanEqual(huv, vec2_splat(1.0) - px * .5))
			&& previous.z >= 0.0 && previous.z <= 1.0;
		if (inside)
		{
			float oldDepth = texture2D(s_historyDepth, huv).r;
			float tolerance = max(2e-6, abs(previous.z - u_temporal.w) * .012);
			if (abs(oldDepth - previous.z) < tolerance)
			{
				history = texture2D(s_historyColor, huv).rgb;
				vec3 low = color, high = color, mean = vec3_splat(0.0), square = vec3_splat(0.0);
				for (int y = -1; y <= 1; y++)
				{
					for (int x = -1; x <= 1; x++)
					{
						vec3 c = texture2D(s_temporalColor, uv + vec2(float(x), float(y)) * px).rgb;
						low = min(low, c);
						high = max(high, c);
						mean += c;
						square += c * c;
					}
				}
				mean /= 9.0;
				vec3 deviation = sqrt(max(square / 9.0 - mean * mean, vec3_splat(0.0)));
				low = max(low, mean - deviation * 1.25);
				high = min(high, mean + deviation * 1.25);
				float change = abs(luma(history) - luma(color));
				history = clamp(history, low, high);
				float motion = length((huv - stableUV) / px);
				weight = mix(.82, .3, clamp(motion / 12.0, 0.0, 1.0));
				weight *= 1.0 - smoothstep(.06, .22, change);
			}
		}
	}
	gl_FragColor = vec4(mix(color, history, weight), 1.0);
}
