cbuffer SpriteParameters
{
    float2 params_size : packoffset(c0);
    float params_scale : packoffset(c0.z);
    int params_maskMode : packoffset(c0.w);
    float4 params_clipCircle : packoffset(c1);
    int params_grayMode : packoffset(c2);
    int params_reverseZ : packoffset(c2.y);
};

Texture2D<float4> spriteTextures[8] : register(t0);
SamplerState _spriteTextures_sampler[8] : register(s0);
Texture2D<float4> worldDepth : register(t9);
SamplerState _worldDepth_sampler : register(s9);
Texture2D<float4> mask : register(t8);
SamplerState _mask_sampler : register(s8);

static float4 gl_FragCoord;
static uint vTextureSlot;
static float2 vUV;
static float2 vLabelState;
static float4 frag;
static float4 vColor;

struct SPIRV_Cross_Input
{
    float2 vUV : TEXCOORD0;
    float4 vColor : TEXCOORD1;
    nointerpolation float2 vLabelState : TEXCOORD2;
    nointerpolation uint vTextureSlot : TEXCOORD3;
    float4 gl_FragCoord : SV_Position;
};

struct SPIRV_Cross_Output
{
    float4 frag : SV_Target0;
};

float4 sampleSprite(float2 uv, float2 _dx, float2 dy)
{
    switch (vTextureSlot)
    {
        case 1u:
        {
            return spriteTextures[1].SampleGrad(_spriteTextures_sampler[1], uv, _dx, dy);
        }
        case 2u:
        {
            return spriteTextures[2].SampleGrad(_spriteTextures_sampler[2], uv, _dx, dy);
        }
        case 3u:
        {
            return spriteTextures[3].SampleGrad(_spriteTextures_sampler[3], uv, _dx, dy);
        }
        case 4u:
        {
            return spriteTextures[4].SampleGrad(_spriteTextures_sampler[4], uv, _dx, dy);
        }
        case 5u:
        {
            return spriteTextures[5].SampleGrad(_spriteTextures_sampler[5], uv, _dx, dy);
        }
        case 6u:
        {
            return spriteTextures[6].SampleGrad(_spriteTextures_sampler[6], uv, _dx, dy);
        }
        case 7u:
        {
            return spriteTextures[7].SampleGrad(_spriteTextures_sampler[7], uv, _dx, dy);
        }
        default:
        {
            return spriteTextures[0].SampleGrad(_spriteTextures_sampler[0], uv, _dx, dy);
        }
    }
}

void frag_main()
{
    float2 spriteDX = ddx(vUV);
    float2 spriteDY = ddy(vUV);
    if (vLabelState.x >= 0.0f)
    {
        float sampledDepth = worldDepth.Load(int3(int2(gl_FragCoord.xy), 0)).x;
        if (params_reverseZ != 0)
        {
            sampledDepth = 1.0f - sampledDepth;
        }
        if ((sampledDepth + 9.9999999747524270787835121154785e-07f) < vLabelState.x)
        {
            discard;
        }
    }
    float2 _159;
    if (params_maskMode != 0)
    {
        _159 = float2(vUV.x, 1.0f - vUV.y);
    }
    else
    {
        _159 = vUV;
    }
    float2 uv = _159;
    if (vLabelState.y != 0.0f)
    {
        frag = vColor;
    }
    else
    {
        if (params_maskMode != 0)
        {
            float2 _dx = ddx(uv);
            float2 dy = ddy(uv);
            float4 face = 0.0f.xxxx;
            for (int y = 0; y < 4; y++)
            {
                for (int x = 0; x < 4; x++)
                {
                    float2 offset = ((float2(float(x), float(y)) + 0.5f.xx) / 4.0f.xx) - 0.5f.xx;
                    face += spriteTextures[0].Sample(_spriteTextures_sampler[0], clamp((uv + (_dx * offset.x)) + (dy * offset.y), 0.0f.xx, 1.0f.xx));
                }
            }
            frag = (face * 0.0625f) * vColor;
            if (params_maskMode == 1)
            {
                frag.w *= mask.Sample(_mask_sampler, vUV).w;
            }
            else
            {
                frag.w *= (1.0f - smoothstep(0.87999999523162841796875f, 0.959999978542327880859375f, length((vUV - 0.5f.xx) * 2.0f)));
            }
        }
        else
        {
            float2 param = uv;
            float2 param_1 = spriteDX;
            float2 param_2 = spriteDY;
            frag = sampleSprite(param, param_1, param_2) * vColor;
        }
    }
    if (params_grayMode != 0)
    {
        float gray = dot(frag.xyz, float3(0.2989999949932098388671875f, 0.58700001239776611328125f, 0.114000000059604644775390625f));
        float3 _311 = gray.xxx;
        frag.x = _311.x;
        frag.y = _311.y;
        frag.z = _311.z;
    }
    if (params_clipCircle.z > 0.0f)
    {
        float _329;
        if (params_scale > 0.0f)
        {
            _329 = params_scale;
        }
        else
        {
            _329 = 1.0f;
        }
        float k = _329;
        float2 unit = float2(gl_FragCoord.x, (params_size.y * k) - gl_FragCoord.y) / k.xx;
        float radius = length(unit - params_clipCircle.xy);
        frag.w *= (1.0f - smoothstep(params_clipCircle.z - 1.0f, params_clipCircle.z, radius));
    }
}

SPIRV_Cross_Output main(SPIRV_Cross_Input stage_input)
{
    gl_FragCoord = stage_input.gl_FragCoord;
    gl_FragCoord.w = 1.0 / gl_FragCoord.w;
    vTextureSlot = stage_input.vTextureSlot;
    vUV = stage_input.vUV;
    vLabelState = stage_input.vLabelState;
    vColor = stage_input.vColor;
    frag_main();
    SPIRV_Cross_Output stage_output;
    stage_output.frag = frag;
    return stage_output;
}
