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
 float relief = mix(0.08, 0.24, near);
 vec3 n = normalize(vec3(ripple.x*relief, 1.0, ripple.y*relief));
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
 float glint = pow(facing, 900.0)*0.38 * near * shore;
 glint *= smoothstep(0.55,1.0,sunLit);

 // Clear at the edge, so the bed shows and the shoreline has no hard cut.
 float alpha = mix(0.22, 0.9, fade);
 alpha = clamp(mix(alpha, 1.0, reflectance), 0.0, 1.0) * smoothstep(0.0, 0.35, depth);
 color += vec3(1.0,0.93,0.78)*glint;
 return vec4(clamp(color,0.0,1.0), clamp(alpha + glint, 0.0, 1.0));
}
