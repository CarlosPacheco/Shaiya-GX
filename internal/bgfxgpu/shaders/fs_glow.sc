$input v_uv

#include <bgfx_shader.sh>

SAMPLER2D(s_glowScene, 0);
SAMPLER2D(s_glowFiltered, 1);
// Pass, render-target origin, inverse width and inverse height.
uniform vec4 u_glow;
uniform vec4 u_glowWeights;

vec3 roundEvenBytes(vec3 value)
{
	vec3 base = floor(value);
	vec3 fraction = value - base;
	return base + vec3(
		fraction.x == .5 ? mod(base.x, 2.0) : step(.5, fraction.x),
		fraction.y == .5 ? mod(base.y, 2.0) : step(.5, fraction.y),
		fraction.z == .5 ? mod(base.z, 2.0) : step(.5, fraction.z));
}

vec3 tap(vec3 sum, vec2 uv, float weight)
{
	if (any(lessThan(uv, vec2_splat(0.0))) || any(greaterThanEqual(uv, vec2_splat(1.0))))
		return sum;
	return clamp(roundEvenBytes(sum + texture2D(s_glowScene, uv).rgb * weight), 0.0, 255.0);
}

float luma(vec3 c){ return dot(c, vec3(0.299, 0.587, 0.114)); }
// FXAA 3.11 console-quality variant: one pass, five taps plus two/four along the edge.
vec3 fxaa(vec2 uv, vec2 px)
{
	vec3 rgbM = texture2D(s_glowScene, uv).rgb;
	vec3 rgbNW = texture2D(s_glowScene, uv + vec2(-1.0,-1.0)*px).rgb;
	vec3 rgbNE = texture2D(s_glowScene, uv + vec2( 1.0,-1.0)*px).rgb;
	vec3 rgbSW = texture2D(s_glowScene, uv + vec2(-1.0, 1.0)*px).rgb;
	vec3 rgbSE = texture2D(s_glowScene, uv + vec2( 1.0, 1.0)*px).rgb;
	float lM = luma(rgbM), lNW = luma(rgbNW), lNE = luma(rgbNE), lSW = luma(rgbSW), lSE = luma(rgbSE);
	float lMin = min(lM, min(min(lNW, lNE), min(lSW, lSE)));
	float lMax = max(lM, max(max(lNW, lNE), max(lSW, lSE)));
	if (lMax - lMin < max(0.0312, lMax * 0.125)) return rgbM;
	vec2 dir = vec2(-((lNW + lNE) - (lSW + lSE)), (lNW + lSW) - (lNE + lSE));
	float reduce = max((lNW + lNE + lSW + lSE) * 0.03125, 1.0/128.0);
	float rcp = 1.0 / (min(abs(dir.x), abs(dir.y)) + reduce);
	dir = clamp(dir * rcp, vec2_splat(-8.0), vec2_splat(8.0)) * px;
	vec3 a = 0.5 * (texture2D(s_glowScene, uv + dir * (1.0/3.0 - 0.5)).rgb + texture2D(s_glowScene, uv + dir * (2.0/3.0 - 0.5)).rgb);
	vec3 b = a * 0.5 + 0.25 * (texture2D(s_glowScene, uv + dir * -0.5).rgb + texture2D(s_glowScene, uv + dir * 0.5).rgb);
	float lB = luma(b);
	return (lB < lMin || lB > lMax) ? a : b;
}

void main()
{
	vec2 uv = vec2(v_uv.x, mix(v_uv.y, 1.0 - v_uv.y, u_glow.y));
	if (u_glow.x > 3.5)
	{
		gl_FragColor = vec4(fxaa(uv, u_glow.zw), 1.0);
		return;
	}
	vec3 original = texture2D(s_glowScene, uv).rgb;
	if (u_glow.x < .5)
	{
		gl_FragColor = vec4(original, 1.0);
	}
	else if (u_glow.x < 1.5)
	{
		vec3 sum = vec3_splat(0.0);
		sum = tap(sum, uv - vec2(u_glow.z, 0), u_glowWeights.x);
		sum = tap(sum, uv + vec2(u_glow.z, 0), u_glowWeights.x);
		sum = tap(sum, uv + vec2(0, u_glow.w * (2.0 * u_glow.y - 1.0)), u_glowWeights.x);
		sum = tap(sum, uv - vec2(0, u_glow.w * (2.0 * u_glow.y - 1.0)), u_glowWeights.x);
		sum = tap(sum, uv, u_glowWeights.y);
		gl_FragColor = vec4(sum / 255.0, 1.0);
	}
	else if (u_glow.x < 2.5)
	{
		vec3 glow = texture2D(s_glowFiltered, uv).rgb;
		gl_FragColor = vec4(original + glow * glow, 1.0);
	}
	else
	{
		vec3 bytes = floor(pow(original * (255.0 / 256.0), vec3_splat(u_glowWeights.x)) * 255.0 + 10.0);
		gl_FragColor = vec4(clamp(bytes / 255.0, 0.0, 1.0), 1.0);
	}
}
