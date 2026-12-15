// Dynamic Shadows: a depth map seen from the sun. Depth is packed in RGB.
layout(set=0,binding=11) uniform sampler2D sunDepth;
vec4 sunPackDepth(float z) {
 vec3 e = fract(z*vec3(1.0,255.0,65025.0));
 e -= e.yzz*vec3(1.0/255.0,1.0/255.0,0.0);
 return vec4(e,1.0);
}
float sunOccluded(ivec2 t, float z) {
 return dot(texelFetch(sunDepth,t,0).rgb, vec3(1.0,1.0/255.0,1.0/65025.0)) < z ? 1.0 : 0.0;
}
// 1 is lit, 1-strength fully shadowed.
float sunVisibility(vec4 p) {
 if (gx.sunParams.y <= 0.0) return 1.0;
 vec2 uv = p.xy/p.w*0.5+0.5;
 float z = p.z/p.w - gx.sunParams.z;
 if (any(lessThan(uv,vec2(0.0))) || any(greaterThan(uv,vec2(1.0))) || z >= 1.0) return 1.0;
 vec2 size = vec2(textureSize(sunDepth,0));
 vec2 at = uv*size - 0.5;
 ivec2 base = ivec2(floor(at));
 vec2 f = fract(at);
 ivec2 last = ivec2(size)-1;
 // Four gathers bound all sixteen texels by their red (high) byte: a texel's
 // depth lies in [r, r+1/255]. When every one lands on the same side of z the
 // filter result is already known, which covers open ground and solid shade.
 vec2 corner = vec2(base)/size, step = 2.0/size;
 vec4 g0 = textureGather(sunDepth, corner), g1 = textureGather(sunDepth, corner+vec2(step.x,0.0));
 vec4 g2 = textureGather(sunDepth, corner+vec2(0.0,step.y)), g3 = textureGather(sunDepth, corner+step);
 vec4 near = min(min(g0,g1),min(g2,g3)), far = max(max(g0,g1),max(g2,g3));
 if (min(min(near.x,near.y),min(near.z,near.w)) >= z) return 1.0;
 bool solid = max(max(far.x,far.y),max(far.z,far.w)) + 1.0/255.0 < z;
 float occluded = solid ? 9.0 : 0.0;
 // 3x3 bilinear percentage-closer filter.
 if (!solid) for (int y=-1; y<=2; y++) for (int x=-1; x<=2; x++) {
  float w = (x==-1 ? 1.0-f.x : x==2 ? f.x : 1.0) * (y==-1 ? 1.0-f.y : y==2 ? f.y : 1.0);
  occluded += w * sunOccluded(clamp(base+ivec2(x,y), ivec2(0), last), z);
 }
 vec2 edge = smoothstep(vec2(0.0),vec2(0.08),min(uv,1.0-uv));
 return 1.0 - gx.sunParams.y*(occluded/9.0)*edge.x*edge.y;
}
