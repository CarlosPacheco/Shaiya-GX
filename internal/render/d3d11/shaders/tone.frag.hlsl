cbuffer ToneParams
{
    float params_power : packoffset(c0);
    int params_flip : packoffset(c0.y);
    int params_copyOnly : packoffset(c0.z);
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

void frag_main()
{
    float2 uv = vUV;
    if (params_flip != 0)
    {
        uv.y = 1.0f - uv.y;
    }
    float3 c = sceneTexture.Sample(_sceneTexture_sampler, uv).xyz;
    if (params_copyOnly != 0)
    {
        frag = float4(c, 1.0f);
        return;
    }
    c = clamp(floor((pow(c * 0.99609375f, params_power.xxx) * 255.0f) + 10.0f.xxx), 0.0f.xxx, 255.0f.xxx) / 255.0f.xxx;
    frag = float4(c, 1.0f);
}

SPIRV_Cross_Output main(SPIRV_Cross_Input stage_input)
{
    vUV = stage_input.vUV;
    frag_main();
    SPIRV_Cross_Output stage_output;
    stage_output.frag = frag;
    return stage_output;
}
