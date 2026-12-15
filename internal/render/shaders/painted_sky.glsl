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

// Aurora: curtains of green and violet light, from Phoenix's night sky.
vec3 skyLinear(vec3 c) { return mix(c/12.92, pow((c+0.055)/1.055, vec3(2.4)), step(0.04045, c)); }
vec3 skyGamma(vec3 c) { return mix(c*12.92, 1.055*pow(c, vec3(1.0/2.4))-0.055, step(0.0031308, c)); }
float auroraWave(float a, float t) {
 return sin(a*3.0+t*0.7)*0.50 + sin(a*7.0-t*1.1)*0.28 + sin(a*13.0+t*1.7)*0.14 + sin(a*23.0-t*2.3)*0.08;
}
vec3 auroraCurtain(float azimuth, float up, float t, float phase, float height, float spread, float rayFreq) {
 float wave = auroraWave(azimuth+phase, t+phase);
 float offset = (up-(height+wave*0.11))/spread;
 float band = offset < 0.0 ? exp(-offset*offset*5.0) : exp(-offset*offset*0.8);
 float rays = sin(azimuth*rayFreq+wave*4.0+t*0.9)*0.62 + sin(azimuth*rayFreq*2.37-t*1.3+phase)*0.38;
 rays = max(rays, 0.0); rays *= rays;
 vec3 hue = mix(skyLinear(vec3(0.10,0.85,0.45)), skyLinear(vec3(0.35,0.25,0.85)), clamp(offset*0.5+0.5,0.0,1.0));
 return hue*band*(1.0-0.42+0.42*rays);
}
vec3 auroraBand(float azimuth, float up, float t, float phase, float dir, float extent, float height, float gain) {
 float delta = azimuth-dir; delta = atan(sin(delta), cos(delta));
 float arc = smoothstep(extent, extent*0.25, abs(delta));
 arc *= 0.30+0.70*(0.5+0.5*sin(delta*2.3+t*0.35+phase));
 vec3 curtain = auroraCurtain(azimuth,up,t,phase,height,0.30,9.0);
 curtain += auroraCurtain(azimuth,up,t,phase+2.1,height+0.07,0.21,14.4)*0.45;
 return curtain*arc*gain;
}

vec3 paintedSky(vec3 ray) {
 vec3 dir = normalize(ray);
 vec3 zenith = gx.projector[0].rgb, horizon = gx.projector[1].rgb, glow = gx.projector[2].rgb;
 float stars = gx.projector[0].a, overcast = gx.projector[1].a, time = gx.projector[2].a;
 vec3 sun = gx.projector[3].xyz;
 float aurora = max(stars - 1.0, 0.0); // the stars channel carries it above one
 stars = min(stars, 1.0);
 float disc = gx.projector[3].w; // angular radius of the sun or moon
 float high = clamp(dir.y, 0.0, 1.0);
 vec3 c = mix(horizon, zenith, pow(high, 0.55));
 // Warm air gathers along the horizon on the sun's side.
 float toward = max(dot(dir, sun), 0.0);
 c = mix(c, glow, pow(toward, 6.0)*0.18*(1.0 - high) + pow(toward, 160.0)*0.25);
 if (stars > 0.0 && dir.y > 0.0) {
  // Stars alone: round points of about a pixel, most of them faint.
  float rise = smoothstep(0.0, 0.12, dir.y);
  vec2 at = dir.xz/(dir.y + 0.6)*230.0;
  vec2 cell = floor(at);
  float seed = skyHash(cell);
  if (seed > 0.975) {
   vec2 centre = 0.25 + 0.5*vec2(skyHash(cell + 7.0), skyHash(cell + 19.0));
   float power = skyHash(cell + 31.0);
   float point = 1.0 - smoothstep(0.0, 0.14 + 0.20*power*power, length(fract(at) - centre));
   float twinkle = 0.8 + 0.2*sin(time*1.5 + seed*900.0);
   c += mix(vec3(0.72, 0.82, 1.0), vec3(1.0, 0.90, 0.80), power)*point*(0.30 + 0.70*power*power)*twinkle*stars*rise;
  }
 }
 if (aurora > 0.0 && dir.y > 0.0) {
  float azimuth = atan(dir.x, dir.z), at = time*0.06*6.28318530718;
  vec3 curtains = auroraBand(azimuth,dir.y,at,0.0, 0.0,0.9,0.30,1.0);
  curtains += auroraBand(azimuth,dir.y,at,1.7, 2.1,0.7,0.38,0.6);
  curtains += auroraBand(azimuth,dir.y,at,3.4, -1.9,0.6,0.24,0.4);
  c += skyGamma(clamp(curtains*smoothstep(0.05,0.28,dir.y)*aurora, 0.0, 1.0));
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
