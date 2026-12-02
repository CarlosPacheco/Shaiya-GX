$input v_uv

#include <bgfx_shader.sh>

SAMPLER2D(s_pickDepth, 0);
uniform vec4 u_pickRegion;
uniform vec4 u_pickFlags;

void main()
{
	vec2 uv = (u_pickRegion.xy + v_uv * 9.0) * u_pickRegion.zw;
	uv.y = mix(uv.y, 1.0 - uv.y, u_pickFlags.x);
	float depth = texture2D(s_pickDepth, uv).r;
	depth = mix(depth, 1.0 - depth, u_pickFlags.y);

	// Pack forward depth into an ordinary linear RGBA8 transfer texture.
	float bits = floor(clamp(depth, 0.0, 1.0) * 16777214.0 + 0.5);
	float high = floor(bits / 65536.0);
	float mid = floor((bits - high * 65536.0) / 256.0);
	float low = bits - high * 65536.0 - mid * 256.0;
	gl_FragColor = vec4(high / 255.0, mid / 255.0, low / 255.0, 1.0);
}
