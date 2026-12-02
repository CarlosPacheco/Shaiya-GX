#version 450

layout(location = 0) flat out int textured;

void main() {
    const vec2 triangle[3] = vec2[](vec2(-1, -1), vec2(3, -1), vec2(-1, 3));
    textured = int(gl_VertexIndex < 3);
    gl_Position = vec4(triangle[gl_VertexIndex % 3], textured != 0 ? 0.25 : 0.75, 1);
}
