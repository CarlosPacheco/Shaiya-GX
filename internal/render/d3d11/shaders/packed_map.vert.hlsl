// Written by hand: see internal/render/vulkan/dx11_packed.go.
cbuffer SceneUniforms : register(b8)
{
    row_major float4x4 gx_model : packoffset(c0);
    row_major float4x4 gx_modelViewProjection : packoffset(c4);
    row_major float4x4 gx_modelView : packoffset(c8);
    float4 gx_plane : packoffset(c12);
    float4 gx_lightAmbient : packoffset(c13);
    float4 gx_fog : packoffset(c14);
    float4 gx_fogTileAlpha : packoffset(c15);
    float4 gx_color : packoffset(c16);
    float4 gx_uvTimeFade : packoffset(c17);
    uint4 gx_materialFlags : packoffset(c18);
    int4 gx_waterFlags : packoffset(c19);
    float4 gx_reflectionViewport : packoffset(c20);
    row_major float4x4 gx_projector : packoffset(c21);
    row_major float4x4 gx_sunMatrix : packoffset(c25);
    float4 gx_sunParams : packoffset(c29);
    float4 gx_dayLight : packoffset(c30);
    float4 gx_dayLift : packoffset(c31);
    float4 gx_pushers[8] : packoffset(c32);
    float4 gx_wind : packoffset(c40);
    float4 gx_rain : packoffset(c41);
};


ByteAddressBuffer vertices : register(t0);
ByteAddressBuffer records : register(t1);

struct Output
{
    float2 vUV : TEXCOORD0;
    float vDepth : TEXCOORD2;
    float vDiffuse : TEXCOORD3;
    float4 vSun : TEXCOORD7;
    nointerpolation uint vTexture : TEXCOORD8;
    nointerpolation float vAlpha : TEXCOORD9;
    float4 position : SV_Position;
    float clip : SV_ClipDistance0;
};

float4 row(uint at)
{
    return asfloat(records.Load4(at));
}

Output main(uint id : SV_VertexID)
{
    uint record = (id >> 16) * 80;
    float4 r0 = row(record), r1 = row(record + 16), r2 = row(record + 32), r3 = row(record + 48);
    uint4 material = records.Load4(record + 64);
    float alpha = asfloat(material.z);
    uint at = (material.x + (id & 0xffff)) * 40;
    float3 local = asfloat(vertices.Load3(at));
    float3 nrm = asfloat(vertices.Load3(at + 12));
    float3 world = local.x * r0.xyz + local.y * r1.xyz + local.z * r2.xyz + r3.xyz;
    float3 move = 0.0f.xxx;
    float3 root = r3.xyz;
    // Grass parts around whoever walks through it.
    float height = clamp((world.y - root.y) / 1.1f, 0.0f, 1.0f);
    if (alpha < -1.5f && height > 0.0f)
    {
        float3 push = 0.0f.xxx;
        for (int i = 0; i < 8; i++)
        {
            float4 p = gx_pushers[i];
            if (p.w <= 0.0f || abs(p.y - root.y) > 3.0f) continue;
            float2 away = world.xz - p.xz;
            float distance_ = length(away);
            float force = (1.0f - smoothstep(0.35f, 1.7f, distance_)) * p.w;
            if (force <= 0.0f) continue;
            push.xz += away / max(distance_, 0.05f) * force * 0.85f;
            push.y -= force * 0.45f;
        }
        float reach = length(push.xz);
        if (reach > 1.0f) push.xz /= reach;
        push.y = max(push.y, -0.6f);
        move += push * height;
    }
    // Wind leans grass and the crowns of foliage.
    float up = world.y - root.y;
    float amount = 0.0f;
    if (alpha < -1.5f) amount = clamp(up / 1.1f, 0.0f, 1.0f) * 0.06f;
    else if (alpha >= 3.0f) amount = smoothstep(0.5f, 6.0f, up) * 0.12f;
    if (gx_wind.x > 0.0f && amount > 0.0f)
    {
        float t = gx_wind.y;
        float phase = dot(root.xz, float2(0.37f, 0.21f));
        float gust = 0.55f + 0.45f * (sin(t * 1.1f + phase) * 0.6f + sin(t * 2.3f + phase * 1.7f + world.y * 0.35f) * 0.4f);
        float flutter = sin(t * 5.0f + dot(world, float3(1.3f, 2.1f, 1.7f))) * 0.12f * (alpha >= 0.0f ? 1.0f : 0.6f);
        float2 away = gx_wind.zw * (gust + flutter) * amount * gx_wind.x;
        move += float3(away.x, -length(away) * 0.15f, away.y);
    }
    // The move is in world space; bring it back through the placement's basis.
    local += float3(dot(r0.xyz, move), dot(r1.xyz, move), dot(r2.xyz, move)) / max(dot(r0.xyz, r0.xyz), 1e-4f);
    float4 p4 = float4(local.x * r0.xyz + local.y * r1.xyz + local.z * r2.xyz + r3.xyz, 1.0f);
    float3 normal = normalize(nrm.x * r0.xyz + nrm.y * r1.xyz + nrm.z * r2.xyz);

    Output o;
    o.position = mul(p4, gx_modelViewProjection);
    o.position.y = -o.position.y;
    o.clip = dot(p4, gx_plane);
    o.vSun = mul(p4, gx_sunMatrix);
    o.vDepth = mul(p4, gx_modelView).z;
    o.vDiffuse = material.w != 0 ? clamp(gx_lightAmbient.w + max(0.0f, dot(normal, -normalize(gx_lightAmbient.xyz))), 0.0f, 1.0f) : 1.0f;
    o.vUV = asfloat(vertices.Load2(at + 24));
    o.vTexture = material.y;
    o.vAlpha = alpha >= 3.0f ? alpha - 4.0f : alpha;
    return o;
}
