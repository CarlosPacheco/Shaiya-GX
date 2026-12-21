cbuffer Parameters
{
    float p_strength : packoffset(c0);
    float p_phase : packoffset(c0.y);
    uint p_seed : packoffset(c0.z);
};

Texture2D<float4> sceneTexture : register(t0);
SamplerState _sceneTexture_sampler : register(s0);

static float2 vUV;
static float4 frag;

struct SPIRV_Cross_Input
{
    float2 vUV : TEXCOORD0;
};

struct SPIRV_Cross_Output
{
    float4 frag : SV_Target0;
};

float2 offsetAt(int2 vertex)
{
    bool _22 = vertex.x == 0;
    bool _30;
    if (!_22)
    {
        _30 = vertex.x == 26;
    }
    else
    {
        _30 = _22;
    }
    bool _38;
    if (!_30)
    {
        _38 = vertex.y == 0;
    }
    else
    {
        _38 = _30;
    }
    bool _46;
    if (!_38)
    {
        _46 = vertex.y == 19;
    }
    else
    {
        _46 = _38;
    }
    if (_46)
    {
        return 0.0f.xx;
    }
    uint steps = (uint((vertex.y * 27) + vertex.x) * 2u) + 1u;
    uint seed = p_seed;
    uint mul = 214013u;
    uint add = 2531011u;
    while (steps != 0u)
    {
        if ((steps & 1u) != 0u)
        {
            seed = (seed * mul) + add;
        }
        add *= (mul + 1u);
        mul *= mul;
        steps = steps >> 1u;
    }
    uint next = (seed * 214013u) + 2531011u;
    float2 phase = float2(float(((seed >> 16u) & 32767u) % 10000u), float(((next >> 16u) & 32767u) % 10000u));
    return cos(phase + p_phase.xx) * float2(0.00925925932824611663818359375f, 0.012500000186264514923095703125f);
}

void frag_main()
{
    float2 _point = clamp(vUV, 0.0f.xx, 1.0f.xx) * float2(26.0f, 19.0f);
    int2 i = min(int2(_point), int2(25, 18));
    float2 f = _point - float2(i);
    int2 param = i + int2(1, 0);
    float2 b = offsetAt(param);
    int2 param_1 = i + int2(0, 1);
    float2 c = offsetAt(param_1);
    float2 warp;
    if ((f.x + f.y) <= 1.0f)
    {
        int2 param_2 = i;
        warp = ((offsetAt(param_2) * ((1.0f - f.x) - f.y)) + (b * f.x)) + (c * f.y);
    }
    else
    {
        int2 param_3 = i + int2(1, 1);
        warp = ((offsetAt(param_3) * ((f.x + f.y) - 1.0f)) + (b * (1.0f - f.y))) + (c * (1.0f - f.x));
    }
    frag = lerp(sceneTexture.Sample(_sceneTexture_sampler, vUV), sceneTexture.Sample(_sceneTexture_sampler, vUV + warp), p_strength.xxxx);
}

SPIRV_Cross_Output main(SPIRV_Cross_Input stage_input)
{
    vUV = stage_input.vUV;
    frag_main();
    SPIRV_Cross_Output stage_output;
    stage_output.frag = frag;
    return stage_output;
}
