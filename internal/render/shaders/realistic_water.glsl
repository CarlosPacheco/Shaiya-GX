// Realistic Water: depth-coloured, rippled water lit from GX's sun.

// toEye points from the surface to the eye, in world space. body is the map's
// average water colour and pattern the coordinates of its authored texture.
vec4 realisticWater(vec2 spot, vec3 toEye, float depth, vec3 body, vec2 pattern, float clock, vec2 screen, float sunLit) {
 const float speed = 0.04;
 vec2 uvA = spot*0.047 + vec2(1.0,0.35)*clock*speed;
 vec2 uvB = spot*0.081 + vec2(-0.6,0.8)*clock*speed*0.8;
 vec2 ripple = texture(waterNormalA, uvA).xy + texture(waterNormalB, uvB).xy - 1.0;
 float dist = length(toEye);
 vec3 v = toEye/max(dist, 0.001);
 // Ripples smaller than a pixel only sparkle: calm the surface far away.
 float near = 1.0/(1.0 + dist/70.0);
 // The first metre has no reflection or highlights of its own, so the coast
 // never turns white.
 float shore = smoothstep(0.0, 1.0, depth);
 // A finer, faster chop over the broad ripples.
 vec2 chop = texture(waterNormalA, spot*0.19 + vec2(-0.4,-1.0)*clock*speed*1.7).xy - 0.5;
 // Three crossing swells, their slope worked out here: the surface stays one
 // flat quad. The ripples bend their phase so the crests never run straight.
 vec2 slope = vec2(0.0);
 float crest = 0.0;
 vec2 bent = spot + ripple*2.2;
 const vec4 swell[3] = vec4[3](vec4(0.86,0.51,0.62,1.25), vec4(-0.34,0.94,0.93,1.6), vec4(0.99,-0.12,1.57,2.3));
 const float height[3] = float[3](0.5, 0.32, 0.18);
 for (int i = 0; i < 3; i++) {
  float phase = dot(bent, swell[i].xy)*swell[i].z + clock*swell[i].w;
  // Sharper tops than a plain sine.
  float top = exp(sin(phase) - 1.0);
  crest += top*height[i];
  slope += swell[i].xy*(top*cos(phase)*height[i]);
 }
 float open = smoothstep(0.1, 1.6, depth);
 float relief = mix(0.14, 0.4, near);
 vec2 lean = ripple*relief + chop*0.3*near - slope*0.62*open*(0.45+0.55*near);
 vec3 n = normalize(vec3(lean.x, 1.0, lean.y));
 float fade = 1.0 - exp(-max(depth, 0.0)/2.2);
 // A pale authored texture must not turn the water milky.
 body *= min(1.0, 0.34/max(dot(body, vec3(0.3,0.59,0.11)), 0.001));
 float fresnel = pow(1.0-clamp(dot(v,n),0.0,1.0), 4.0);

 // The map keeps its own hue: clearer and greener over the bed, denser below.
 vec3 shallow = mix(body, vec3(0.10,0.33,0.32), 0.5);
 vec3 deep = mix(body, vec3(0.02,0.09,0.15), 0.65);
 vec3 albedo = mix(shallow, deep, fade);
 // The authored pattern, drifting with the ripples, as soft surface movement.
 vec3 drawn = texture(tex0, pattern + ripple*0.12).rgb*tint.rgb;
 albedo += clamp(drawn - body, -0.2, 0.2)*0.35*near*shore;
 albedo += vec3(0.5,0.68,0.75)*clamp(dot(ripple, vec2(0.8,-0.6)), -0.5, 0.5)*0.07*near*shore;
 // Light through the thin tops of the swells, shade in the troughs.
 albedo += vec3(0.09,0.27,0.24)*(crest-0.42)*open*(0.4+0.6*near);
 // Sunlight woven over the shallow bed where two ripple layers cross.
 float weave = 1.0 - smoothstep(0.0, 0.16, abs(ripple.x + chop.y));
 albedo += vec3(0.20,0.30,0.22)*weave*(1.0-fade)*smoothstep(0.1,0.5,depth)*near*sunLit;
 albedo *= mix(0.65,1.0,sunLit);

 // Without a reflection target the surface mirrors haze at grazing angles and
 // a soft sky blue from above.
 vec3 sky = mix(mix(fogColor, vec3(0.36,0.55,0.76), 0.55), vec3(0.20,0.38,0.60), clamp(v.y*1.6, 0.0, 1.0));
 vec3 mirrored = hasWaterReflection != 0 ? texture(waterReflection, screen + n.xz*0.06*near*shore).rgb : sky;
 float reflectance = (0.04 + fresnel*0.42)*shore;
 vec3 color = mix(albedo, mirrored, reflectance);

 // The sun 40 degrees high, on the side of the sky where GX draws it.
 const vec3 sun = vec3(0.0, 0.643, 0.766);
 float facing = max(dot(n, normalize(v+sun)), 0.0);
 float glint = (pow(facing, 700.0)*0.55 + pow(facing, 90.0)*0.05) * near * shore;
 glint *= smoothstep(0.55,1.0,sunLit);

 // Clear at the edge, so the bed shows and the shoreline has no hard cut.
 float alpha = mix(0.22, 0.9, fade);
 alpha = clamp(mix(alpha, 1.0, reflectance), 0.0, 1.0) * smoothstep(0.0, 0.35, depth);
 color += vec3(1.0,0.93,0.78)*glint;
 alpha = clamp(alpha + glint, 0.0, 1.0);
 // A thin broken line of foam that laps the shore, and flecks on the tallest
 // crests of the open water.
 float lap = sin(depth*11.0 + clock*1.7 + ripple.x*5.0)*0.5 + 0.5;
 float foam = smoothstep(0.02,0.12,depth) * (1.0-smoothstep(0.12,0.6,depth)) * smoothstep(0.55,0.95,lap);
 foam += smoothstep(0.72,0.95,crest)*open*0.35;
 foam *= smoothstep(-0.08,0.14,chop.x+ripple.y*0.5) * near;
 color = mix(color, vec3(0.80,0.88,0.88)*mix(0.6,1.0,sunLit), foam*0.75);
 alpha = max(alpha, foam*0.5);
 return vec4(clamp(color,0.0,1.0), alpha);
}
