// Rich Terrain: what the flat tiled ground gains, from the art's own textures.

float richLuma(vec3 c) { return dot(c, vec3(0.2126, 0.7152, 0.0722)); }

// One terrain layer; alpha is its blend mask, cut the reference below which the
// layer is thrown away. At most four reads, two of them only near the camera.
vec4 richTerrain(sampler2D tex, vec2 uv, float alpha, float cut, float far) {
 // Derivatives come before any branch, where they are defined.
 vec2 dx = dFdx(uv), dy = dFdy(uv);
 // Most layers cover little ground: the caller discards these unread.
 if (alpha <= cut) return vec4(0.0, 0.0, 0.0, alpha);
 // Ground seen at a shallow angle keeps its detail: the stretched axis is
 // filtered half as much.
 float lx = dot(dx, dx), ly = dot(dy, dy);
 if (lx > ly*4.0) dx *= 0.6; else if (ly > lx*4.0) dy *= 0.6;
 vec3 c = textureGrad(tex, uv, dx, dy).rgb;
 float levels = float(textureQueryLevels(tex));
 if (far > 150.0 || levels < 4.0) return vec4(c, alpha);
 float mean = max(richLuma(textureLod(tex, uv, levels - 1.0).rgb), 0.02);

 // Relief: a texel that is brighter than its neighbour away from the light
 // reads as a bump facing it. Fades out before it turns to noise.
 float bump = 0.0;
 if (far < 40.0) {
  vec2 step_ = vec2(0.7, 0.7)*1.5/vec2(textureSize(tex, 0));
  float slope = richLuma(c) - richLuma(textureGrad(tex, uv + step_, dx, dy).rgb);
  bump = clamp(slope/mean*0.45, -0.22, 0.22)*(1.0 - smoothstep(20.0, 40.0, far));
 }

 // Variation: the same texture, much larger and turned, shades whole patches
 // so the tiling no longer shows across open ground.
 mat2 turn = mat2(0.8, 0.6, -0.6, 0.8);
 float patch_ = richLuma(textureGrad(tex, turn*uv*0.137, turn*dx*0.137, turn*dy*0.137).rgb)/mean;
 c *= (1.0 + bump)*mix(1.0, clamp(patch_, 0.6, 1.5), 0.4*(1.0 - smoothstep(110.0, 150.0, far)));

 // Layers meet along their own relief: the brighter parts of the upper one
 // push through first. Full and empty mask stay as they were.
 if (alpha < 1.0) {
  float height = (richLuma(c)/mean - 1.0)*0.7;
  alpha = smoothstep(0.12, 0.88, clamp(alpha + height*alpha*(1.0 - alpha)*2.0, 0.0, 1.0));
 }
 return vec4(c, alpha);
}
