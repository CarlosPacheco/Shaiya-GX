#version 450 core
// Cinematic View, over the finished 3D scene and before the interface.
// Mode 0 writes ambient occlusion from depth; mode 1 smooths it and lays it on
// the scene, whose colours are otherwise left as the art has them.
layout(binding=0) uniform sampler2D sceneTexture;
layout(binding=1) uniform sampler2D depthTexture; // reversed depth, near/z
layout(binding=2) uniform sampler2D occlusionTexture;
layout(push_constant) uniform CinematicParams { float near; float tanHalf; int mode; } params;
layout(location=0) out vec4 frag;

ivec2 size, last;

float depthAt(ivec2 p) { return texelFetch(depthTexture, clamp(p, ivec2(0), last), 0).r; }

// View-space position of a pixel.
vec3 position(ivec2 p, float d) {
 float z = params.near / max(d, 1.0e-7);
 vec2 ndc = (vec2(p)+0.5)/vec2(size)*2.0 - 1.0;
 return vec3(ndc*vec2(float(size.x)/float(size.y), 1.0)*params.tanHalf*z, z);
}

// Of the two neighbours along an axis, the one on the same surface.
vec3 tangent(ivec2 p, vec3 centre, ivec2 axis) {
 vec3 a = position(p+axis, depthAt(p+axis)) - centre;
 vec3 b = centre - position(p-axis, depthAt(p-axis));
 return abs(a.z) < abs(b.z) ? a : b;
}

float occlusion(ivec2 p) {
 float d = depthAt(p);
 if (d <= 0.0) return 0.0;
 vec3 centre = position(p, d);
 if (centre.z > 120.0) return 0.0;
 vec3 n = normalize(cross(tangent(p, centre, ivec2(1,0)), tangent(p, centre, ivec2(0,1))));
 if (dot(n, centre) > 0.0) n = -n;
 // About one world unit around the pixel, a quarter of a character's height.
 const float reach = 1.5;
 float radius = clamp(reach/(centre.z*params.tanHalf)*float(size.y)*0.5, 4.0, float(size.y)*0.12);
 // A 4x4 pattern of turns, which the smoothing pass averages away exactly.
 int cell = (p.x&3) + (p.y&3)*4;
 float turn = float((cell*7)&15)/16.0*6.28318;
 float sum = 0.0;
 for (int i = 0; i < 12; i++) {
  float t = (float(i) + 0.5)/12.0;
  float angle = turn + float(i)*2.39996;
  ivec2 q = p + ivec2(round(vec2(cos(angle), sin(angle))*radius*t));
  float sd = depthAt(q);
  if (sd <= 0.0) continue;
  vec3 v = position(q, sd) - centre;
  float len = length(v);
  // The bias keeps flat and gently curved ground clean.
  float rise = dot(v, n)/max(len, 0.001) - 0.12 - centre.z*0.0015;
  sum += max(rise, 0.0) * (1.0 - smoothstep(reach*0.7, reach*1.8, len));
 }
 return clamp(sum/12.0*4.2, 0.0, 1.0) * (1.0 - smoothstep(60.0, 120.0, centre.z));
}

void main() {
 size = textureSize(depthTexture, 0);
 last = size - 1;
 ivec2 p = ivec2(gl_FragCoord.xy);
 if (params.mode == 0) { frag = vec4(occlusion(p), 0.0, 0.0, 1.0); return; }

 // Average the pattern, keeping to pixels at a similar distance.
 float d = depthAt(p), sum = 0.0, weight = 0.0;
 for (int y = -2; y < 2; y++) for (int x = -2; x < 2; x++) {
  ivec2 q = clamp(p+ivec2(x,y), ivec2(0), last);
  float w = max(0.0, 1.0 - abs(depthAt(q) - d)/max(d*0.05, 1.0e-6));
  sum += texelFetch(occlusionTexture, q, 0).r*w;
  weight += w;
 }
 float shade = weight > 0.0 ? sum/weight : 0.0;

 vec3 c = texelFetch(sceneTexture, p, 0).rgb;
 // Definition: a soft sharpen, limited so edges never ring.
 vec3 around = (texelFetch(sceneTexture, clamp(p+ivec2(1,0), ivec2(0), last), 0).rgb
              + texelFetch(sceneTexture, clamp(p-ivec2(1,0), ivec2(0), last), 0).rgb
              + texelFetch(sceneTexture, clamp(p+ivec2(0,1), ivec2(0), last), 0).rgb
              + texelFetch(sceneTexture, clamp(p-ivec2(0,1), ivec2(0), last), 0).rgb)*0.25;
 c += clamp((c - around)*0.3, -0.04, 0.04);
 // A little depth of tone, the same for the three channels.
 float l = dot(c, vec3(0.2126, 0.7152, 0.0722));
 c += (l*l*(3.0 - 2.0*l) - l)*0.08;
 // Lit surfaces hide their occlusion, as they would.
 c *= 1.0 - shade*0.7*(1.0 - 0.6*smoothstep(0.6, 1.0, l));
 frag = vec4(clamp(c, 0.0, 1.0), 1.0);
}
