// Better Skies: a sky painted from a few colours. The palette travels in the
// projector matrix, which the sky does not otherwise use.
float skyHash(vec2 p) {
 vec3 q = fract(vec3(p.xyx)*0.1031);
 q += dot(q, q.yzx + 33.33);
 return fract((q.x + q.y)*q.z);
}
float skyNoise(vec2 p) {
 vec2 i = floor(p), f = fract(p);
 f = f*f*(3.0 - 2.0*f);
 return mix(mix(skyHash(i), skyHash(i+vec2(1,0)), f.x), mix(skyHash(i+vec2(0,1)), skyHash(i+vec2(1,1)), f.x), f.y);
}

vec3 paintedSky(vec3 ray) {
 vec3 dir = normalize(ray);
 vec3 zenith = gx.projector[0].rgb, horizon = gx.projector[1].rgb, glow = gx.projector[2].rgb;
 float stars = gx.projector[0].a, overcast = gx.projector[1].a, time = gx.projector[2].a;
 vec3 sun = gx.projector[3].xyz;
 float disc = gx.projector[3].w; // angular radius of the sun or moon
 float high = clamp(dir.y, 0.0, 1.0);
 vec3 c = mix(horizon, zenith, pow(high, 0.55));
 // Warm air gathers along the horizon on the sun's side.
 float toward = max(dot(dir, sun), 0.0);
 c = mix(c, glow, pow(toward, 6.0)*0.18*(1.0 - high) + pow(toward, 48.0)*0.30);
 if (stars > 0.0 && dir.y > 0.0) {
  vec2 cell = floor(dir.xz/(dir.y + 0.6)*170.0);
  float seed = skyHash(cell);
  float twinkle = 0.7 + 0.3*sin(time*2.0 + seed*80.0);
  c += vec3(step(0.9965, seed))*stars*twinkle*smoothstep(0.02, 0.3, dir.y);
 }
 float body = 1.0 - smoothstep(disc*0.85, disc, length(dir - sun));
 c = mix(c, glow*1.15 + 0.15, body);
 // Two layers of soft cloud on a flat ceiling, lit from the horizon colour.
 if (dir.y > 0.0) {
  vec2 at = dir.xz/(dir.y + 0.16);
  float shape = skyNoise(at*1.3 + time*0.008)*0.55 + skyNoise(at*3.1 - time*0.012)*0.3 + skyNoise(at*7.7 + time*0.02)*0.15;
  float cover = smoothstep(mix(0.52, 0.28, overcast), mix(0.82, 0.62, overcast), shape)*smoothstep(0.0, 0.18, dir.y);
  vec3 bright = mix(horizon, glow, 0.35 + 0.4*toward) + 0.03;
  vec3 shade = mix(zenith, horizon, 0.45);
  c = mix(c, mix(bright, shade, smoothstep(0.55, 0.9, shape)), cover*0.85);
 }
 c = mix(c, vec3(dot(c, vec3(0.299, 0.587, 0.114))*0.85), overcast*0.75);
 // The lowest sky is the fog, so the far land melts into it.
 return mix(fogColor, c, smoothstep(-0.01, 0.14, dir.y));
}
