#version 450 core
#ifdef GX_VULKAN
layout(location=0) out vec2 vUV;
#define gl_VertexID gl_VertexIndex
#else
out vec2 vUV;
#endif
void main(){
 vec2 p=vec2((gl_VertexID<<1)&2,gl_VertexID&2);
 vUV=p;gl_Position=vec4(p*2.0-1.0,0.5,1.0);
}
