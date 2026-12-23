// Written by hand from map.frag: see internal/render/vulkan/dx11_packed.go.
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

Texture2D<float4> sunDepth : register(t11);
SamplerState _sunDepth_sampler : register(s11);
Texture2D<float4> tex0 : register(t0);
SamplerState sampler0 : register(s0);
Texture2D<float4> tex1 : register(t1);
SamplerState sampler1 : register(s1);
Texture2D<float4> tex2 : register(t2);
SamplerState sampler2 : register(s2);
Texture2D<float4> tex3 : register(t3);
SamplerState sampler3 : register(s3);
Texture2D<float4> tex4 : register(t4);
SamplerState sampler4 : register(s4);
Texture2D<float4> tex5 : register(t5);
SamplerState sampler5 : register(s5);
Texture2D<float4> tex6 : register(t6);
SamplerState sampler6 : register(s6);
Texture2D<float4> tex7 : register(t7);
SamplerState sampler7 : register(s7);
Texture2D<float4> tex8 : register(t8);
SamplerState sampler8 : register(s8);
Texture2D<float4> tex9 : register(t9);
SamplerState sampler9 : register(s9);
static float4 gl_FragCoord;
static float4 vSun;
static float2 vUV;
static uint vTexture;
static float vAlpha;
static float vDiffuse;
static float4 frag;
static float vDepth;

struct SPIRV_Cross_Input
{
    float2 vUV : TEXCOORD0;
    float vDepth : TEXCOORD2;
    float vDiffuse : TEXCOORD3;
    float4 vSun : TEXCOORD7;
    nointerpolation uint vTexture : TEXCOORD8;
    nointerpolation float vAlpha : TEXCOORD9;
    float4 gl_FragCoord : SV_Position;
};

struct SPIRV_Cross_Output
{
    float4 frag : SV_Target0;
};

uint2 spvTextureSize(Texture2D<float4> Tex, uint Level, out uint Param)
{
    uint2 ret;
    Tex.GetDimensions(Level, ret.x, ret.y, Param);
    return ret;
}

float2 sunReceiverSlope(float4 p)
{
    bool _101 = gx_sunParams.x > 0.0f;
    bool _109;
    if (!_101)
    {
        _109 = gx_sunParams.y <= 0.0f;
    }
    else
    {
        _109 = _101;
    }
    if (_109)
    {
        return 0.0f.xx;
    }
    float3 light = p.xyz / p.w.xxx;
    float3 normal = cross(ddx(light), ddy(light));
    if (abs(normal.z) <= (0.001000000047497451305389404296875f * length(normal)))
    {
        return 0.0f.xx;
    }
    return (-normal.xy) / normal.z.xx;
}

float4 sunPackDepth(float z)
{
    float3 e = frac(float3(1.0f, 255.0f, 65025.0f) * z);
    e -= (e.yzz * float3(0.0039215688593685626983642578125f, 0.0039215688593685626983642578125f, 0.0f));
    return float4(e, 1.0f);
}

float sunVisibility(float4 p, float2 receiverSlope)
{
    if (gx_sunParams.y <= 0.0f)
    {
        return 1.0f;
    }
    float2 uv = ((p.xy / p.w.xx) * 0.5f) + 0.5f.xx;
    float z = (p.z / p.w) - gx_sunParams.z;
    bool _177 = any(bool2(uv.x < 0.0f.xx.x, uv.y < 0.0f.xx.y));
    bool _185;
    if (!_177)
    {
        _185 = any(bool2(uv.x > 1.0f.xx.x, uv.y > 1.0f.xx.y));
    }
    else
    {
        _185 = _177;
    }
    if (_185 || (z >= 1.0f))
    {
        return 1.0f;
    }
    uint _201_dummy_parameter;
    float2 size = float2(int2(spvTextureSize(sunDepth, uint(0), _201_dummy_parameter)));
    float2 at = (uv * size) - 0.5f.xx;
    int2 base = int2(floor(at));
    float2 f = frac(at);
    float2 depthPerTexel = receiverSlope * (2.0f.xx / size);
    float occluded = 0.0f;
    float _246;
    float _258;
    for (int y = 0; y <= 1; y++)
    {
        for (int x = 0; x <= 1; x++)
        {
            if (x == 0)
            {
                _246 = 1.0f - f.x;
            }
            else
            {
                _246 = f.x;
            }
            if (y == 0)
            {
                _258 = 1.0f - f.y;
            }
            else
            {
                _258 = f.y;
            }
            float w = _246 * _258;
            int2 t = clamp(base + int2(x, y), int2(0, 0), int2(size) - int2(1, 1));
            float receiverDepth = z + dot(float2(t) - at, depthPerTexel);
            float casterDepth = dot(sunDepth.Load(int3(t, 0)).xyz, float3(1.0f, 0.0039215688593685626983642578125f, 1.5378700481960549950599670410156e-05f));
            if (casterDepth < min(receiverDepth, 1.0f))
            {
                occluded += w;
            }
        }
    }
    float2 edge = smoothstep(0.0f.xx, 0.07999999821186065673828125f.xx, min(uv, 1.0f.xx - uv));
    return 1.0f - (((gx_sunParams.y * occluded) * edge.x) * edge.y);
}

float3 daylight(float3 c)
{
    float3 _49;
    if (gx_dayLight.w > 0.0f)
    {
        _49 = (c * gx_dayLight.xyz) + (gx_dayLift.xyz * (1.0f.xxx - clamp(c, 0.0f.xxx, 1.0f.xxx)));
    }
    else
    {
        _49 = c;
    }
    return _49;
}

void frag_main()
{
    float4 param = vSun;
    float2 receiverSlope = sunReceiverSlope(param);
    float2 dx = ddx(vUV), dy = ddy(vUV);
    float4 c;
    [branch] switch (vTexture)
    {
    case 0: c = tex0.SampleGrad(sampler0, vUV, dx, dy); break;
    case 1: c = tex1.SampleGrad(sampler1, vUV, dx, dy); break;
    case 2: c = tex2.SampleGrad(sampler2, vUV, dx, dy); break;
    case 3: c = tex3.SampleGrad(sampler3, vUV, dx, dy); break;
    case 4: c = tex4.SampleGrad(sampler4, vUV, dx, dy); break;
    case 5: c = tex5.SampleGrad(sampler5, vUV, dx, dy); break;
    case 6: c = tex6.SampleGrad(sampler6, vUV, dx, dy); break;
    case 7: c = tex7.SampleGrad(sampler7, vUV, dx, dy); break;
    case 8: c = tex8.SampleGrad(sampler8, vUV, dx, dy); break;
    default: c = tex9.SampleGrad(sampler9, vUV, dx, dy); break;
    }
    if (c.w <= vAlpha)
    {
        discard;
    }
    c.rgb *= vDiffuse;
    if (gx_sunParams.x > 0.0f)
    {
        float param_1 = gl_FragCoord.z;
        frag = sunPackDepth(param_1);
        return;
    }
    float4 param_2 = vSun;
    float2 param_3 = receiverSlope;
    float3 param_4 = c.xyz * sunVisibility(param_2, param_3);
    float3 _421 = daylight(param_4);
    c.x = _421.x;
    c.y = _421.y;
    c.z = _421.z;
    if (gx_fogTileAlpha.y > gx_fogTileAlpha.x)
    {
        float f = clamp((gx_fogTileAlpha.y - vDepth) / (gx_fogTileAlpha.y - gx_fogTileAlpha.x), 0.0f, 1.0f);
        float4 _452 = c;
        float3 _456 = lerp(gx_fog.xyz, _452.xyz, f.xxx);
        c.x = _456.x;
        c.y = _456.y;
        c.z = _456.z;
    }
    frag = c;
}

SPIRV_Cross_Output main(SPIRV_Cross_Input stage_input)
{
    gl_FragCoord = stage_input.gl_FragCoord;
    gl_FragCoord.w = 1.0 / gl_FragCoord.w;
    vSun = stage_input.vSun;
    vUV = stage_input.vUV;
    vTexture = stage_input.vTexture;
    vAlpha = stage_input.vAlpha;
    vDiffuse = stage_input.vDiffuse;
    vDepth = stage_input.vDepth;
    frag_main();
    SPIRV_Cross_Output stage_output;
    stage_output.frag = frag;
    return stage_output;
}
