static const int2 _78[5] = { int2(-1, 0), int2(1, 0), int2(0, 1), int2(0, -1), int2(0, 0) };

cbuffer GlowParams
{
    int params_mode : packoffset(c0);
    int params_level : packoffset(c0.y);
};

Texture2D<float4> sceneTexture : register(t0);
SamplerState _sceneTexture_sampler : register(s0);

static float4 gl_FragCoord;
static float4 frag;
static float2 vUV;

struct SPIRV_Cross_Input
{
    float2 vUV : TEXCOORD0;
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

void frag_main()
{
    if (params_mode != 0)
    {
        frag = float4(sceneTexture.Sample(_sceneTexture_sampler, vUV).xyz, 1.0f);
        return;
    }
    int2 p = int2(gl_FragCoord.xy);
    uint _51_dummy_parameter;
    int2 size = int2(spvTextureSize(sceneTexture, uint(0), _51_dummy_parameter));
    float3 sum = 0.0f.xxx;
    for (int i = 0; i < 5; i++)
    {
        int2 at = p + _78[i];
        bool _88 = any(bool2(at.x < int2(0, 0).x, at.y < int2(0, 0).y));
        bool _96;
        if (!_88)
        {
            _96 = any(bool2(at.x >= size.x, at.y >= size.y));
        }
        else
        {
            _96 = _88;
        }
        if (_96)
        {
            continue;
        }
        float3 c = sceneTexture.Load(int3(at, 0)).xyz * 255.0f;
        float weight = (i == 4) ? 35.0f : 44.0f;
        if (params_level == 1)
        {
            weight = (i == 4) ? 17.0f : 22.0f;
        }
        sum = clamp(round(sum + (c * (weight / 255.0f))), 0.0f.xxx, 255.0f.xxx);
    }
    frag = float4(sum / 255.0f.xxx, 1.0f);
}

SPIRV_Cross_Output main(SPIRV_Cross_Input stage_input)
{
    gl_FragCoord = stage_input.gl_FragCoord;
    gl_FragCoord.w = 1.0 / gl_FragCoord.w;
    vUV = stage_input.vUV;
    frag_main();
    SPIRV_Cross_Output stage_output;
    stage_output.frag = frag;
    return stage_output;
}
