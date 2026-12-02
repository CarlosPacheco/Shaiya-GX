#version 450

layout(set = 0, binding = 0) uniform sampler2D image;
layout(location = 0) flat in int textured;
layout(location = 0) out vec4 color;

void main() {
    vec2 uv = gl_FragCoord.xy / vec2(8.0);
    color = textured != 0 ? texture(image, uv) : vec4(1, 0, 1, 1);
}
