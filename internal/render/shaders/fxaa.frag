#version 450 core
layout(binding=0) uniform sampler2D sceneTexture;
#ifdef GX_VULKAN
layout(location=0) in vec2 vUV;
layout(location=0) out vec4 frag;
#else
in vec2 vUV;
out vec4 frag;
#endif
float luma(vec3 c){
#ifdef GX_VULKAN
 // Match the reference driver's multiply-add order at edge thresholds.
 return fma(c.b, 0.114, fma(c.g, 0.587, c.r * 0.299));
#else
 return dot(c, vec3(0.299, 0.587, 0.114));
#endif
}
// FXAA 3.11 console-quality variant: one pass, five taps plus two/four along the edge.
void main(){
 vec2 px = 1.0 / vec2(textureSize(sceneTexture, 0));
 vec3 rgbM = texture(sceneTexture, vUV).rgb;
 vec3 rgbNW = texture(sceneTexture, vUV + vec2(-1.0,-1.0)*px).rgb;
 vec3 rgbNE = texture(sceneTexture, vUV + vec2( 1.0,-1.0)*px).rgb;
 vec3 rgbSW = texture(sceneTexture, vUV + vec2(-1.0, 1.0)*px).rgb;
 vec3 rgbSE = texture(sceneTexture, vUV + vec2( 1.0, 1.0)*px).rgb;
 float lM = luma(rgbM), lNW = luma(rgbNW), lNE = luma(rgbNE), lSW = luma(rgbSW), lSE = luma(rgbSE);
 float lMin = min(lM, min(min(lNW, lNE), min(lSW, lSE)));
 float lMax = max(lM, max(max(lNW, lNE), max(lSW, lSE)));
 if (lMax - lMin < max(0.0312, lMax * 0.125)) { frag = vec4(rgbM, 1.0); return; }
 vec2 dir = vec2(-((lNW + lNE) - (lSW + lSE)), (lNW + lSW) - (lNE + lSE));
 float reduce = max((lNW + lNE + lSW + lSE) * 0.03125, 1.0/128.0);
 float rcp = 1.0 / (min(abs(dir.x), abs(dir.y)) + reduce);
 dir = clamp(dir * rcp, vec2(-8.0), vec2(8.0)) * px;
#ifdef GX_VULKAN
 // Match the reference's float32 division before subtracting the center offset.
 const float leftTap = -0.166666657;
 const float rightTap = 0.166666687;
#else
 const float leftTap = 1.0/3.0 - 0.5;
 const float rightTap = 2.0/3.0 - 0.5;
#endif
 vec3 a = 0.5 * (texture(sceneTexture, vUV + dir * leftTap).rgb + texture(sceneTexture, vUV + dir * rightTap).rgb);
 vec3 b = a * 0.5 + 0.25 * (texture(sceneTexture, vUV + dir * -0.5).rgb + texture(sceneTexture, vUV + dir * 0.5).rgb);
 float lB = luma(b);
 frag = vec4((lB < lMin || lB > lMax) ? a : b, 1.0);
}
