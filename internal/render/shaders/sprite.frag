#version 450 core
#ifdef GX_VULKAN
layout(push_constant, std430) uniform SpriteParameters {
    vec2 size;
    float scale;
    int maskMode;
    vec4 clipCircle;
    int grayMode;
    int reverseZ;
} params;
#define screen params.size
#define pixelScale params.scale
#define masked params.maskMode
#define circle params.clipCircle.xyz
#define grayscale params.grayMode
#define reversedDepth params.reverseZ
#endif
layout(binding=0) uniform sampler2D tex;
layout(binding=1) uniform sampler2D mask;
layout(binding=2) uniform sampler2D worldDepth;
#ifndef GX_VULKAN
uniform int masked;
uniform int grayscale;
uniform int reversedDepth;
uniform vec2 screen;
uniform float pixelScale; // framebuffer pixels per UI unit (below 1 on small windows)
uniform vec3 circle; // UI-unit centre and radius; zero radius disables clipping
#endif
layout(location=0) in vec2 vUV;
layout(location=1) in vec4 vColor;
layout(location=2) flat in vec2 vLabelState;
layout(location=0) out vec4 frag;
void main() {
	// Phoenix classic_overlay.gdshader, adapted from reverse Z to GL ZERO_TO_ONE.
	if (vLabelState.x >= 0.0) {
 float sampledDepth = texelFetch(worldDepth, ivec2(gl_FragCoord.xy), 0).r;
 if (reversedDepth != 0) sampledDepth = 1.0 - sampledDepth;
 if (sampledDepth + 0.000001 < vLabelState.x) discard;
 }
	vec2 uv = masked != 0 ? vec2(vUV.x, 1.0 - vUV.y) : vUV;
	if (vLabelState.y != 0.0) {
		frag = vColor;
	} else if (masked != 0) {
		// Phoenix shaders/retail_portrait.gdshader: integrate the pixel
		// footprint when reducing the 384px snapshot to the HUD rectangle.
		vec2 dx = dFdx(uv), dy = dFdy(uv);
		vec4 face = vec4(0.0);
		for (int y = 0; y < 4; y++) {
			for (int x = 0; x < 4; x++) {
				vec2 offset = (vec2(x,y) + 0.5) / 4.0 - 0.5;
				face += texture(tex, clamp(uv + offset.x*dx + offset.y*dy, vec2(0.0), vec2(1.0)));
			}
		}
		frag = face * (1.0/16.0) * vColor;
		if (masked == 1) frag.a *= texture(mask, vUV).a;
 else frag.a *= 1.0-smoothstep(0.88,0.96,length((vUV-vec2(0.5))*2.0));
	} else {
		frag = texture(tex, uv) * vColor;
	}
 if (grayscale != 0) {
  float gray = dot(frag.rgb, vec3(0.299,0.587,0.114));
  frag.rgb = vec3(gray);
 }
 if (circle.z > 0.0) {
		// gl_FragCoord is in framebuffer pixels while sprites, screen and circle
		// are in UI units: convert before comparing.
		float k = pixelScale > 0.0 ? pixelScale : 1.0;
		vec2 unit = vec2(gl_FragCoord.x, screen.y * k - gl_FragCoord.y) / k;
		float radius = length(unit - circle.xy);
		frag.a *= 1.0 - smoothstep(circle.z - 1.0, circle.z, radius);
	}
}
