static const int _1665[16] = { 0, 8, 2, 10, 12, 4, 14, 6, 3, 11, 1, 9, 15, 7, 13, 5 };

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
Texture2D<uint4> terrainLayerBlocks : register(t15);
SamplerState _terrainLayerBlocks_sampler : register(s15);
Texture2D<float4> tex0 : register(t0);
SamplerState _tex0_sampler : register(s0);
Texture2D<float4> tex1 : register(t1);
SamplerState _tex1_sampler : register(s1);
Texture2D<float4> overlayTextures[16] : register(t0);
SamplerState _overlayTextures_sampler[16] : register(s0);
Texture2D<float4> terrainLight : register(t2);
SamplerState _terrainLight_sampler : register(s2);
Texture2D<float4> waterReflection : register(t3);
SamplerState _waterReflection_sampler : register(s3);
Texture2D<float4> waterBackground : register(t4);
SamplerState _waterBackground_sampler : register(s4);
Texture2D<float4> waterNormalA : register(t5);
SamplerState _waterNormalA_sampler : register(s5);
Texture2D<float4> waterNormalB : register(t6);
SamplerState _waterNormalB_sampler : register(s6);

static float4 gl_FragCoord;
static float4 vSun;
static float vClipDistance;
static float2 vUV;
static float4 frag;
static float4 vEffectColor;
static float4 vProjection;
static float vDepth;
static float2 vUV2;
static float vDiffuse;

struct SPIRV_Cross_Input
{
    float2 vUV : TEXCOORD0;
    float2 vUV2 : TEXCOORD1;
    float vDiffuse : TEXCOORD2;
    float vDepth : TEXCOORD3;
    float4 vEffectColor : TEXCOORD4;
    float4 vProjection : TEXCOORD5;
    float vClipDistance : TEXCOORD6;
    float4 vSun : TEXCOORD9;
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

uint2 spvTextureSize(Texture2D<uint4> Tex, uint Level, out uint Param)
{
    uint2 ret;
    Tex.GetDimensions(Level, ret.x, ret.y, Param);
    return ret;
}

float2 sunReceiverSlope(float4 p)
{
    bool _148 = gx_sunParams.x > 0.0f;
    bool _156;
    if (!_148)
    {
        _156 = gx_sunParams.y <= 0.0f;
    }
    else
    {
        _156 = _148;
    }
    if (_156)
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

float skyHash(float2 p)
{
    float3 q = frac(p.xyx * 0.103100001811981201171875f);
    q += dot(q, q.yzx + 33.3300018310546875f.xxx).xxx;
    return frac((q.x + q.y) * q.z);
}

float skyNoise(float2 p)
{
    float2 i = floor(p);
    float2 f = frac(p);
    f = (f * f) * (3.0f.xx - (f * 2.0f));
    float2 param = i;
    float2 param_1 = i + float2(1.0f, 0.0f);
    float2 param_2 = i + float2(0.0f, 1.0f);
    float2 param_3 = i + 1.0f.xx;
    return lerp(lerp(skyHash(param), skyHash(param_1), f.x), lerp(skyHash(param_2), skyHash(param_3), f.x), f.y);
}

float3 auroraCurtain(float azimuth, float elevation, float time, inout float center, float extent, float floorAngle, float phase)
{
    center += (0.20999999344348907470703125f * sin((time * 0.037000000476837158203125f) + phase));
    float a = atan2(sin(azimuth - center), cos(azimuth - center));
    float arc = 1.0f - smoothstep(extent * 0.300000011920928955078125f, extent, abs(a));
    if (arc <= 0.0f)
    {
        return 0.0f.xxx;
    }
    float flow = a + (0.02999999932944774627685546875f * sin((time * 0.12999999523162841796875f) + phase));
    float fold = (flow + (0.119999997317790985107421875f * sin(((flow * 4.69999980926513671875f) + phase) + (time * 0.189999997615814208984375f)))) + (0.0350000001490116119384765625f * sin(((flow * 12.0f) - phase) - (time * 0.2700000107288360595703125f)));
    float base = (floorAngle + (0.0900000035762786865234375f * sin((fold * 3.2000000476837158203125f) + phase))) + (0.032999999821186065673828125f * sin((fold * 9.0f) - (time * 0.2599999904632568359375f)));
    float height = elevation - base;
    float2 param = float2((fold * 6.0f) + phase, time * 0.064999997615814208984375f);
    float patches = skyNoise(param);
    float2 param_1 = float2((fold * 104.0f) + phase, time * 0.1599999964237213134765625f);
    float streaks = skyNoise(param_1);
    float rays = 0.4000000059604644775390625f + ((0.60000002384185791015625f * streaks) * streaks);
    float top = lerp(0.1599999964237213134765625f, 0.37000000476837158203125f, patches);
    float green = smoothstep(-0.017999999225139617919921875f, 0.017999999225139617919921875f, height) * exp(((-max(height, 0.0f)) / top) * 3.2000000476837158203125f);
    float red = smoothstep(0.04500000178813934326171875f, 0.23000000417232513427734375f, height) * exp(((-max(height, 0.0f)) / top) * 3.400000095367431640625f);
    float foot = (height + 0.00999999977648258209228515625f) / 0.02300000004470348358154296875f;
    float violet = exp((-foot) * foot) * smoothstep(0.4199999868869781494140625f, 0.839999973773956298828125f, streaks);
    float colorPhase = gx_dayLift.w;
    float3 mainColor = lerp(float3(0.037000000476837158203125f, 0.730000019073486328125f, 0.23000000417232513427734375f), float3(0.23999999463558197021484375f, 0.37000000476837158203125f, 0.61000001430511474609375f), (colorPhase * 0.7200000286102294921875f).xxx);
    float3 emission = (((mainColor * green) * rays) + (float3(0.3400000035762786865234375f, 0.0379999987781047821044921875f, 0.0949999988079071044921875f) * red)) + ((float3(0.1599999964237213134765625f, 0.0350000001490116119384765625f, 0.25f) * violet) * lerp(0.189999997615814208984375f, 0.4699999988079071044921875f, colorPhase));
    float activity = 0.680000007152557373046875f + (0.319999992847442626953125f * sin((time * 0.10999999940395355224609375f) + phase));
    return ((emission * arc) * activity) * lerp(0.319999992847442626953125f, 1.0f, patches);
}

float3 skyLinear(float3 c)
{
    return lerp(c / 12.9200000762939453125f.xxx, pow((c + 0.054999999701976776123046875f.xxx) / 1.05499994754791259765625f.xxx, 2.400000095367431640625f.xxx), step(0.040449999272823333740234375f.xxx, c));
}

float3 skyGamma(float3 c)
{
    return lerp(c * 12.9200000762939453125f, (pow(c, 0.4166666567325592041015625f.xxx) * 1.05499994754791259765625f) - 0.054999999701976776123046875f.xxx, step(0.003130800090730190277099609375f.xxx, c));
}

float3 paintedSky(float3 ray)
{
    float3 dir = normalize(ray);
    float3 zenith = gx_projector[0].xyz;
    float3 horizon = gx_projector[1].xyz;
    float3 glow = gx_projector[2].xyz;
    float stars = gx_projector[0].w;
    float overcast = gx_projector[1].w;
    float time = gx_projector[2].w;
    float3 sun = gx_projector[3].xyz;
    float aurora = max(stars - 1.0f, 0.0f);
    stars = min(stars, 1.0f);
    float disc = gx_projector[3].w;
    float high = clamp(dir.y, 0.0f, 1.0f);
    float3 c = lerp(horizon, zenith, pow(high, 0.550000011920928955078125f).xxx);
    float toward = max(dot(dir, sun), 0.0f);
    c = lerp(c, glow, (((pow(toward, 6.0f) * 0.180000007152557373046875f) * (1.0f - high)) + (pow(toward, 160.0f) * 0.25f)).xxx);
    bool _938 = stars > 0.0f;
    bool _944;
    if (_938)
    {
        _944 = dir.y > 0.0f;
    }
    else
    {
        _944 = _938;
    }
    if (_944)
    {
        float rise = smoothstep(0.0f, 0.119999997317790985107421875f, dir.y);
        float2 at = (dir.xz / (dir.y + 0.60000002384185791015625f).xx) * 230.0f;
        float2 cell = floor(at);
        float2 param = cell;
        float seed = skyHash(param);
        if (seed > 0.97500002384185791015625f)
        {
            float2 param_1 = cell + 7.0f.xx;
            float2 param_2 = cell + 19.0f.xx;
            float2 centre = 0.25f.xx + (float2(skyHash(param_1), skyHash(param_2)) * 0.5f);
            float2 param_3 = cell + 31.0f.xx;
            float power = skyHash(param_3);
            float _point = 1.0f - smoothstep(0.0f, 0.14000000059604644775390625f + ((0.20000000298023223876953125f * power) * power), length(frac(at) - centre));
            float twinkle = 0.800000011920928955078125f + (0.20000000298023223876953125f * sin((time * 1.5f) + (seed * 900.0f)));
            c += (((((lerp(float3(0.7200000286102294921875f, 0.819999992847442626953125f, 1.0f), float3(1.0f, 0.89999997615814208984375f, 0.800000011920928955078125f), power.xxx) * _point) * (0.300000011920928955078125f + ((0.699999988079071044921875f * power) * power))) * twinkle) * stars) * rise);
        }
    }
    bool _1046 = aurora > 0.0f;
    bool _1052;
    if (_1046)
    {
        _1052 = dir.y > 0.0f;
    }
    else
    {
        _1052 = _1046;
    }
    if (_1052)
    {
        float azimuth = atan2(dir.x, dir.z);
        float elevation = asin(clamp(dir.y, 0.0f, 1.0f));
        float param_4 = azimuth;
        float param_5 = elevation;
        float param_6 = time;
        float param_7 = 0.0599999986588954925537109375f;
        float param_8 = 1.230000019073486328125f;
        float param_9 = 0.310000002384185791015625f;
        float param_10 = 0.300000011920928955078125f;
        float3 _1080 = auroraCurtain(param_4, param_5, param_6, param_7, param_8, param_9, param_10);
        float3 curtains = _1080;
        float param_11 = azimuth;
        float param_12 = elevation;
        float param_13 = time;
        float param_14 = -0.36000001430511474609375f;
        float param_15 = 0.930000007152557373046875f;
        float param_16 = 0.4900000095367431640625f;
        float param_17 = 2.2000000476837158203125f;
        float3 _1095 = auroraCurtain(param_11, param_12, param_13, param_14, param_15, param_16, param_17);
        curtains += (_1095 * 0.569999992847442626953125f);
        float param_18 = azimuth;
        float param_19 = elevation;
        float param_20 = time;
        float param_21 = 1.7799999713897705078125f;
        float param_22 = 1.09000003337860107421875f;
        float param_23 = 0.4799999892711639404296875f;
        float param_24 = 1.39999997615814208984375f;
        float3 _1114 = auroraCurtain(param_18, param_19, param_20, param_21, param_22, param_23, param_24);
        curtains += (_1114 * 0.910000026226043701171875f);
        float param_25 = azimuth;
        float param_26 = elevation;
        float param_27 = time;
        float param_28 = 2.9900000095367431640625f;
        float param_29 = 1.17999994754791259765625f;
        float param_30 = 0.3499999940395355224609375f;
        float param_31 = 3.7999999523162841796875f;
        float3 _1133 = auroraCurtain(param_25, param_26, param_27, param_28, param_29, param_30, param_31);
        curtains += (_1133 * 0.7599999904632568359375f);
        float param_32 = azimuth;
        float param_33 = elevation;
        float param_34 = time;
        float param_35 = -1.690000057220458984375f;
        float param_36 = 1.13999998569488525390625f;
        float param_37 = 0.4199999868869781494140625f;
        float param_38 = 5.19999980926513671875f;
        float3 _1151 = auroraCurtain(param_32, param_33, param_34, param_35, param_36, param_37, param_38);
        curtains += (_1151 * 0.87999999523162841796875f);
        float edge = smoothstep(0.039999999105930328369140625f, 0.20999999344348907470703125f, elevation) * (1.0f - smoothstep(1.25f, 1.57000005245208740234375f, elevation));
        float3 emission = (curtains * edge) * aurora;
        float3 param_39 = c;
        float3 param_40 = clamp(skyLinear(param_39) + emission, 0.0f.xxx, 1.0f.xxx);
        c = skyGamma(param_40);
    }
    float body = 1.0f - smoothstep(disc * 0.85000002384185791015625f, disc, length(dir - sun));
    c = lerp(c, (glow * 1.14999997615814208984375f) + 0.1500000059604644775390625f.xxx, body.xxx);
    if (dir.y > 0.0f)
    {
        float2 at_1 = dir.xz / (dir.y + 0.1599999964237213134765625f).xx;
        float2 param_41 = (at_1 * 1.2999999523162841796875f) + (time * 0.008000000379979610443115234375f).xx;
        float2 param_42 = (at_1 * 3.099999904632568359375f) - (time * 0.01200000010430812835693359375f).xx;
        float2 param_43 = (at_1 * 7.69999980926513671875f) + (time * 0.0199999995529651641845703125f).xx;
        float shape = ((skyNoise(param_41) * 0.550000011920928955078125f) + (skyNoise(param_42) * 0.300000011920928955078125f)) + (skyNoise(param_43) * 0.1500000059604644775390625f);
        float cover = smoothstep(lerp(0.519999980926513671875f, 0.2800000011920928955078125f, overcast), lerp(0.819999992847442626953125f, 0.62000000476837158203125f, overcast), shape) * smoothstep(0.0f, 0.180000007152557373046875f, dir.y);
        float3 bright = lerp(horizon, glow, (0.3499999940395355224609375f + (0.4000000059604644775390625f * toward)).xxx) + 0.02999999932944774627685546875f.xxx;
        float3 shade = lerp(zenith, horizon, 0.449999988079071044921875f.xxx);
        c = lerp(c, lerp(bright, shade, smoothstep(0.550000011920928955078125f, 0.89999997615814208984375f, shape).xxx), (cover * 0.85000002384185791015625f).xxx);
    }
    c = lerp(c, (dot(c, float3(0.2989999949932098388671875f, 0.58700001239776611328125f, 0.114000000059604644775390625f)) * 0.85000002384185791015625f).xxx, (overcast * 0.75f).xxx);
    return lerp(gx_fog.xyz, c, smoothstep(-0.00999999977648258209228515625f, 0.14000000059604644775390625f, dir.y).xxx);
}

bool terrainLayerEnabled(float2 worldXZ, uint layerBit)
{
    if (layerBit == 0u)
    {
        return true;
    }
    uint _1335_dummy_parameter;
    int2 block = clamp(int2(worldXZ / 32.0f.xx), int2(0, 0), int2(spvTextureSize(terrainLayerBlocks, uint(0), _1335_dummy_parameter)) - int2(1, 1));
    return (terrainLayerBlocks.Load(int3(block, 0)).x & layerBit) != 0u;
}

float richLuma(float3 c)
{
    return dot(c, float3(0.2125999927520751953125f, 0.715200006961822509765625f, 0.072200000286102294921875f));
}

float4 richShade(Texture2D<float4> tex, SamplerState _tex_sampler, float2 uv, inout float3 c, inout float alpha, float far)
{
    if (far > 110.0f)
    {
        return float4(c, alpha);
    }
    int _401;
    spvTextureSize(tex, 0u, _401);
    float levels = float(int(_401));
    if (levels < 4.0f)
    {
        return float4(c, alpha);
    }
    float3 param = tex.SampleLevel(_tex_sampler, 0.5f.xx, levels - 1.0f).xyz;
    float mean = max(richLuma(param), 0.0199999995529651641845703125f);
    float3 param_1 = c;
    float rel = richLuma(param_1) / mean;
    float bump = clamp((rel - 1.0f) * 0.4199999868869781494140625f, -0.2800000011920928955078125f, 0.2800000011920928955078125f) * (1.0f - smoothstep(15.0f, 35.0f, far));
    float wide = 1.0f - smoothstep(70.0f, 110.0f, far);
    float shade = 1.0f;
    if (wide > 0.0f)
    {
        float2x2 turn = float2x2(float2(0.800000011920928955078125f, 0.60000002384185791015625f), float2(-0.60000002384185791015625f, 0.800000011920928955078125f));
        float3 param_2 = tex.SampleLevel(_tex_sampler, mul(uv, turn) * 0.1369999945163726806640625f, min(4.0f, levels - 1.0f)).xyz;
        float patch_ = richLuma(param_2) / mean;
        shade = lerp(1.0f, clamp(patch_, 0.60000002384185791015625f, 1.5f), 0.4000000059604644775390625f * wide);
    }
    c *= ((1.0f + bump) * shade);
    if (alpha < 1.0f)
    {
        float height = (rel - 1.0f) * 0.699999988079071044921875f;
        alpha = smoothstep(0.119999997317790985107421875f, 0.87999999523162841796875f, clamp(alpha + (((height * alpha) * (1.0f - alpha)) * 2.0f), 0.0f, 1.0f));
    }
    return float4(c, alpha);
}

float sunVisibility(float4 p, float2 receiverSlope)
{
    if (gx_sunParams.y <= 0.0f)
    {
        return 1.0f;
    }
    float2 uv = ((p.xy / p.w.xx) * 0.5f) + 0.5f.xx;
    float z = (p.z / p.w) - gx_sunParams.z;
    bool _224 = any(bool2(uv.x < 0.0f.xx.x, uv.y < 0.0f.xx.y));
    bool _232;
    if (!_224)
    {
        _232 = any(bool2(uv.x > 1.0f.xx.x, uv.y > 1.0f.xx.y));
    }
    else
    {
        _232 = _224;
    }
    if (_232 || (z >= 1.0f))
    {
        return 1.0f;
    }
    uint _245_dummy_parameter;
    float2 size = float2(int2(spvTextureSize(sunDepth, uint(0), _245_dummy_parameter)));
    float2 at = (uv * size) - 0.5f.xx;
    int2 base = int2(floor(at));
    float2 f = frac(at);
    float2 depthPerTexel = receiverSlope * (2.0f.xx / size);
    float occluded = 0.0f;
    float _290;
    float _302;
    for (int y = 0; y <= 1; y++)
    {
        for (int x = 0; x <= 1; x++)
        {
            if (x == 0)
            {
                _290 = 1.0f - f.x;
            }
            else
            {
                _290 = f.x;
            }
            if (y == 0)
            {
                _302 = 1.0f - f.y;
            }
            else
            {
                _302 = f.y;
            }
            float w = _290 * _302;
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
    float3 _96;
    if (gx_dayLight.w > 0.0f)
    {
        _96 = (c * gx_dayLight.xyz) + (gx_dayLift.xyz * (1.0f.xxx - clamp(c, 0.0f.xxx, 1.0f.xxx)));
    }
    else
    {
        _96 = c;
    }
    return _96;
}

void frag_main()
{
    bool _1356 = int(gx_materialFlags.x) == 0;
    bool _1364;
    if (!_1356)
    {
        _1364 = int(gx_materialFlags.x) == 1;
    }
    else
    {
        _1364 = _1356;
    }
    bool _1373;
    if (!_1364)
    {
        _1373 = int(gx_materialFlags.x) == 4;
    }
    else
    {
        _1373 = _1364;
    }
    bool _1381;
    if (!_1373)
    {
        _1381 = int(gx_materialFlags.x) == 9;
    }
    else
    {
        _1381 = _1373;
    }
    bool _1390;
    if (!_1381)
    {
        _1390 = int(gx_materialFlags.x) == 10;
    }
    else
    {
        _1390 = _1381;
    }
    bool receivesSun = _1390;
    float2 receiverSlope = 0.0f.xx;
    if (receivesSun)
    {
        float4 param = vSun;
        receiverSlope = sunReceiverSlope(param);
    }
    if (vClipDistance < 0.0f)
    {
        discard;
    }
    if (gx_sunParams.x > 0.0f)
    {
        if (int(gx_materialFlags.x) == 3)
        {
            discard;
        }
        bool _1422 = gx_fogTileAlpha.w >= 0.0f;
        bool _1435;
        if (_1422)
        {
            _1435 = tex0.Sample(_tex0_sampler, vUV).w <= gx_fogTileAlpha.w;
        }
        else
        {
            _1435 = _1422;
        }
        if (_1435)
        {
            discard;
        }
        float param_1 = gl_FragCoord.z;
        frag = sunPackDepth(param_1);
        return;
    }
    if (int(gx_materialFlags.x) == 14)
    {
        float3 param_2 = vEffectColor.xyz;
        frag = float4(paintedSky(param_2), 1.0f);
        return;
    }
    if (int(gx_materialFlags.x) == 13)
    {
        frag = vEffectColor;
        return;
    }
    if (int(gx_materialFlags.x) == 11)
    {
        bool _1481 = gx_fogTileAlpha.w >= 0.0f;
        bool _1492;
        if (_1481)
        {
            _1492 = tex1.Sample(_tex1_sampler, vUV).w <= gx_fogTileAlpha.w;
        }
        else
        {
            _1492 = _1481;
        }
        if (_1492)
        {
            discard;
        }
        float2 uv = ((vProjection.xy / vProjection.w.xx) * 0.5f) + 0.5f.xx;
        bool _1509 = any(bool2(uv.x < 0.0f.xx.x, uv.y < 0.0f.xx.y));
        bool _1516;
        if (!_1509)
        {
            _1516 = any(bool2(uv.x > 1.0f.xx.x, uv.y > 1.0f.xx.y));
        }
        else
        {
            _1516 = _1509;
        }
        if (_1516)
        {
            discard;
        }
        float a = tex0.Sample(_tex0_sampler, uv).w * gx_color.w;
        if (gx_fogTileAlpha.y > gx_fogTileAlpha.x)
        {
            a *= clamp((gx_fogTileAlpha.y - vDepth) / (gx_fogTileAlpha.y - gx_fogTileAlpha.x), 0.0f, 1.0f);
        }
        frag = float4(0.0f, 0.0f, 0.0f, a);
        return;
    }
    if (int(gx_materialFlags.x) == 12)
    {
        float2 _1565 = abs(vUV2 - gx_color.xy);
        bool _1570 = any(bool2(_1565.x > gx_color.zw.x, _1565.y > gx_color.zw.y));
        bool _1577;
        if (!_1570)
        {
            _1577 = vProjection.w <= 0.0f;
        }
        else
        {
            _1577 = _1570;
        }
        if (_1577)
        {
            discard;
        }
        float2 uv_1 = ((vProjection.xy / vProjection.w.xx) * float2(9.80000019073486328125f, -9.80000019073486328125f)) + 0.5f.xx;
        bool _1596 = any(bool2(uv_1.x < 0.0f.xx.x, uv_1.y < 0.0f.xx.y));
        bool _1603;
        if (!_1596)
        {
            _1603 = any(bool2(uv_1.x > 1.0f.xx.x, uv_1.y > 1.0f.xx.y));
        }
        else
        {
            _1603 = _1596;
        }
        if (_1603)
        {
            discard;
        }
        frag = tex0.Sample(_tex0_sampler, uv_1);
        if (gx_fogTileAlpha.y > gx_fogTileAlpha.x)
        {
            frag.w *= clamp((gx_fogTileAlpha.y - vDepth) / (gx_fogTileAlpha.y - gx_fogTileAlpha.x), 0.0f, 1.0f);
        }
        return;
    }
    float _1639;
    if (int(gx_materialFlags.x) == 10)
    {
        _1639 = max(gx_uvTimeFade.w, vEffectColor.x);
    }
    else
    {
        _1639 = gx_uvTimeFade.w;
    }
    float fade = _1639;
    if (fade > 0.0f)
    {
        int2 pixel = int2(gl_FragCoord.xy) & int2(3, 3);
        float threshold = (float(_1665[(pixel.y * 4) + pixel.x]) + 0.5f) / 16.0f;
        if ((1.0f - fade) <= threshold)
        {
            discard;
        }
    }
    float4 c;
    if (int(gx_materialFlags.x) == 7)
    {
        float _1697;
        if (gx_fogTileAlpha.w < 0.0f)
        {
            _1697 = 1.0f;
        }
        else
        {
            _1697 = tex0.Sample(_tex0_sampler, vUV).w;
        }
        float a_1 = _1697;
        if (a_1 <= gx_fogTileAlpha.w)
        {
            discard;
        }
        frag = float4(0.0f, 0.0f, 0.0f, a_1);
        return;
    }
    else
    {
        if (int(gx_materialFlags.x) == 8)
        {
            c = (tex0.Sample(_tex0_sampler, vUV) * vEffectColor) * gx_color;
        }
        else
        {
            if (int(gx_materialFlags.x) == 5)
            {
                c = gx_color;
            }
            else
            {
                if (int(gx_materialFlags.x) == 1)
                {
                    float3 sum = 0.0f.xxx;
                    float through = 1.0f;
                    float2 _dx = ddx(vUV2);
                    float2 dy = ddy(vUV2);
                    float4 top;
                    for (int layer = 0; layer < 7; layer++)
                    {
                        float size = gx_projector[layer / 4][layer % 4];
                        if (size <= 0.0f)
                        {
                            break;
                        }
                        int _1781 = 2 * layer;
                        float mask = overlayTextures[_1781].Sample(_overlayTextures_sampler[_1781], vUV).w;
                        uint bit = uint(gx_projector[2 + (layer / 4)][layer % 4]);
                        bool _1799 = mask > gx_fogTileAlpha.w;
                        bool _1807;
                        if (_1799)
                        {
                            float2 param_3 = vUV2;
                            uint param_4 = bit;
                            _1807 = terrainLayerEnabled(param_3, param_4);
                        }
                        else
                        {
                            _1807 = _1799;
                        }
                        if (_1807)
                        {
                            float2 uv_2 = vUV2 / size.xx;
                            if (gx_sunParams.w > 0.0f)
                            {
                                int _1823 = (2 * layer) + 1;
                                float3 texel = overlayTextures[_1823].SampleGrad(_overlayTextures_sampler[_1823], uv_2, (_dx / size.xx) * 0.615999996662139892578125f, (dy / size.xx) * 0.615999996662139892578125f).xyz;
                                int _1843 = (2 * layer) + 1;
                                float2 param_5 = uv_2;
                                float3 param_6 = texel;
                                float param_7 = mask;
                                float param_8 = vDepth;
                                float4 _1853 = richShade(overlayTextures[_1843], _overlayTextures_sampler[_1843], param_5, param_6, param_7, param_8);
                                top = _1853;
                            }
                            else
                            {
                                int _1857 = (2 * layer) + 1;
                                top = float4(overlayTextures[_1857].SampleGrad(_overlayTextures_sampler[_1857], uv_2, _dx / size.xx, dy / size.xx).xyz, mask);
                            }
                            if (top.w > gx_fogTileAlpha.w)
                            {
                                sum = lerp(sum, top.xyz, top.w.xxx);
                                through *= (1.0f - top.w);
                            }
                        }
                    }
                    if (through >= 1.0f)
                    {
                        discard;
                    }
                    c = float4(sum / (1.0f - through).xxx, 1.0f - through);
                    if (int(gx_materialFlags.z) != 0)
                    {
                        float4 _1924 = c;
                        float3 _1926 = _1924.xyz * terrainLight.Sample(_terrainLight_sampler, vUV).xyz;
                        c.x = _1926.x;
                        c.y = _1926.y;
                        c.z = _1926.z;
                    }
                }
                else
                {
                    if (int(gx_materialFlags.x) == 4)
                    {
                        c = tex0.Sample(_tex0_sampler, vUV);
                        float4 _1947 = c;
                        float3 _1949 = _1947.xyz * tex1.Sample(_tex1_sampler, vUV2).xyz;
                        c.x = _1949.x;
                        c.y = _1949.y;
                        c.z = _1949.z;
                    }
                    else
                    {
                        if (int(gx_materialFlags.x) == 3)
                        {
                            frag = (tex0.Sample(_tex0_sampler, vUV + gx_uvTimeFade.xy) * gx_color) * vEffectColor;
                            return;
                        }
                        else
                        {
                            if (int(gx_materialFlags.x) == 2)
                            {
                                frag = float4(tex0.Sample(_tex0_sampler, vUV).xyz, 1.0f);
                                return;
                            }
                            else
                            {
                                c = tex0.Sample(_tex0_sampler, vUV);
                                float4 _1998 = c;
                                float3 _2000 = _1998.xyz * vDiffuse;
                                c.x = _2000.x;
                                c.y = _2000.y;
                                c.z = _2000.z;
                            }
                        }
                    }
                }
            }
        }
    }
    if (c.w <= gx_fogTileAlpha.w)
    {
        discard;
    }
    if (int(gx_materialFlags.x) == 0)
    {
        c *= vEffectColor;
    }
    bool _2027 = int(gx_materialFlags.x) == 9;
    bool _2035;
    if (!_2027)
    {
        _2035 = int(gx_materialFlags.x) == 10;
    }
    else
    {
        _2035 = _2027;
    }
    if (_2035)
    {
        float _2042;
        if (int(gx_materialFlags.x) == 9)
        {
            _2042 = gx_color.w;
        }
        else
        {
            _2042 = vEffectColor.w;
        }
        c.w = _2042;
    }
    if (receivesSun)
    {
        float4 param_9 = vSun;
        float2 param_10 = receiverSlope;
        float visibility = sunVisibility(param_9, param_10);
        if ((int(gx_materialFlags.y) & 2) != 0)
        {
            float _2073;
            if (int(gx_materialFlags.x) == 10)
            {
                _2073 = vEffectColor.y;
            }
            else
            {
                float _2084;
                if ((int(gx_materialFlags.y) & 1) != 0)
                {
                    _2084 = gx_lightAmbient.w;
                }
                else
                {
                    _2084 = 1.0f;
                }
                _2073 = _2084;
            }
            float fill = _2073;
            float direct = max(vDiffuse - fill, 0.0f);
            visibility = 1.0f - (((1.0f - visibility) * direct) / max(vDiffuse, 0.001000000047497451305389404296875f));
        }
        float3 param_11 = c.xyz * visibility;
        float3 _2110 = daylight(param_11);
        c.x = _2110.x;
        c.y = _2110.y;
        c.z = _2110.z;
    }
    else
    {
        if (int(gx_materialFlags.x) == 6)
        {
            float3 param_12 = c.xyz;
            float3 _2127 = daylight(param_12);
            c.x = _2127.x;
            c.y = _2127.y;
            c.z = _2127.z;
        }
    }
    if (gx_fogTileAlpha.y > gx_fogTileAlpha.x)
    {
        float f = clamp((gx_fogTileAlpha.y - vDepth) / (gx_fogTileAlpha.y - gx_fogTileAlpha.x), 0.0f, 1.0f);
        float4 _2156 = c;
        float3 _2160 = lerp(gx_fog.xyz, _2156.xyz, f.xxx);
        c.x = _2160.x;
        c.y = _2160.y;
        c.z = _2160.z;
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
    vEffectColor = stage_input.vEffectColor;
    vProjection = stage_input.vProjection;
    vDepth = stage_input.vDepth;
    vUV2 = stage_input.vUV2;
    vDiffuse = stage_input.vDiffuse;
    frag_main();
    SPIRV_Cross_Output stage_output;
    stage_output.frag = frag;
    return stage_output;
}
