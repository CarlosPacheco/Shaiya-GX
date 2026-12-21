cbuffer OcclusionParams
{
    float params_near : packoffset(c0);
    float params_tanHalf : packoffset(c0.y);
    int params_mode : packoffset(c0.z);
};

Texture2D<float4> depthTexture : register(t1);
SamplerState _depthTexture_sampler : register(s1);
Texture2D<float4> sceneTexture : register(t0);
SamplerState _sceneTexture_sampler : register(s0);
Texture2D<float4> occlusionTexture : register(t2);
SamplerState _occlusionTexture_sampler : register(s2);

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

static int2 last;
static int2 size;

uint2 spvTextureSize(Texture2D<float4> Tex, uint Level, out uint Param)
{
    uint2 ret;
    Tex.GetDimensions(Level, ret.x, ret.y, Param);
    return ret;
}

float depthAt(int2 p)
{
    return depthTexture.Load(int3(clamp(p, int2(0, 0), last), 0)).x;
}

bool actorAt(int2 p)
{
    return sceneTexture.Load(int3(clamp(p, int2(0, 0), last), 0)).w < 0.9900000095367431640625f;
}

float3 position(int2 p, float d)
{
    float z = params_near / max(d, 1.0000000116860974230803549289703e-07f);
    float2 ndc = (((float2(p) + 0.5f.xx) / float2(size)) * 2.0f) - 1.0f.xx;
    return float3(((ndc * float2(float(size.x) / float(size.y), 1.0f)) * params_tanHalf) * z, z);
}

float3 tangent(int2 p, float3 centre, int2 axis)
{
    int2 param = p + axis;
    int2 param_1 = p + axis;
    float param_2 = depthAt(param);
    float3 a = position(param_1, param_2) - centre;
    int2 param_3 = p - axis;
    int2 param_4 = p - axis;
    float param_5 = depthAt(param_3);
    float3 b = centre - position(param_4, param_5);
    return (abs(a.z) < abs(b.z)) ? a : b;
}

float occlusion(int2 p, float3 centre)
{
    int2 param = p;
    bool actor = actorAt(param);
    int2 param_1 = p;
    float3 param_2 = centre;
    int2 param_3 = int2(1, 0);
    int2 param_4 = p;
    float3 param_5 = centre;
    int2 param_6 = int2(0, 1);
    float3 n = normalize(cross(tangent(param_1, param_2, param_3), tangent(param_4, param_5, param_6)));
    if (dot(n, centre) > 0.0f)
    {
        n = -n;
    }
    float radius = clamp(((1.5f / (centre.z * params_tanHalf)) * float(size.y)) * 0.5f, 4.0f, float(size.y) * 0.119999997317790985107421875f);
    int2 cell = int2(gl_FragCoord.xy) & int2(1, 1);
    float turn = (float(cell.x + (cell.y * 2)) * 6.0f) * 2.399960041046142578125f;
    float sum = 0.0f;
    for (int i = 0; i < 6; i++)
    {
        float t = (float(i) + 0.5f) / 6.0f;
        float angle = turn + (float(i) * 2.399960041046142578125f);
        int2 q = p + int2(round((float2(cos(angle), sin(angle)) * radius) * t));
        int2 param_7 = q;
        float sd = depthAt(param_7);
        if (sd <= 0.0f)
        {
            continue;
        }
        int2 param_8 = q;
        float param_9 = sd;
        float3 v = position(param_8, param_9) - centre;
        float len = length(v);
        float rise = ((dot(v, n) / max(len, 0.001000000047497451305389404296875f)) - 0.180000007152557373046875f) - (centre.z * 0.0030000000260770320892333984375f);
        bool _316 = rise <= 0.0f;
        bool _328;
        if (!_316)
        {
            bool _321 = !actor;
            bool _327;
            if (_321)
            {
                int2 param_10 = q;
                _327 = actorAt(param_10);
            }
            else
            {
                _327 = _321;
            }
            _328 = _327;
        }
        else
        {
            _328 = _316;
        }
        if (_328)
        {
            continue;
        }
        sum += (rise * (1.0f - smoothstep(1.0499999523162841796875f, 2.7000000476837158203125f, len)));
    }
    return clamp((sum / 6.0f) * 4.19999980926513671875f, 0.0f, 1.0f) * (1.0f - smoothstep(60.0f, 120.0f, centre.z));
}

float2 pack(inout float v)
{
    v = clamp(v / 120.0f, 0.0f, 1.0f) * 255.0f;
    return float2(floor(v) / 255.0f, frac(v));
}

float unpack(float2 v)
{
    return (v.x + (v.y / 255.0f)) * 120.0f;
}

void frag_main()
{
    uint _381_dummy_parameter;
    size = int2(spvTextureSize(depthTexture, uint(0), _381_dummy_parameter));
    last = size - int2(1, 1);
    if (params_mode == 0)
    {
        int2 p = int2(gl_FragCoord.xy) * int2(2, 2);
        int2 param = p;
        float d = depthAt(param);
        float shade = 0.0f;
        float z = 120.0f;
        int2 param_1 = p;
        float scenery = actorAt(param_1) ? 0.0f : 1.0f;
        if (d > 0.0f)
        {
            int2 param_2 = p;
            float param_3 = d;
            float3 centre = position(param_2, param_3);
            z = centre.z;
            if (z < 120.0f)
            {
                int2 param_4 = p;
                float3 param_5 = centre;
                shade = occlusion(param_4, param_5);
            }
        }
        float param_6 = z;
        float2 _434 = pack(param_6);
        frag = float4(shade, _434, scenery);
        return;
    }
    int2 p_1 = int2(gl_FragCoord.xy);
    float4 scene = sceneTexture.Load(int3(p_1, 0));
    float3 c = scene.xyz;
    int2 param_7 = p_1;
    float d_1 = depthAt(param_7);
    float _460;
    if (d_1 > 0.0f)
    {
        _460 = params_near / d_1;
    }
    else
    {
        _460 = 120.0f;
    }
    float z_1 = _460;
    if (z_1 < 120.0f)
    {
        int2 half_ = p_1 / int2(2, 2);
        uint _481_dummy_parameter;
        int2 halfLast = int2(spvTextureSize(occlusionTexture, uint(0), _481_dummy_parameter)) - int2(1, 1);
        int2 toward = ((p_1 & int2(1, 1)) * int2(2, 2)) - int2(1, 1);
        float sum = 0.0f;
        float weight = 0.0f;
        float _531;
        for (int y = 0; y <= 1; y++)
        {
            for (int x = 0; x <= 1; x++)
            {
                float4 t = occlusionTexture.Load(int3(clamp(half_ + (int2(x, y) * toward), int2(0, 0), halfLast), 0));
                if ((t.w > 0.5f) == (scene.w > 0.9900000095367431640625f))
                {
                    float2 param_8 = t.yz;
                    _531 = max(0.0f, 1.0f - (abs(unpack(param_8) - z_1) / (z_1 * 0.0500000007450580596923828125f)));
                }
                else
                {
                    _531 = 0.0f;
                }
                float w = _531;
                sum += (t.x * w);
                weight += w;
            }
        }
        if (weight > 0.0f)
        {
            float l = dot(c, float3(0.2125999927520751953125f, 0.715200006961822509765625f, 0.072200000286102294921875f));
            float strength = lerp(0.20000000298023223876953125f, 0.699999988079071044921875f, scene.w);
            c *= (1.0f - (((sum / weight) * strength) * (1.0f - (0.60000002384185791015625f * smoothstep(0.60000002384185791015625f, 1.0f, l)))));
        }
    }
    frag = float4(c, 1.0f);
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
