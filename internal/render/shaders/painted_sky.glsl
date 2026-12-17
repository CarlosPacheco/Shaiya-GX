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

// Auroral curtains have a sharp lower edge, taller diffuse tops and fine
// vertical rays. Use a common magnetic arc for the folds and the filaments.
vec3 skyLinear(vec3 c) { return mix(c/12.92, pow((c+0.055)/1.055, vec3(2.4)), step(0.04045, c)); }
vec3 skyGamma(vec3 c) { return mix(c*12.92, 1.055*pow(c, vec3(1.0/2.4))-0.055, step(0.0031308, c)); }

vec3 auroraCurtain(float azimuth, float elevation, float time, float center,
                   float extent, float floorAngle, float phase) {
 center += 0.21*sin(time*0.037+phase);
 float a = atan(sin(azimuth-center), cos(azimuth-center));
 float arc = 1.0 - smoothstep(extent*0.30, extent, abs(a));
 if (arc <= 0.0) return vec3(0.0);
 float flow = a + 0.030*sin(time*0.13+phase);
 float fold = flow + 0.12*sin(flow*4.7+phase+time*0.19)
                   + 0.035*sin(flow*12.0-phase-time*0.27);
 float base = floorAngle + 0.090*sin(fold*3.2+phase)
                        + 0.033*sin(fold*9.0-time*0.26);
 float height = elevation - base;
 float patches = skyNoise(vec2(fold*6.0+phase,time*0.065));
 float streaks = skyNoise(vec2(fold*104.0+phase,time*0.16));
 float rays = 0.40 + 0.60*streaks*streaks;
 float top = mix(0.16, 0.37, patches);
 float green = smoothstep(-0.018, 0.018, height) * exp(-max(height,0.0)/top*3.2);
 float red = smoothstep(0.045, 0.23, height) * exp(-max(height,0.0)/top*3.4);
 float foot = (height+0.010)/0.023;
 float violet = exp(-foot*foot) * smoothstep(0.42,0.84,streaks);
 float colorPhase = gx.dayLift.w;
 vec3 mainColor = mix(vec3(0.037,0.73,0.23), vec3(0.24,0.37,0.61), colorPhase*0.72);
 vec3 emission = mainColor*green*rays
               + vec3(0.34,0.038,0.095)*red
               + vec3(0.16,0.035,0.25)*violet*mix(0.19,0.47,colorPhase);
 float activity = 0.68 + 0.32*sin(time*0.11+phase);
 return emission * arc * activity * mix(0.32,1.0,patches);
}

// Two painted cloud masks scroll at different heights on the sky dome.
vec3 paintedClouds(vec3 sky, vec3 dir, vec3 zenith, vec3 horizon, vec3 glow,
                   float toward, float overcast, float night, float time) {
 if (dir.y <= 0.015) return sky;
 vec2 ground = dir.xz / (dir.y + 0.17);
 vec2 drift = vec2(0.0175, -0.008333333) * time;
 vec4 lower = texture(tex1, ground*0.53 + vec2(0.31,0.49) + drift);
 vec4 upper = texture(terrainLight, ground*0.76 + vec2(0.73,0.18) + vec2(0.009722222, -0.004166667)*time);
 vec3 fill = mix(zenith,horizon,0.53)*mix(0.82,0.54,night) + gx.dayLift.rgb;
 vec3 light = mix(vec3(1.0,0.98,0.95),glow,0.58) * mix(1.0,0.40,night);
 light *= (1.0-0.58*overcast)*mix(0.77,1.19,toward);
 float fade = smoothstep(0.015,0.16,dir.y);
 vec3 highCloud = mix(fill,light,0.44+0.36*upper.r);
 vec3 lowCloud = mix(fill,light,lower.r);
 sky = mix(sky,highCloud,upper.a*fade*mix(0.44,0.60,overcast));
 return mix(sky,lowCloud,lower.a*fade*mix(mix(0.94,0.68,night),1.0,overcast));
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
  float azimuth = atan(dir.x, dir.z), elevation = asin(clamp(dir.y,0.0,1.0));
  vec3 curtains = auroraCurtain(azimuth,elevation,time, 0.06,1.23,0.31,0.3);
  curtains += auroraCurtain(azimuth,elevation,time, -0.36,0.93,0.49,2.2)*0.57;
  curtains += auroraCurtain(azimuth,elevation,time, 1.78,1.09,0.48,1.4)*0.91;
  curtains += auroraCurtain(azimuth,elevation,time, 2.99,1.18,0.35,3.8)*0.76;
  curtains += auroraCurtain(azimuth,elevation,time, -1.69,1.14,0.42,5.2)*0.88;
  float edge = smoothstep(0.04,0.21,elevation) * (1.0-smoothstep(1.25,1.57,elevation));
  vec3 emission = curtains*edge*aurora;
  c = skyGamma(clamp(skyLinear(c)+emission,0.0,1.0));
 }
 float body = 1.0 - smoothstep(disc*0.85, disc, length(dir - sun));
 c = mix(c, glow*1.15 + 0.15, body);
 if (tint.a > 0.5) {
  c = paintedClouds(c,dir,zenith,horizon,glow,toward,overcast,stars,time);
 } else if (dir.y > 0.0) {
  // Flat cloud layers used with the option disabled.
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
