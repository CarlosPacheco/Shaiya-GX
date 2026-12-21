cbuffer Light
{
    float4 l_right : packoffset(c0);
    float4 l_up : packoffset(c1);
    float4 l_forward : packoffset(c2);
    float4 l_eye : packoffset(c3);
    float4 l_at : packoffset(c4);
    float4 l_color : packoffset(c5);
};

Texture2D<float4> lightTexture : register(t2);
SamplerState _lightTexture_sampler : register(s2);
Texture2D<float4> depthTexture : register(t1);
SamplerState _depthTexture_sampler : register(s1);
Texture2D<float4> sceneTexture : register(t0);
SamplerState _sceneTexture_sampler : register(s0);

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

float3 upsampleLight(int2 p)
{
    uint _23_dummy_parameter;
    int2 half_ = int2(spvTextureSize(lightTexture, uint(0), _23_dummy_parameter));
    uint _28_dummy_parameter;
    int2 full = int2(spvTextureSize(depthTexture, uint(0), _28_dummy_parameter));
    float2 at = ((float2(p) + 0.5f.xx) * 0.5f) - 0.5f.xx;
    int2 base = int2(floor(at));
    float2 f = at - float2(base);
    float near_ = l_forward.w;
    float far_ = l_eye.w;
    float d0 = depthTexture.Load(int3(p, 0)).x;
    float z0 = (near_ * far_) / ((d0 * (far_ - near_)) + near_);
    float3 sum = 0.0f.xxx;
    float total = 0.0f;
    float _153;
    float _168;
    for (int i = 0; i < 4; i++)
    {
        int2 o = int2(i & 1, i >> 1);
        int2 q = clamp(base + o, int2(0, 0), half_ - int2(1, 1));
        float d = depthTexture.Load(int3(min((q * int2(2, 2)), (full - int2(1, 1))), 0)).x;
        float near = abs(((near_ * far_) / ((d * (far_ - near_)) + near_)) - z0) / ((0.039999999105930328369140625f * z0) + 0.0500000007450580596923828125f);
        if (o.x == 0)
        {
            _153 = 1.0f - f.x;
        }
        else
        {
            _153 = f.x;
        }
        if (o.y == 0)
        {
            _168 = 1.0f - f.y;
        }
        else
        {
            _168 = f.y;
        }
        float wgt = (_153 * _168) / (1.0f + ((near * near) * 8.0f));
        sum += (lightTexture.Load(int3(q, 0)).xyz * wgt);
        total += wgt;
    }
    float3 _203;
    if (total > 9.9999997473787516355514526367188e-05f)
    {
        _203 = sum / total.xxx;
    }
    else
    {
        _203 = lightTexture.Load(int3(clamp(p / int2(2, 2), int2(0, 0), half_ - int2(1, 1)), 0)).xyz;
    }
    return _203;
}

void frag_main()
{
    if (l_color.w > 0.5f)
    {
        int2 p = int2(gl_FragCoord.xy);
        float4 at_ = sceneTexture.Load(int3(p, 0));
        float3 scene = at_.xyz;
        int2 param = p;
        float3 light = upsampleLight(param);
        float3 add = (light * ((scene * 1.7000000476837158203125f) + 0.070000000298023223876953125f.xxx)) * (1.0f.xxx - (clamp(scene, 0.0f.xxx, 1.0f.xxx) * 0.5f));
        add *= lerp(0.25f, 1.0f, clamp(at_.w, 0.0f, 1.0f));
        frag = float4(sqrt(add), 1.0f);
        return;
    }
    uint _287_dummy_parameter;
    int2 size = int2(spvTextureSize(depthTexture, uint(0), _287_dummy_parameter));
    int2 p_1 = min((int2(gl_FragCoord.xy) * int2(2, 2)), (size - int2(1, 1)));
    float d = depthTexture.Load(int3(p_1, 0)).x;
    if (d <= 0.0f)
    {
        discard;
    }
    float near_ = l_forward.w;
    float far_ = l_eye.w;
    float z = (near_ * far_) / ((d * (far_ - near_)) + near_);
    float2 ndc = (((float2(p_1) + 0.5f.xx) / float2(size)) * 2.0f) - 1.0f.xx;
    float3 at = ((l_eye.xyz + (l_right.xyz * ((ndc.x * l_right.w) * z))) + (l_up.xyz * ((ndc.y * l_up.w) * z))) + (l_forward.xyz * z);
    float3 gap = at - l_at.xyz;
    float near2 = dot(gap, gap) / (l_at.w * l_at.w);
    if (near2 >= 1.0f)
    {
        discard;
    }
    float fall = (1.0f - near2) * (1.0f - near2);
    frag = float4(sqrt(l_color.xyz * fall), 1.0f);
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
