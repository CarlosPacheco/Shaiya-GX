#version 450 core
// Night Illumination: the light that map effects and enchantments throw on what
// is around them. Mode 0 draws one light, inside its own screen rectangle, into
// a half resolution buffer; mode 1 lays that buffer over the scene. Both rely on
// the screen pass blend (source times source colour, plus the target).
layout(binding=0) uniform sampler2D sceneTexture;
layout(binding=1) uniform sampler2D depthTexture; // reversed depth
layout(binding=2) uniform sampler2D lightTexture; // mode 0's result
layout(push_constant) uniform Light {
 vec4 right;   // xyz: camera basis, w: tan(fovx/2)
 vec4 up;      // xyz, w: tan(fovy/2)
 vec4 forward; // xyz, w: near plane
 vec4 eye;     // xyz, w: far plane
 vec4 at;      // xyz: the light, w: its reach
 vec4 color;   // rgb, w: mode
} l;
layout(location=0) out vec4 frag;

void main() {
 if (l.color.w > 0.5) {
  ivec2 p = ivec2(gl_FragCoord.xy);
  vec4 at_ = texelFetch(sceneTexture, p, 0);
  vec3 scene = at_.rgb;
  vec3 light = texture(lightTexture, gl_FragCoord.xy/vec2(2*textureSize(lightTexture, 0))).rgb;
  // Surfaces take the light in their own colour, with a faint haze in the air.
  vec3 add = light*(scene*1.7 + 0.07)*(1.0 - clamp(scene, 0.0, 1.0)*0.5);
  if (at_.a < 0.99) add *= 0.25; // characters keep their own colours
  frag = vec4(sqrt(add), 1.0);
  return;
 }
 ivec2 size = textureSize(depthTexture, 0);
 ivec2 p = min(ivec2(gl_FragCoord.xy)*2, size-1);
 float d = texelFetch(depthTexture, p, 0).r;
 if (d <= 0.0) discard;
 float near_ = l.forward.w, far_ = l.eye.w;
 float z = near_*far_/(d*(far_ - near_) + near_);
 vec2 ndc = (vec2(p) + 0.5)/vec2(size)*2.0 - 1.0;
 vec3 at = l.eye.xyz + l.right.xyz*(ndc.x*l.right.w*z) + l.up.xyz*(ndc.y*l.up.w*z) + l.forward.xyz*z;
 vec3 gap = at - l.at.xyz;
 float near2 = dot(gap, gap)/(l.at.w*l.at.w);
 if (near2 >= 1.0) discard;
 float fall = (1.0 - near2)*(1.0 - near2);
 frag = vec4(sqrt(l.color.rgb*fall), 1.0);
}
