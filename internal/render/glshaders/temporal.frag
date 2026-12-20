#version 450 core
layout(binding=0) uniform sampler2D currentColor;
layout(binding=1) uniform sampler2D currentDepth;
layout(binding=2) uniform sampler2D previousColor;
layout(binding=3) uniform sampler2D previousDepth;
#ifdef GX_VULKAN
layout(push_constant) uniform TemporalState {
 mat4 reprojection;
 vec2 jitter;
 int historyValid;
 float depthAtInfinity;
};
layout(location=0) in vec2 vUV;
layout(location=0) out vec4 frag;
#else
uniform mat4 reprojection;
uniform vec2 jitter;
uniform int historyValid;
uniform float depthAtInfinity;
in vec2 vUV;
out vec4 frag;
#endif
float luma(vec3 c){return dot(c,vec3(.299,.587,.114));}
void main(){
 vec2 px=1.0/vec2(textureSize(currentColor,0));
 vec2 uv=clamp(vUV+jitter*.5,px*.5,vec2(1)-px*.5);
 float depth=texture(currentDepth,uv).r;
 vec3 color=texture(currentColor,uv).rgb;
 gl_FragDepth=depth;
 vec4 clip=reprojection*vec4(uv*2.0-1.0,depth,1);
 float weight=0;
 vec3 history=color;
 if(historyValid!=0 && clip.w>0){
  vec3 previous=clip.xyz/clip.w;
  vec2 huv=previous.xy*.5+.5;
  bool inside=all(greaterThanEqual(huv,px*.5))&&all(lessThanEqual(huv,vec2(1)-px*.5))&&previous.z>=0&&previous.z<=1;
  if(inside){
   float oldDepth=texture(previousDepth,huv).r;
   float tolerance=max(2e-6,abs(previous.z-depthAtInfinity)*.012);
   if(abs(oldDepth-previous.z)<tolerance){
    history=texture(previousColor,huv).rgb;
    vec3 low=color,high=color,mean=vec3(0),square=vec3(0);
    for(int y=-1;y<=1;y++)for(int x=-1;x<=1;x++){
     vec3 c=texture(currentColor,uv+vec2(x,y)*px).rgb;
     low=min(low,c);high=max(high,c);mean+=c;square+=c*c;
    }
    mean/=9.;vec3 deviation=sqrt(max(square/9.-mean*mean,vec3(0)));
    low=max(low,mean-deviation*1.25);high=min(high,mean+deviation*1.25);
    float change=abs(luma(history)-luma(color));
    history=clamp(history,low,high);
    float motion=length((huv-vUV)/px);
    weight=mix(.82,.3,clamp(motion/12.,0.,1.));
#ifdef GX_VULKAN
    // Keep the reference history weight's fused attenuation.
    weight=fma(-smoothstep(.06,.22,change),weight,weight);
#else
    weight*=1.-smoothstep(.06,.22,change);
#endif
   }
  }
 }
 frag=vec4(mix(color,history,weight),1);
}
