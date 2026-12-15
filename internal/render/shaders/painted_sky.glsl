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
 c = mix(c, glow, pow(toward, 6.0)*0.18*(1.0 - high) + pow(toward, 160.0)*0.25);
 if (stars > 0.0 && dir.y > 0.0) {
  // A galaxy: a soft tilted band of glowing gas and dark dust, under a fine
  // dust of stars that gathers along it.
  // The band rings the sky a little above the land, so it shows from any
  // heading at the height the game camera looks.
  float off = dir.y - 0.17 - 0.07*dot(dir.xz, vec2(0.8, 0.6));
  vec2 g = dir.xz*4.0 + off*vec2(9.0, -6.0);
  float cloud = skyNoise(g + 11.0)*0.55 + skyNoise(g*2.7)*0.30 + skyNoise(g*6.5)*0.15;
  float band = exp(-off*off*70.0);
  float rise = smoothstep(0.0, 0.12, dir.y);
  vec3 gas = mix(vec3(0.20, 0.30, 0.62), vec3(0.62, 0.32, 0.62), skyNoise(g*0.8 + 5.0));
  float dust = smoothstep(0.45, 0.75, skyNoise(g*3.6 + 23.0))*exp(-off*off*350.0);
  c += gas*band*(0.25 + 0.75*smoothstep(0.3, 0.8, cloud))*(1.0 - 0.7*dust)*sqrt(stars)*rise*0.60;
  // Round points of about a pixel, most of them faint.
  vec2 at = dir.xz/(dir.y + 0.6)*260.0;
  vec2 cell = floor(at);
  float seed = skyHash(cell);
  if (seed > mix(0.985, 0.955, band)) {
   vec2 centre = 0.25 + 0.5*vec2(skyHash(cell + 7.0), skyHash(cell + 19.0));
   float power = skyHash(cell + 31.0);
   float point = 1.0 - smoothstep(0.0, 0.14 + 0.20*power*power, length(fract(at) - centre));
   float twinkle = 0.8 + 0.2*sin(time*1.5 + seed*900.0);
   c += mix(vec3(0.72, 0.82, 1.0), vec3(1.0, 0.90, 0.80), power)*point*(0.25 + 0.75*power*power)*twinkle*stars*rise;
  }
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
