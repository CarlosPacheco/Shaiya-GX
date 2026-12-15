// Realistic Water: depth-coloured, rippled water lit from GX's sun.

// toEye points from the surface to the eye, in world space. body is the map's
// average water colour and pattern the coordinates of its authored texture.
vec4 realisticWater(vec2 spot, vec3 toEye, float depth, vec3 body, vec2 pattern, float clock, vec2 screen, float sunLit) {
 const float speed = 0.04;
 float dist = length(toEye);
 vec3 v = toEye/max(dist, 0.001);
 // Ripples smaller than a pixel only sparkle: calm the surface far away, and
 // drop the fine detail altogether before it can form a pattern.
 float near = 1.0/(1.0 + dist/70.0);
 float detail = 1.0 - smoothstep(22.0, 75.0, dist);
 // Past the near water the fine ripples quieten and the broad movement takes
 // over, so the distance is neither a grid nor one flat sheet.
 float far = smoothstep(16.0, 60.0, dist);
 float calm = 1.0 - 0.65*far;
 // Every layer is turned its own way, so their tiles never line up.
 const mat2 turnA = mat2(0.80, 0.60, -0.60, 0.80), turnB = mat2(0.28, -0.96, 0.96, 0.28), turnC = mat2(-0.66, 0.75, -0.75, -0.66);
 vec2 ripple = texture(waterNormalA, turnA*spot*0.047 + vec2(1.0,0.35)*clock*speed).xy
             + texture(waterNormalB, turnB*spot*0.081 + vec2(-0.6,0.8)*clock*speed*0.8).xy - 1.0;
 // A finer, faster chop over the broad ripples.
 vec2 chop = (texture(waterNormalA, turnC*spot*0.173 + vec2(-0.4,-1.0)*clock*speed*1.7).xy - 0.5)*detail;
 // The swell is the same ripples drawn large and slow.
 vec2 swell = texture(waterNormalB, turnC*spot*0.0173 + vec2(0.3,1.0)*clock*speed*0.55 + ripple*0.02).xy
            + texture(waterNormalA, turnB*spot*0.0119 + vec2(1.0,-0.2)*clock*speed*0.4).xy - 1.0;
 float crest = clamp(0.45 + dot(swell, vec2(0.8,0.6))*1.6, 0.0, 1.0);
 // The first metre has no reflection or highlights of its own, so the coast
 // never turns white.
 float shore = smoothstep(0.0, 1.0, depth);
 float open = smoothstep(0.1, 1.6, depth);
 float relief = mix(0.14, 0.4, near);
 vec2 lean = ripple*relief + chop*0.3 + swell*0.75*open*(0.45+0.55*near);
 lean *= calm;
 // Wind patches: two very large, turned layers that never repeat in step.
 // Mipmapping keeps them soft at any distance.
 float gust = texture(waterNormalB, turnA*spot*0.0053 + vec2(0.7,0.3)*clock*speed*0.25 + swell*0.04).x
            + texture(waterNormalA, turnC*spot*0.0091 + vec2(-0.2,0.9)*clock*speed*0.3).y - 1.0;
 gust = clamp(gust*2.2, -1.0, 1.0);
 // Out there a mid-sized wave stands in for the lost ripples, so that open
 // water keeps the grain of the near water instead of turning into smudges.
 vec2 wave = texture(waterNormalA, turnB*spot*0.029 + vec2(0.6,0.8)*clock*speed*0.9).xy - 0.5;
 lean += (swell*0.22 + wave*0.55 + vec2(gust, gust*0.6)*0.05)*far*open;
 vec3 n = normalize(vec3(lean.x, 1.0, lean.y));
 float fade = 1.0 - exp(-max(depth, 0.0)/2.2);
 // A pale authored texture must not turn the water milky.
 body *= min(1.0, 0.34/max(dot(body, vec3(0.3,0.59,0.11)), 0.001));
 float fresnel = pow(1.0-clamp(dot(v,n),0.0,1.0), 4.0);

 // The map keeps its own hue: clearer and greener over the bed, denser below.
 vec3 shallow = mix(body, vec3(0.10,0.33,0.32), 0.5);
 vec3 deep = mix(body, vec3(0.01,0.12,0.17), 0.7);
 vec3 albedo = mix(shallow, deep, fade);
 // The authored pattern, drifting with the ripples, as soft surface movement.
 vec3 drawn = texture(tex0, pattern + ripple*0.12).rgb*tint.rgb;
 albedo += clamp(drawn - body, -0.2, 0.2)*0.35*detail*shore*(1.0 - 0.65*fade);
 albedo += vec3(0.5,0.68,0.75)*clamp(dot(ripple, vec2(0.8,-0.6)), -0.5, 0.5)*0.07*near*shore;
 // Light through the thin tops of the swells, shade in the troughs.
 // Strong over the shallows; in deep water it would read as dark stains.
 albedo += vec3(0.09,0.27,0.24)*(crest-0.45)*open*calm*(1.0 - 0.45*fade);
 albedo *= 1.0 + gust*0.10*far*open;
 // The mid-sized waves shade themselves, lit side and trough.
 albedo += vec3(0.06,0.20,0.21)*clamp(wave.x - wave.y, -0.4, 0.4)*far*open;
 // Sunlight woven over the shallow bed where two ripple layers cross.
 float weave = 1.0 - smoothstep(0.0, 0.16, abs(ripple.x + chop.y));
 albedo += vec3(0.20,0.30,0.22)*weave*(1.0-fade)*smoothstep(0.1,0.5,depth)*detail*sunLit;
 albedo *= mix(0.65,1.0,sunLit);

 // Without a reflection target the surface mirrors haze at grazing angles and
 // a soft sky blue from above.
 vec3 sky = mix(mix(fogColor, vec3(0.36,0.55,0.76), 0.55), vec3(0.20,0.38,0.60), clamp(v.y*1.6, 0.0, 1.0));
 vec3 mirrored = hasWaterReflection != 0 ? texture(waterReflection, screen + n.xz*0.06*calm*shore*(1.0 - 0.6*far)).rgb : sky;
 float reflectance = (0.04 + fresnel*0.42*(1.0 - 0.4*far)*(1.0 + gust*0.18*far))*shore;
 vec3 color = mix(albedo, mirrored, reflectance);

 // The sun 40 degrees high, on the side of the sky where GX draws it.
 const vec3 sun = vec3(0.0, 0.643, 0.766);
 float facing = max(dot(n, normalize(v+sun)), 0.0);
 float glint = (pow(facing, 700.0)*0.55 + pow(facing, 90.0)*0.05) * near * shore * calm*calm;
 // Over deep water the sharp highlights turn into white scribbles.
 glint *= smoothstep(0.55,1.0,sunLit) * (1.0 - 0.75*fade);

 // Clear at the edge, so the bed shows and the shoreline has no hard cut.
 float alpha = mix(0.22, 0.9, fade);
 alpha = clamp(mix(alpha, 1.0, reflectance), 0.0, 1.0) * smoothstep(0.0, 0.35, depth);
 color += vec3(1.0,0.93,0.78)*glint;
 alpha = clamp(alpha + glint, 0.0, 1.0);
 // A thin broken line of foam that laps the shore, and flecks on the tallest
 // crests of the open water.
 float lap = sin(depth*11.0 + clock*1.7 + ripple.x*5.0)*0.5 + 0.5;
 float foam = smoothstep(0.02,0.12,depth) * (1.0-smoothstep(0.12,0.6,depth)) * smoothstep(0.55,0.95,lap);
 foam += smoothstep(0.75,0.98,crest)*open*0.3;
 foam *= smoothstep(-0.08,0.14,chop.x+ripple.y*0.5) * detail;
 color = mix(color, vec3(0.80,0.88,0.88)*mix(0.6,1.0,sunLit), foam*0.75);
 alpha = max(alpha, foam*0.5);
 return vec4(clamp(color,0.0,1.0), alpha);
}
