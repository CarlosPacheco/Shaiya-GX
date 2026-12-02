uniform vec4 u_gxFogColor;
uniform vec4 u_gxFogRange; // near, far, above-water clipping, unused

vec4 gx_applyFog(vec4 color, float depth)
{
	float nearFog = u_gxFogRange.x;
	float farFog = u_gxFogRange.y;
	if (farFog > nearFog)
	{
		float visibility = clamp((farFog - depth) / (farFog - nearFog), 0.0, 1.0);
		color.rgb = mix(u_gxFogColor.xyz, color.rgb, visibility);
	}
	return color;
}
