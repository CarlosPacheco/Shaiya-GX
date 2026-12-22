#version 450 core
layout(binding=0) uniform sampler2D sceneTexture;
#ifdef GX_VULKAN
layout(push_constant) uniform GlowParams { int mode; int level; } params;
#define composite params.mode
#define glowLevel params.level
layout(location=0) in vec2 vUV;
layout(location=0) out vec4 frag;
#else
uniform int composite;
uniform int glowLevel;
in vec2 vUV;
out vec4 frag;
#endif
void main(){
 if(composite!=0){frag=vec4(texture(sceneTexture,vUV).rgb,1);return;}
 ivec2 p=ivec2(gl_FragCoord.xy),size=textureSize(sceneTexture,0);
 const ivec2 offsets[5]=ivec2[5](ivec2(-1,0),ivec2(1,0),ivec2(0,1),ivec2(0,-1),ivec2(0,0));
 vec3 sum=vec3(0);
 for(int i=0;i<5;i++){
  ivec2 at=p+offsets[i];
  if(any(lessThan(at,ivec2(0)))||any(greaterThanEqual(at,size)))continue;
  vec3 c=texelFetch(sceneTexture,at,0).rgb*255.0;
  float weight=i==4?35.0:44.0;
  if(glowLevel==1)weight=i==4?17.0:22.0;
  // Native SRCALPHA/ONE accumulates into an eight-bit target after each tap.
  sum=clamp(roundEven(sum+c*(weight/255.0)),0.0,255.0);
 }
 frag=vec4(sum/255.0,1);
}
