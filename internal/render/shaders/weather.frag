#version 450 core
// Better Weather: rain and snow drawn over the finished 3D scene, with what
// they leave on it. Surfaces are rebuilt from depth; alpha below one marks
// characters and water, which take no snow or wetness.
// Mode 0 does the work at half resolution: what falls in alpha and what the
// surface carries in rgb. Mode 1 lays that over the scene at full resolution.
layout(binding=0) uniform sampler2D sceneTexture;
layout(binding=1) uniform sampler2D depthTexture; // reversed depth
layout(binding=2) uniform sampler2D layerTexture; // mode 0's result
layout(push_constant) uniform Weather {
 vec4 right;   // w: tangent of half the vertical field of view
 vec4 up;      // w: near plane
 vec4 forward; // w: seconds
 vec4 eye;     // w: 1 rain, 2 snow
 vec4 amount;  // x: falling, y: settled, z: lightning, w: keep the alpha mark
 vec4 haze;    // rgb: fog colour, w: fog end
 vec4 extra;   // x: far plane, y: mode, z: height the fog lies on, w: fog amount
 vec4 sun;     // xyz: towards the sun, w: distance from the eye where fog begins
} w;
layout(location=0) out vec4 frag;

const float TAU = 6.2831853;

float hash(vec2 p) {
 vec3 q = fract(vec3(p.xyx)*0.1031);
 q += dot(q, q.yzx + 33.33);
 return fract((q.x + q.y)*q.z);
}
float noise(vec2 p) {
 vec2 i = floor(p), f = fract(p);
 f = f*f*(3.0 - 2.0*f);
 return mix(mix(hash(i), hash(i+vec2(1,0)), f.x), mix(hash(i+vec2(0,1)), hash(i+vec2(1,1)), f.x), f.y);
}

ivec2 size;

// View-space position of a pixel, y up.
vec3 viewAt(ivec2 p) {
 p = clamp(p, ivec2(0), size-1);
 float d = texelFetch(depthTexture, p, 0).r;
 // Exact for the reversed projection; near/d alone drifts with distance and
 // made what lay on the ground slide as the camera moved.
 float near_ = w.up.w, far_ = w.extra.x;
 float z = d > 0.0 ? near_*far_/(d*(far_ - near_) + near_) : 1.0e5;
 vec2 ndc = (vec2(p)+0.5)/vec2(size)*2.0 - 1.0;
 return vec3(ndc.x*float(size.x)/float(size.y)*w.right.w*z, ndc.y*w.right.w*z, z);
}
vec3 toWorld(vec3 v) { return w.right.xyz*v.x + w.up.xyz*v.y + w.forward.xyz*v.z; }

// Ripples where drops land: one growing ring per cell, each on its own clock.
float ripples(vec2 at, float time) {
 vec2 cell = floor(at);
 float phase = fract(time*1.3 + hash(cell));
 vec2 centre = vec2(hash(cell+17.0), hash(cell+43.0))*0.5 + 0.25;
 float ring = abs(length(at - cell - centre) - phase*0.24);
 return (1.0 - smoothstep(0.01, 0.045, ring))*(1.0 - phase);
}

// One curtain of falling drops or flakes on a cylinder of this radius around
// the camera, so it stays put while the view turns.
float curtain(vec3 dir, float radius, float layer, float pixel, bool snow) {
 float time = w.forward.w;
 float flat_ = max(length(dir.xz), 0.2);
 vec2 at = vec2(atan(dir.x, dir.z)*radius, w.eye.y + dir.y/flat_*radius);
 vec2 cellSize = snow ? vec2(0.55, 0.6) : vec2(0.42, 2.6);
 // A whole number of cells around, so no seam shows behind the camera.
 float columns = floor(TAU*radius/cellSize.x);
 cellSize.x = TAU*radius/columns;
 at.x += snow ? sin(time*0.4 + layer)*0.6 : at.y*0.10; // drift, or wind slant
 at.y += time*(snow ? 1.1 + layer*0.12 : 19.0);
 float column = mod(floor(at.x/cellSize.x), columns);
 at.y += hash(vec2(column, layer))*cellSize.y; // columns never fall in step
 vec2 cell = vec2(column, floor(at.y/cellSize.y));
 vec2 local = vec2(fract(at.x/cellSize.x), fract(at.y/cellSize.y))*cellSize;
 float seed = hash(cell + layer*71.0);
 if (seed > (snow ? 0.7 : 0.55)) return 0.0;
 vec2 spot = vec2(0.2 + 0.6*hash(cell+5.0), 0.25 + 0.5*hash(cell+9.0))*cellSize;
 if (snow) {
  spot.x += sin(time*(0.8 + seed) + seed*40.0)*0.09;
  float r = max(0.018 + seed*0.025, pixel*0.8);
  return 1.0 - smoothstep(r*0.3, r, length(local - spot));
 }
 float halfLength = 0.28 + seed*0.35, halfWidth = max(0.006, pixel*0.55);
 float across = 1.0 - smoothstep(halfWidth*0.3, halfWidth, abs(local.x - spot.x));
 float along = 1.0 - smoothstep(0.3, 1.0, abs(local.y - spot.y)/halfLength);
 return across*along*0.75;
}

// What the surface carries. Snow: r how much it can hold, g drift pattern,
// b fog. Rain: r wetness, g sky mirrored (doubled), b ripples.
vec3 surface(ivec2 p, vec3 v, vec3 dir, float alpha, bool snow) {
 float settled = w.amount.y;
 if (v.z > 180.0 || settled <= 0.0 || alpha < 0.99) return vec3(0.0);
 // The normal from two neighbours, a few pixels away so that grass does not
 // turn into speckle. The nearer one in depth is on the same surface.
 vec3 a = viewAt(p+ivec2(3,0)) - v, b = v - viewAt(p-ivec2(3,0));
 vec3 across = abs(a.z) < abs(b.z) ? a : b;
 a = viewAt(p+ivec2(0,3)) - v; b = v - viewAt(p-ivec2(0,3));
 vec3 down = abs(a.z) < abs(b.z) ? a : b;
 vec3 n = normalize(toWorld(cross(across, down)));
 if (dot(n, dir) > 0.0) n = -n;
 vec3 at = w.eye.xyz + toWorld(v);
 float range_ = 1.0 - smoothstep(110.0, 180.0, v.z);
 if (snow) {
  float patches = noise(at.xz*0.22)*0.62 + noise(at.xz*1.3)*0.38;
  float cover = smoothstep(0.55, 0.9, n.y + (patches - 0.5)*0.4)*range_;
  return vec3(cover, patches, clamp(v.z/max(w.haze.w, 1.0), 0.0, 1.0));
 }
 float flat_ = smoothstep(0.55, 0.9, n.y);
 float wet = settled*range_;
 float puddle = smoothstep(0.60, 0.74, noise(at.xz*0.16));
 float graze = pow(1.0 - clamp(-dir.y, 0.0, 1.0), 4.0);
 float mirror = wet*flat_*(0.02 + 0.30*puddle)*(0.15 + 0.85*graze);
 float ring = 0.0;
 if (w.amount.x > 0.0 && v.z < 32.0)
  ring = ripples(at.xz*1.6, w.forward.w)*flat_*w.amount.x*(1.0 - smoothstep(14.0, 32.0, v.z))*(0.5 + 1.4*puddle);
 return vec3(wet, mirror*2.0, ring);
}

float precipitation(vec3 dir, float distance_, bool snow) {
 if (w.amount.x <= 0.0) return 0.0;
 float pixel = 4.0*w.right.w/float(size.y); // of the half resolution target
 float steep = 1.0 - smoothstep(0.75, 0.95, abs(dir.y));
 const float radii[3] = float[3](3.5, 8.0, 17.0);
 float total = 0.0;
 for (int i = 0; i < 3; i++) {
  if (radii[i]/max(length(dir.xz), 0.2) > distance_) break;
  total += curtain(dir, radii[i], float(i), pixel*radii[i]*0.6, snow)*(1.0 - float(i)*0.2);
 }
 return clamp(total, 0.0, 1.0)*w.amount.x*steep;
}

// Low fog that thins with height, integrated along the view ray in one step,
// with slow drifting banks and light scattered towards the sun.
vec3 volumetricFog(vec3 c, ivec2 p) {
 vec3 v = viewAt(p);
 float distance_ = length(v);
 vec3 dir = normalize(toWorld(v));
 float t = min(distance_, 220.0);
 // Nothing near the player; from there it builds up with distance.
 float reach = max(t - w.sun.w, 0.0);
 const float fall = 7.0;          // height over which it thins to a third
 float rise = dir.y*reach/fall;
 float average = abs(rise) < 0.01 ? 1.0 : (1.0 - exp(-rise))/rise;
 float start = exp(-clamp((w.eye.y + dir.y*w.sun.w - w.extra.z)/fall, -1.0, 8.0));
 // Banks: two readings along the ray, so they shift in depth as one walks.
 vec2 drift = vec2(w.forward.w*0.55, w.forward.w*0.21);
 vec3 near_ = w.eye.xyz + dir*min(t, 24.0), far_ = w.eye.xyz + dir*min(t, 70.0);
 float banks = noise((near_.xz + drift)*0.085)*0.6 + noise((far_.xz - drift*1.7)*0.033)*0.4;
 float depth_ = 0.030*start*reach*average*(0.25 + 1.5*banks)*w.extra.w;
 // Mist lies low: it never veils the sky above the horizon.
 float amount = min(1.0 - exp(-depth_), 0.62)*smoothstep(0.0, 70.0, reach)*(1.0 - smoothstep(0.01, 0.14, dir.y));
 float glow = pow(max(dot(dir, w.sun.xyz), 0.0), 8.0);
 // Mist is mostly grey; a strongly coloured map fog only tints it.
 vec3 haze = mix(w.haze.rgb, vec3(dot(w.haze.rgb, vec3(0.2126, 0.7152, 0.0722))), 0.55);
 vec3 tone = haze*1.14 + 0.05 + vec3(0.20, 0.14, 0.07)*glow;
 return mix(c, tone, amount);
}

void main() {
 size = textureSize(depthTexture, 0);
 bool snow = w.eye.w > 1.5;
 if (w.extra.y < 0.5) {
  if (w.eye.w < 0.5) { // fog alone: nothing falls or settles
   frag = vec4(0.0);
   return;
  }
  ivec2 p = ivec2(gl_FragCoord.xy)*2;
  vec3 v = viewAt(p);
  vec3 dir = normalize(toWorld(v));
  float alpha = texelFetch(sceneTexture, min(p, size-1), 0).a;
  vec3 held = v.z > 9.0e4 ? vec3(0.0) : surface(p, v, dir, alpha, snow);
  frag = vec4(held, precipitation(dir, length(v), snow));
  return;
 }

 ivec2 p = ivec2(gl_FragCoord.xy);
 vec4 scene = texelFetch(sceneTexture, p, 0);
 vec4 layer = texture(layerTexture, gl_FragCoord.xy/vec2(2*textureSize(layerTexture, 0)));
 vec3 c = scene.rgb;
 bool sky = texelFetch(depthTexture, p, 0).r <= 0.0;
 float falling = w.amount.x, settled = w.amount.y;
 float luma = dot(c, vec3(0.2126, 0.7152, 0.0722));

 if (!sky && scene.a > 0.99) {
  if (snow) {
   // Drifts gather in patches and grow; the ground's brighter blades and
   // stones catch snow first, so its texture stays readable.
   float catch_ = layer.g*0.9 + clamp(luma*1.4, 0.0, 1.0)*0.6;
   float cover = layer.r*smoothstep(1.05 - settled*0.75, 1.35 - settled*0.55, catch_);
   vec3 white = vec3(0.50, 0.53, 0.59) + luma*0.7;
   c = mix(c, mix(white, w.haze.rgb, layer.b*0.6), cover*0.76);
  } else {
   c *= 1.0 - 0.28*layer.r;
   c = mix(c, w.haze.rgb*0.8, layer.g*0.5);
   c += layer.b*0.14;
  }
 }

 // Overcast light: a touch less colour, the same in every channel.
 float gloom = snow ? max(falling, settled)*0.5 : falling;
 c = mix(c, vec3(dot(c, vec3(0.2126, 0.7152, 0.0722))), 0.18*gloom);
 c *= 1.0 - (snow ? 0.0 : 0.08)*falling;
 c += w.amount.z*(sky ? 0.55 : 0.28);
 if (w.extra.w > 0.0) c = volumetricFog(c, p);

 vec3 drop = snow ? vec3(0.95, 0.96, 0.98) : vec3(0.74, 0.77, 0.82) + w.amount.z;
 c = mix(c, drop, layer.a*(snow ? 0.9 : 0.6));
 frag = vec4(clamp(c, 0.0, 1.0), w.amount.w > 0.5 ? scene.a : 1.0);
}
