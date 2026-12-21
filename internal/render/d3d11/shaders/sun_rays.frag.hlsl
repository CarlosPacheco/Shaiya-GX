cbuffer Rays
{
    float4 r_sun : packoffset(c0);
    float4 r_color : packoffset(c1);
};

Texture2D<float4> depthTexture : register(t1);
SamplerState _depthTexture_sampler : register(s1);
Texture2D<float4> sceneTexture : register(t0);
SamplerState _sceneTexture_sampler : register(s0);
Texture2D<float4> rayTexture : register(t2);
SamplerState _rayTexture_sampler : register(s2);

static float4 gl_FragCoord;
static float4 frag;

struct SPIRV_Cross_Input
{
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
    if (r_sun.w < 0.5f)
    {
        uint _33_dummy_parameter;
        float2 size = float2(int2(spvTextureSize(depthTexture, uint(0), _33_dummy_parameter)));
        float2 uv = (gl_FragCoord.xy * 4.0f) / size;
        float2 way = r_sun.xy - uv;
        float2 shape = float2(r_color.w, 1.0f);
        float far_ = length(way * shape);
        way *= min(1.0f, 0.75f / max(far_, 9.9999997473787516355514526367188e-05f));
        float jitter = frac(52.98291778564453125f * frac(dot(gl_FragCoord.xy, float2(0.067110560834407806396484375f, 0.005837149918079376220703125f))));
        float light = 0.0f;
        float weight = 1.0f;
        float total = 0.0f;
        for (int i = 0; i < 28; i++)
        {
            float2 at = uv + ((way * (float(i) + jitter)) / 28.0f.xx);
            bool _112 = all(bool2(at.x >= 0.0f.xx.x, at.y >= 0.0f.xx.y));
            bool _119;
            if (_112)
            {
                _119 = all(bool2(at.x < 1.0f.xx.x, at.y < 1.0f.xx.y));
            }
            else
            {
                _119 = _112;
            }
            bool _128;
            if (_119)
            {
                _128 = depthTexture.SampleLevel(_depthTexture_sampler, at, 0.0f).x <= 0.0f;
            }
            else
            {
                _128 = _119;
            }
            if (_128)
            {
                light += (weight * exp((-length((at - r_sun.xy) * shape)) * 6.5f));
            }
            total += weight;
            weight *= 0.97500002384185791015625f;
        }
        frag = float4((light / total) * exp((-far_) * 0.699999988079071044921875f), 0.0f, 0.0f, 1.0f);
        return;
    }
    float4 scene = sceneTexture.Load(int3(int2(gl_FragCoord.xy), 0));
    uint _181_dummy_parameter;
    float2 texel = 1.0f.xx / float2(int2(spvTextureSize(rayTexture, uint(0), _181_dummy_parameter)));
    float2 uv_1 = (gl_FragCoord.xy * 0.25f) * texel;
    float light_1 = 0.25f * (((rayTexture.Sample(_rayTexture_sampler, uv_1 + (texel * float2(-0.75f, -0.25f))).x + rayTexture.Sample(_rayTexture_sampler, uv_1 + (texel * float2(0.25f, -0.75f))).x) + rayTexture.Sample(_rayTexture_sampler, uv_1 + (texel * float2(0.75f, 0.25f))).x) + rayTexture.Sample(_rayTexture_sampler, uv_1 + (texel * float2(-0.25f, 0.75f))).x);
    float3 add = ((r_color.xyz * light_1) * r_sun.z) * 1.7000000476837158203125f;
    frag = float4(scene.xyz + (add * (1.0f.xxx - clamp(scene.xyz, 0.0f.xxx, 1.0f.xxx))), scene.w);
}

SPIRV_Cross_Output main(SPIRV_Cross_Input stage_input)
{
    gl_FragCoord = stage_input.gl_FragCoord;
    gl_FragCoord.w = 1.0 / gl_FragCoord.w;
    frag_main();
    SPIRV_Cross_Output stage_output;
    stage_output.frag = frag;
    return stage_output;
}
