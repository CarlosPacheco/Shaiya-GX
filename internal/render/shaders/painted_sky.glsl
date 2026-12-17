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

// The viewing ray crosses four depths of a wind-driven cloud deck. Near the
// horizon cap the distance between samples to keep the deck continuous.
vec3 volumetricClouds(vec3 sky, vec3 dir, vec3 sun, vec3 zenith, vec3 horizon,
                      vec3 glow, float toward, float overcast, float night, float time) {
 if (dir.y <= 0.035) return sky;
 vec2 ray = dir.xz / (dir.y + 0.14);
 vec2 wind = vec2(0.037,-0.018) * time;
 vec2 p = ray*1.55 + wind;
 float coverage = skyNoise(p*0.68+19.0);
 float threshold = mix(0.48 + night*0.045,0.28,overcast);
 if (coverage < threshold-0.25) return sky;
 p += 0.29*vec2(skyNoise(p*1.60+10.0),skyNoise(p*1.55-21.0));
 vec2 rayStep = ray*(0.59/max(1.0,length(ray)*0.36));
 vec3 fill = mix(zenith,horizon,0.54)*mix(0.77,0.39,night) + gx.dayLift.rgb*0.85;
 vec3 whiteCloud = mix(vec3(1.0,0.98,0.94),glow,0.38 + (1.0-sun.y)*0.25);
 vec3 cloudLight = whiteCloud * mix(0.95,0.28,night) * (1.0-0.56*overcast);
 vec2 lightStep = sun.xz * (0.09 + 0.12*(1.0-sun.y));
 float shaded = skyNoise((p+lightStep)*1.67+3.0);
 vec3 scatter = vec3(0.0);
 float transmittance = 1.0;
 for (int i=0; i<4; i++) {
  float h = (float(i)+0.5)/4.0;
  vec2 at = p + rayStep*(h-0.5);
  float body = skyNoise(at*1.67+3.0);
  float detail = skyNoise(at*5.1+vec2(6.0,3.0)+vec2(0.0,time*0.024));
  float profile = 0.25*abs(h-0.43) + 0.09*h*h;
  float mass = coverage*0.38 + body*0.42 + detail*0.20 - profile;
  float density = smoothstep(threshold,threshold+0.18,mass);
  if (density < 0.008) continue;
  float facing = clamp(0.56+(body-shaded)*1.34 + (detail-0.5)*0.26,0.25,0.96);
  float rim = (1.0-density)*pow(toward,8.0)*0.52;
  vec3 color = fill*(0.88-0.16*density) + cloudLight*(facing*(0.57+0.43*h)+rim);
  float alpha = density * mix(0.67,0.47,dir.y);
  scatter += color * (transmittance*alpha);
  transmittance *= 1.0-alpha;
  if (transmittance < 0.035) break;
 }
 return mix(sky, sky*transmittance+scatter, smoothstep(0.035,0.19,dir.y));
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
  c = volumetricClouds(c,dir,sun,zenith,horizon,glow,toward,overcast,stars,time);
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
