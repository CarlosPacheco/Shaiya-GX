cbuffer TemporalState
{
    row_major float4x4 _46_reprojection : packoffset(c0);
    float2 _46_jitter : packoffset(c4);
    int _46_historyValid : packoffset(c4.z);
    float _46_depthAtInfinity : packoffset(c4.w);
};

Texture2D<float4> currentColor : register(t0);
SamplerState _currentColor_sampler : register(s0);
Texture2D<float4> currentDepth : register(t1);
SamplerState _currentDepth_sampler : register(s1);
Texture2D<float4> previousDepth : register(t3);
SamplerState _previousDepth_sampler : register(s3);
Texture2D<float4> previousColor : register(t2);
SamplerState _previousColor_sampler : register(s2);

static float gl_FragDepth;
static float2 vUV;
static float4 frag;

struct SPIRV_Cross_Input
{
    float2 vUV : TEXCOORD0;
};

struct SPIRV_Cross_Output
{
    float4 frag : SV_Target0;
    float gl_FragDepth : SV_Depth;
};

uint2 spvTextureSize(Texture2D<float4> Tex, uint Level, out uint Param)
{
    uint2 ret;
    Tex.GetDimensions(Level, ret.x, ret.y, Param);
    return ret;
}

float luma(float3 c)
{
    return dot(c, float3(0.2989999949932098388671875f, 0.58700001239776611328125f, 0.114000000059604644775390625f));
}

void frag_main()
{
    uint _34_dummy_parameter;
    float2 px = 1.0f.xx / float2(int2(spvTextureSize(currentColor, uint(0), _34_dummy_parameter)));
    float2 uv = clamp(vUV + (_46_jitter * 0.5f), px * 0.5f, 1.0f.xx - (px * 0.5f));
    float depth = currentDepth.Sample(_currentDepth_sampler, uv).x;
    float3 color = currentColor.Sample(_currentColor_sampler, uv).xyz;
    gl_FragDepth = depth;
    float4 clip = mul(float4((uv * 2.0f) - 1.0f.xx, depth, 1.0f), _46_reprojection);
    float weight = 0.0f;
    float3 history = color;
    bool _102 = _46_historyValid != 0;
    bool _109;
    if (_102)
    {
        _109 = clip.w > 0.0f;
    }
    else
    {
        _109 = _102;
    }
    if (_109)
    {
        float3 previous = clip.xyz / clip.w.xxx;
        float2 huv = (previous.xy * 0.5f) + 0.5f.xx;
        float2 _129 = px * 0.5f;
        bool _132 = all(bool2(huv.x >= _129.x, huv.y >= _129.y));
        bool _141;
        if (_132)
        {
            float2 _138 = 1.0f.xx - (px * 0.5f);
            _141 = all(bool2(huv.x <= _138.x, huv.y <= _138.y));
        }
        else
        {
            _141 = _132;
        }
        bool _148;
        if (_141)
        {
            _148 = previous.z >= 0.0f;
        }
        else
        {
            _148 = _141;
        }
        bool _154;
        if (_148)
        {
            _154 = previous.z <= 1.0f;
        }
        else
        {
            _154 = _148;
        }
        bool inside = _154;
        if (inside)
        {
            float oldDepth = previousDepth.Sample(_previousDepth_sampler, huv).x;
            float tolerance = max(1.9999999949504854157567024230957e-06f, abs(previous.z - _46_depthAtInfinity) * 0.01200000010430812835693359375f);
            if (abs(oldDepth - previous.z) < tolerance)
            {
                history = previousColor.Sample(_previousColor_sampler, huv).xyz;
                float3 low = color;
                float3 high = color;
                float3 mean = 0.0f.xxx;
                float3 square = 0.0f.xxx;
                for (int y = -1; y <= 1; y++)
                {
                    for (int x = -1; x <= 1; x++)
                    {
                        float3 c = currentColor.Sample(_currentColor_sampler, uv + (float2(float(x), float(y)) * px)).xyz;
                        low = min(low, c);
                        high = max(high, c);
                        mean += c;
                        square += (c * c);
                    }
                }
                mean /= 9.0f.xxx;
                float3 deviation = sqrt(max((square / 9.0f.xxx) - (mean * mean), 0.0f.xxx));
                low = max(low, mean - (deviation * 1.25f));
                high = min(high, mean + (deviation * 1.25f));
                float3 param = history;
                float3 param_1 = color;
                float change = abs(luma(param) - luma(param_1));
                history = clamp(history, low, high);
                float motion = length((huv - vUV) / px);
                weight = lerp(0.819999992847442626953125f, 0.300000011920928955078125f, clamp(motion / 12.0f, 0.0f, 1.0f));
                weight = mad(-smoothstep(0.0599999986588954925537109375f, 0.2199999988079071044921875f, change), weight, weight);
            }
        }
    }
    frag = float4(lerp(color, history, weight.xxx), 1.0f);
}

SPIRV_Cross_Output main(SPIRV_Cross_Input stage_input)
{
    vUV = stage_input.vUV;
    frag_main();
    SPIRV_Cross_Output stage_output;
    stage_output.gl_FragDepth = gl_FragDepth;
    stage_output.frag = frag;
    return stage_output;
}
