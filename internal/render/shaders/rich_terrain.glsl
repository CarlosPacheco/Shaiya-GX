// Rich Terrain: what the flat tiled ground gains, from the art's own textures.

float richLuma(vec3 c) { return dot(c, vec3(0.2126, 0.7152, 0.0722)); }

// Ground seen at a shallow angle keeps its detail: several narrow samples along
// the stretched axis instead of one blurred by the longer side.
vec3 richSample(sampler2D tex, vec2 uv, vec2 dx, vec2 dy) {
 vec2 size = vec2(textureSize(tex, 0));
 float lx = length(dx*size), ly = length(dy*size);
 vec2 major = lx > ly ? dx : dy;
 float ratio = max(lx, ly)/max(min(lx, ly), 0.001);
 if (ratio < 1.5) return textureGrad(tex, uv, dx, dy).rgb;
 float taps = min(ceil(ratio), 4.0);
 float shrink = max(min(ratio, 4.0), 1.0);
 vec2 gx_ = dx/shrink, gy_ = dy/shrink;
 vec3 sum = vec3(0.0);
 for (float i = 0.0; i < taps; i++) sum += textureGrad(tex, uv + major*((i + 0.5)/taps - 0.5), gx_, gy_).rgb;
 return sum/taps;
}

// One terrain layer; alpha is its blend mask.
vec4 richTerrain(sampler2D tex, vec2 uv, float alpha, float far) {
 vec2 dx = dFdx(uv), dy = dFdy(uv);
 vec3 c = richSample(tex, uv, dx, dy);
 float levels = float(textureQueryLevels(tex));
 if (levels < 4.0) return vec4(c, alpha);
 float mean = max(richLuma(textureLod(tex, uv, levels - 1.0).rgb), 0.02);

 // Relief: a texel that is brighter than its neighbour away from the light
 // reads as a bump facing it. Fades out before it turns to noise.
 float near = 1.0 - smoothstep(20.0, 60.0, far);
 if (near > 0.0) {
  vec2 step_ = vec2(0.7, 0.7)*1.5/vec2(textureSize(tex, 0));
  float slope = richLuma(textureGrad(tex, uv, dx, dy).rgb) - richLuma(textureGrad(tex, uv + step_, dx, dy).rgb);
  c *= 1.0 + clamp(slope/mean*0.45, -0.22, 0.22)*near;
 }

 // Variation: the same texture, much larger and turned, shades whole patches
 // so the tiling no longer shows across open ground.
 mat2 turn = mat2(0.8, 0.6, -0.6, 0.8);
 vec2 wide = turn*uv*0.137;
 float patch_ = richLuma(textureGrad(tex, wide, turn*dx*0.137, turn*dy*0.137).rgb)/mean;
 c *= mix(1.0, clamp(patch_, 0.6, 1.5), 0.4);

 // Layers meet along their own relief: the brighter parts of the upper one
 // push through first. Full and empty mask stay as they were.
 if (alpha > 0.0 && alpha < 1.0) {
  float height = (richLuma(c)/mean - 1.0)*0.7;
  float edge = clamp(alpha + height*alpha*(1.0 - alpha)*2.0, 0.0, 1.0);
  alpha = smoothstep(0.12, 0.88, edge);
 }
 return vec4(c, alpha);
}

// Baked light read through a cubic filter, so its shadows are not blocky.
vec3 richLight(sampler2D tex, vec2 uv) {
 vec2 size = vec2(textureSize(tex, 0));
 vec2 at = uv*size - 0.5, f = fract(at), base = floor(at);
 vec2 f2 = f*f, f3 = f2*f;
 vec2 w0 = (1.0 - 3.0*f + 3.0*f2 - f3)/6.0, w1 = (4.0 - 6.0*f2 + 3.0*f3)/6.0;
 vec2 w3 = f3/6.0, w2 = 1.0 - w0 - w1 - w3;
 vec2 g0 = w0 + w1, g1 = w2 + w3;
 vec2 h0 = (base - 0.5 + w1/g0)/size, h1 = (base + 1.5 + w3/g1)/size;
 return textureLod(tex, vec2(h0.x, h0.y), 0.0).rgb*g0.x*g0.y
      + textureLod(tex, vec2(h1.x, h0.y), 0.0).rgb*g1.x*g0.y
      + textureLod(tex, vec2(h0.x, h1.y), 0.0).rgb*g0.x*g1.y
      + textureLod(tex, vec2(h1.x, h1.y), 0.0).rgb*g1.x*g1.y;
}
