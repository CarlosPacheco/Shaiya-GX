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
SamplerState _tex0_sampler : register(s0);
Texture2D<float4> tex1 : register(t1);
SamplerState _tex1_sampler : register(s1);

static float4 gl_FragCoord;
static float4 vSun;
static float vClipDistance;
static float2 vUV;
static float2 vUV2;
static float vDiffuse;
static float4 frag;
static float vDepth;

struct SPIRV_Cross_Input
{
    float2 vUV : TEXCOORD0;
    float2 vUV2 : TEXCOORD1;
    float vDepth : TEXCOORD2;
    float vDiffuse : TEXCOORD3;
    float vClipDistance : TEXCOORD4;
    float4 vSun : TEXCOORD7;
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
    if (vClipDistance < 0.0f)
    {
        discard;
    }
    float4 c = tex0.Sample(_tex0_sampler, vUV);
    if (c.w <= gx_fogTileAlpha.w)
    {
        discard;
    }
    if (int(gx_materialFlags.x) == 4)
    {
        float4 _378 = c;
        float3 _380 = _378.xyz * tex1.Sample(_tex1_sampler, vUV2).xyz;
        c.x = _380.x;
        c.y = _380.y;
        c.z = _380.z;
    }
    else
    {
        if (int(gx_materialFlags.y) != 0)
        {
            float4 _396 = c;
            float3 _398 = _396.xyz * vDiffuse;
            c.x = _398.x;
            c.y = _398.y;
            c.z = _398.z;
        }
    }
    if (gx_sunParams.x > 0.0f)
    {
        float param_1 = gl_FragCoord.z;
        frag = sunPackDepth(param_1);
        return;
    }
    float4 param_2 = vSun;
    float2 param_3 = receiverSlope;
    float3 param_4 = c.xyz * sunVisibility(param_2, param_3);
    float3 _427 = daylight(param_4);
    c.x = _427.x;
    c.y = _427.y;
    c.z = _427.z;
    if (gx_fogTileAlpha.y > gx_fogTileAlpha.x)
    {
        float f = clamp((gx_fogTileAlpha.y - vDepth) / (gx_fogTileAlpha.y - gx_fogTileAlpha.x), 0.0f, 1.0f);
        float4 _458 = c;
        float3 _462 = lerp(gx_fog.xyz, _458.xyz, f.xxx);
        c.x = _462.x;
        c.y = _462.y;
        c.z = _462.z;
    }
    frag = c;
}

SPIRV_Cross_Output main(SPIRV_Cross_Input stage_input)
{
    gl_FragCoord = stage_input.gl_FragCoord;
    gl_FragCoord.w = 1.0 / gl_FragCoord.w;
    vSun = stage_input.vSun;
    vClipDistance = stage_input.vClipDistance;
    vUV = stage_input.vUV;
    vUV2 = stage_input.vUV2;
    vDiffuse = stage_input.vDiffuse;
    vDepth = stage_input.vDepth;
    frag_main();
    SPIRV_Cross_Output stage_output;
    stage_output.frag = frag;
    return stage_output;
}
