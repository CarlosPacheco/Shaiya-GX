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

uint2 spvTextureSize(Texture2D<float4> Tex, uint Level, out uint Param)
{
    uint2 ret;
    Tex.GetDimensions(Level, ret.x, ret.y, Param);
    return ret;
}

float luma(float3 c)
{
    return mad(c.z, 0.114000000059604644775390625f, mad(c.y, 0.58700001239776611328125f, c.x * 0.2989999949932098388671875f));
}

void frag_main()
{
    uint _45_dummy_parameter;
    float2 px = 1.0f.xx / float2(int2(spvTextureSize(sceneTexture, uint(0), _45_dummy_parameter)));
    float3 rgbM = sceneTexture.Sample(_sceneTexture_sampler, vUV).xyz;
    float3 rgbNW = sceneTexture.Sample(_sceneTexture_sampler, vUV + ((-1.0f).xx * px)).xyz;
    float3 rgbNE = sceneTexture.Sample(_sceneTexture_sampler, vUV + (float2(1.0f, -1.0f) * px)).xyz;
    float3 rgbSW = sceneTexture.Sample(_sceneTexture_sampler, vUV + (float2(-1.0f, 1.0f) * px)).xyz;
    float3 rgbSE = sceneTexture.Sample(_sceneTexture_sampler, vUV + (1.0f.xx * px)).xyz;
    float3 param = rgbM;
    float lM = luma(param);
    float3 param_1 = rgbNW;
    float lNW = luma(param_1);
    float3 param_2 = rgbNE;
    float lNE = luma(param_2);
    float3 param_3 = rgbSW;
    float lSW = luma(param_3);
    float3 param_4 = rgbSE;
    float lSE = luma(param_4);
    float lMin = min(lM, min(min(lNW, lNE), min(lSW, lSE)));
    float lMax = max(lM, max(max(lNW, lNE), max(lSW, lSE)));
    if ((lMax - lMin) < max(0.031199999153614044189453125f, lMax * 0.125f))
    {
        frag = float4(rgbM, 1.0f);
        return;
    }
    float2 dir = float2(-((lNW + lNE) - (lSW + lSE)), (lNW + lSW) - (lNE + lSE));
    float reduce = max((((lNW + lNE) + lSW) + lSE) * 0.03125f, 0.0078125f);
    float rcp = 1.0f / (min(abs(dir.x), abs(dir.y)) + reduce);
    dir = clamp(dir * rcp, (-8.0f).xx, 8.0f.xx) * px;
    float3 a = (sceneTexture.Sample(_sceneTexture_sampler, vUV + (dir * (-0.1666666567325592041015625f))).xyz + sceneTexture.Sample(_sceneTexture_sampler, vUV + (dir * 0.166666686534881591796875f)).xyz) * 0.5f;
    float3 b = (a * 0.5f) + ((sceneTexture.Sample(_sceneTexture_sampler, vUV + (dir * (-0.5f))).xyz + sceneTexture.Sample(_sceneTexture_sampler, vUV + (dir * 0.5f)).xyz) * 0.25f);
    float3 param_5 = b;
    float lB = luma(param_5);
    frag = float4(((lB < lMin) || (lB > lMax)) ? a : b, 1.0f);
}

SPIRV_Cross_Output main(SPIRV_Cross_Input stage_input)
{
    vUV = stage_input.vUV;
    frag_main();
    SPIRV_Cross_Output stage_output;
    stage_output.frag = frag;
    return stage_output;
}
