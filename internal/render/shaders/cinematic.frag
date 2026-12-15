#version 450 core
// Cinematic View: one pass over the finished 3D scene, before the interface.
layout(binding=0) uniform sampler2D sceneTexture;
layout(binding=1) uniform sampler2D depthTexture; // reversed depth, near/z
layout(push_constant) uniform CinematicParams { float near; } params;
layout(location=0) in vec2 vUV;
layout(location=0) out vec4 frag;

float luma(vec3 c) { return dot(c, vec3(0.2126, 0.7152, 0.0722)); }

void main() {
 ivec2 p = ivec2(gl_FragCoord.xy), size = textureSize(sceneTexture, 0);
 ivec2 last = size - 1;
 vec2 texel = 1.0 / vec2(size);
 vec2 uv = gl_FragCoord.xy * texel;
 vec3 c = texelFetch(sceneTexture, p, 0).rgb;
 float d = texelFetch(depthTexture, p, 0).r;
 float z = d > 0.0 ? params.near / d : 1.0e6;

 // Sharpen against the four neighbours, limited so edges never ring.
 vec3 n0 = texelFetch(sceneTexture, clamp(p+ivec2(1,0), ivec2(0), last), 0).rgb;
 vec3 n1 = texelFetch(sceneTexture, clamp(p-ivec2(1,0), ivec2(0), last), 0).rgb;
 vec3 n2 = texelFetch(sceneTexture, clamp(p+ivec2(0,1), ivec2(0), last), 0).rgb;
 vec3 n3 = texelFetch(sceneTexture, clamp(p-ivec2(0,1), ivec2(0), last), 0).rgb;
 vec3 detail = c - (n0+n1+n2+n3)*0.25;
 c += clamp(detail*0.45, -0.06, 0.06);

 // Contact shading from depth alone. Depth is linear across a flat surface on
 // screen, so a pair of opposite samples averaging nearer than the centre
 // means a crease, a foot on the ground or the base of a plant.
 float occlusion = 0.0;
 if (d > 0.0 && z < 60.0) {
  float radius = clamp(float(size.y)*0.55/z, 3.0, float(size.y)*0.028);
  const vec2 ring[4] = vec2[4](vec2(1.0,0.0), vec2(0.7071,0.7071), vec2(0.0,1.0), vec2(-0.7071,0.7071));
  // A per-pixel turn trades banding for grain the eye does not pick up.
  float turn = fract(52.9829189*fract(dot(gl_FragCoord.xy, vec2(0.06711056, 0.00583715))))*0.785;
  mat2 rotate = mat2(cos(turn), sin(turn), -sin(turn), cos(turn));
  for (int i = 0; i < 8; i++) {
   vec2 offset = rotate*ring[i&3]*radius*(i < 4 ? 0.45 : 1.0);
   float a = texelFetch(depthTexture, clamp(p+ivec2(round(offset)), ivec2(0), last), 0).r;
   float b = texelFetch(depthTexture, clamp(p-ivec2(round(offset)), ivec2(0), last), 0).r;
   // A much nearer neighbour is another object in front, not a crease.
   float jump = max(a, b)/d - 1.0;
   float bend = (a + b)*0.5/d - 1.0;
   occlusion += smoothstep(0.007, 0.04, bend) * (1.0 - smoothstep(0.08, 0.25, jump));
  }
  occlusion = clamp(occlusion/8.0*1.7, 0.0, 1.0) * (1.0 - smoothstep(22.0, 60.0, z));
 }
 // Shade takes the cool of the sky rather than turning grey.
 c *= mix(vec3(1.0), vec3(0.50, 0.53, 0.62), occlusion*(1.0 - smoothstep(0.75, 1.0, luma(c))));

 // Light bleeding off the brightest parts; the same ring gives the local mean.
 vec3 bloom = vec3(0.0), mean = vec3(0.0);
 for (int i = 0; i < 12; i++) {
  float angle = float(i)*2.39996;
  float reach = (float(i)+1.0)/12.0;
  vec3 s = texture(sceneTexture, uv + vec2(cos(angle), sin(angle))*reach*0.022*vec2(float(size.y)/float(size.x), 1.0)).rgb;
  bloom += max(s - 0.8, 0.0)*(1.0 - reach*0.6);
  mean += s;
 }
 // Local contrast models faces, armour and bark that flat lighting leaves even.
 c += clamp((luma(texelFetch(sceneTexture, p, 0).rgb) - luma(mean/12.0))*0.28, -0.07, 0.07);
 c += bloom*0.12*vec3(1.05, 1.0, 0.92);

 // Far ground sinks a little into blue air.
 if (d > 0.0) c = mix(c, vec3(luma(c))*vec3(0.92, 0.99, 1.12), 0.22*smoothstep(45.0, 260.0, z));

 // Filmic grade: soft shoulder, deeper mids, cool shade and warm light.
 vec3 x = max(c, 0.0);
 // The shoulder rolls bright surfaces off instead of clipping them.
 x = mix(x, 0.74 + 0.26*(1.0 - exp(-(x - 0.74)/0.26)), step(0.74, x));
 x = mix(x, x*x*(3.0 - 2.0*x), 0.34);
 float l = luma(x);
 x *= mix(vec3(0.93, 0.99, 1.09), vec3(1.07, 1.01, 0.91), smoothstep(0.15, 0.75, l));
 // Lift dull colours more than vivid ones.
 float spread = max(x.r, max(x.g, x.b)) - min(x.r, min(x.g, x.b));
 x = mix(vec3(luma(x)), x, 1.0 + 0.18*(1.0 - spread));

 vec2 edge = uv - 0.5;
 x *= 1.0 - 0.34*smoothstep(0.22, 0.75, dot(edge*vec2(1.0, 0.82), edge*vec2(1.0, 0.82))*1.8);
 frag = vec4(clamp(x, 0.0, 1.0), 1.0);
}
