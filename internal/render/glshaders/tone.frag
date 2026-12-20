#version 450 core
layout(binding=0) uniform sampler2D sceneTexture;
#ifdef GX_VULKAN
layout(push_constant) uniform ToneParams { float power; int flip; int copyOnly; } params;
#define exponent params.power
layout(location=0) in vec2 vUV;
layout(location=0) out vec4 frag;
#else
uniform float exponent;
in vec2 vUV;
out vec4 frag;
#endif
void main(){
 vec2 uv=vUV;
 #ifdef GX_VULKAN
 if(params.flip!=0)uv.y=1.0-uv.y;
 #endif
 vec3 c=texture(sceneTexture,uv).rgb;
 #ifdef GX_VULKAN
 if(params.copyOnly!=0){frag=vec4(c,1.0);return;}
 #endif
 c=clamp(floor(pow(c*(255.0/256.0),vec3(exponent))*255.0+10.0),0.0,255.0)/255.0;
 frag=vec4(c,1.0); }
