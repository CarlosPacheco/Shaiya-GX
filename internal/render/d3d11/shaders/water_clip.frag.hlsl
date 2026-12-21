static const int _2610[16] = { 0, 8, 2, 10, 12, 4, 14, 6, 3, 11, 1, 9, 15, 7, 13, 5 };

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
Texture2D<float4> waterNormalB : register(t6);
SamplerState _waterNormalB_sampler : register(s6);
Texture2D<float4> waterNormalA : register(t5);
SamplerState _waterNormalA_sampler : register(s5);
Texture2D<float4> waterReflection : register(t3);
SamplerState _waterReflection_sampler : register(s3);
Texture2D<float4> tex0 : register(t0);
SamplerState _tex0_sampler : register(s0);
Texture2D<float4> waterBackground : register(t4);
SamplerState _waterBackground_sampler : register(s4);
Texture2D<uint4> terrainLayerBlocks : register(t15);
SamplerState _terrainLayerBlocks_sampler : register(s15);
Texture2D<float4> tex1 : register(t1);
SamplerState _tex1_sampler : register(s1);
Texture2D<float4> terrainLight : register(t2);
SamplerState _terrainLight_sampler : register(s2);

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
    bool _172 = gx_sunParams.x > 0.0f;
    bool _180;
    if (!_172)
    {
        _180 = gx_sunParams.y <= 0.0f;
    }
    else
    {
        _180 = _172;
    }
    if (_180)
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
    bool _1886 = stars > 0.0f;
    bool _1892;
    if (_1886)
    {
        _1892 = dir.y > 0.0f;
    }
    else
    {
        _1892 = _1886;
    }
    if (_1892)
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
    bool _1990 = aurora > 0.0f;
    bool _1996;
    if (_1990)
    {
        _1996 = dir.y > 0.0f;
    }
    else
    {
        _1996 = _1990;
    }
    if (_1996)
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
        float3 _2024 = auroraCurtain(param_4, param_5, param_6, param_7, param_8, param_9, param_10);
        float3 curtains = _2024;
        float param_11 = azimuth;
        float param_12 = elevation;
        float param_13 = time;
        float param_14 = -0.36000001430511474609375f;
        float param_15 = 0.930000007152557373046875f;
        float param_16 = 0.4900000095367431640625f;
        float param_17 = 2.2000000476837158203125f;
        float3 _2038 = auroraCurtain(param_11, param_12, param_13, param_14, param_15, param_16, param_17);
        curtains += (_2038 * 0.569999992847442626953125f);
        float param_18 = azimuth;
        float param_19 = elevation;
        float param_20 = time;
        float param_21 = 1.7799999713897705078125f;
        float param_22 = 1.09000003337860107421875f;
        float param_23 = 0.4799999892711639404296875f;
        float param_24 = 1.39999997615814208984375f;
        float3 _2056 = auroraCurtain(param_18, param_19, param_20, param_21, param_22, param_23, param_24);
        curtains += (_2056 * 0.910000026226043701171875f);
        float param_25 = azimuth;
        float param_26 = elevation;
        float param_27 = time;
        float param_28 = 2.9900000095367431640625f;
        float param_29 = 1.17999994754791259765625f;
        float param_30 = 0.3499999940395355224609375f;
        float param_31 = 3.7999999523162841796875f;
        float3 _2073 = auroraCurtain(param_25, param_26, param_27, param_28, param_29, param_30, param_31);
        curtains += (_2073 * 0.7599999904632568359375f);
        float param_32 = azimuth;
        float param_33 = elevation;
        float param_34 = time;
        float param_35 = -1.690000057220458984375f;
        float param_36 = 1.13999998569488525390625f;
        float param_37 = 0.4199999868869781494140625f;
        float param_38 = 5.19999980926513671875f;
        float3 _2090 = auroraCurtain(param_32, param_33, param_34, param_35, param_36, param_37, param_38);
        curtains += (_2090 * 0.87999999523162841796875f);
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

float sunVisibility(float4 p, float2 receiverSlope)
{
    if (gx_sunParams.y <= 0.0f)
    {
        return 1.0f;
    }
    float2 uv = ((p.xy / p.w.xx) * 0.5f) + 0.5f.xx;
    float z = (p.z / p.w) - gx_sunParams.z;
    bool _248 = any(bool2(uv.x < 0.0f.xx.x, uv.y < 0.0f.xx.y));
    bool _256;
    if (!_248)
    {
        _256 = any(bool2(uv.x > 1.0f.xx.x, uv.y > 1.0f.xx.y));
    }
    else
    {
        _256 = _248;
    }
    if (_256 || (z >= 1.0f))
    {
        return 1.0f;
    }
    uint _269_dummy_parameter;
    float2 size = float2(int2(spvTextureSize(sunDepth, uint(0), _269_dummy_parameter)));
    float2 at = (uv * size) - 0.5f.xx;
    int2 base = int2(floor(at));
    float2 f = frac(at);
    float2 depthPerTexel = receiverSlope * (2.0f.xx / size);
    float occluded = 0.0f;
    float _314;
    float _326;
    for (int y = 0; y <= 1; y++)
    {
        for (int x = 0; x <= 1; x++)
        {
            if (x == 0)
            {
                _314 = 1.0f - f.x;
            }
            else
            {
                _314 = f.x;
            }
            if (y == 0)
            {
                _326 = 1.0f - f.y;
            }
            else
            {
                _326 = f.y;
            }
            float w = _314 * _326;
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

float3 rainOnWater(float2 spot, float clock)
{
    float3 total = 0.0f.xxx;
    for (int layer = 0; layer < 2; layer++)
    {
        float scale = (layer == 0) ? 0.550000011920928955078125f : 0.949999988079071044921875f;
        float2 at = (spot * scale) + (float(layer) * 17.0f).xx;
        float2 cell = floor(at);
        for (int i = 0; i < 2; i++)
        {
            float2 c = cell + float2(float(i), 0.0f);
            float seed = frac(sin(dot(c, float2(127.09999847412109375f, 311.70001220703125f))) * 43758.546875f);
            float phase = frac((clock * (1.10000002384185791015625f + (0.5f * float(layer)))) + (seed * 7.0f));
            float2 centre = c + float2(frac(seed * 13.69999980926513671875f), frac(seed * 91.3000030517578125f));
            float2 away = at - centre;
            float r = length(away);
            float radius = phase * 0.89999997615814208984375f;
            float band = r - radius;
            float fade = (1.0f - phase) * (1.0f - phase);
            float wave = (sin(band * 16.0f) * exp(((-band) * band) * 26.0f)) * fade;
            float3 _528 = total;
            float2 _530 = _528.xy + ((((away / max(r, 0.001000000047497451305389404296875f).xx) * wave) * 0.89999997615814208984375f) / scale.xx);
            total.x = _530.x;
            total.y = _530.y;
            total.z += ((exp(((-r) * r) * 160.0f) * (1.0f - smoothstep(0.0f, 0.119999997317790985107421875f, phase))) * 0.800000011920928955078125f);
        }
    }
    return total;
}

float4 realisticWater(float2 spot, float3 toEye, float depth, inout float3 body, float2 pattern, inout float clock, float2 screen, float sunLit)
{
    float skyLevel = gx_projector[0].x;
    float astroStrength = gx_projector[0].y;
    float3 astroColor = gx_projector[1].xyz;
    float3 astroDirection = gx_projector[2].xyz;
    float3 deepTint = lerp(float3(0.0089999996125698089599609375f, 0.026000000536441802978515625f, 0.0390000008046627044677734375f), float3(0.02899999916553497314453125f, 0.25f, 0.4600000083446502685546875f), skyLevel.xxx);
    clock *= 1.2799999713897705078125f;
    float distanceToEye = max(length(toEye), 0.001000000047497451305389404296875f);
    float3 view = toEye / distanceToEye.xxx;
    float shore = smoothstep(0.0f, 0.3499999940395355224609375f, depth);
    float detail = 1.0f - smoothstep(23.0f, 47.0f, distanceToEye);
    float sparkle = 1.0f - smoothstep(10.0f, 26.0f, distanceToEye);
    float swellFade = 1.0f - (0.64999997615814208984375f * smoothstep(24.0f, 420.0f, distanceToEye));
    float2 swell = waterNormalB.Sample(_waterNormalB_sampler, (mul(spot, float2x2(float2(0.800000011920928955078125f, 0.60000002384185791015625f), float2(-0.60000002384185791015625f, 0.800000011920928955078125f))) * 0.02300000004470348358154296875f) + (float2(0.01400000043213367462158203125f, 0.007000000216066837310791015625f) * clock)).xy - 0.5f.xx;
    float2 warped = spot + (swell * 2.7999999523162841796875f);
    float2 first = 0.0f.xx;
    float2 second = 0.0f.xx;
    if (detail > 0.0f)
    {
        first = waterNormalA.Sample(_waterNormalA_sampler, (warped * 0.0810000002384185791015625f) + (float2(0.0309999994933605194091796875f, -0.01200000010430812835693359375f) * clock)).xy - 0.5f.xx;
        second = waterNormalB.Sample(_waterNormalB_sampler, (mul(warped, float2x2(float2(0.3499999940395355224609375f, -0.936999976634979248046875f), float2(0.936999976634979248046875f, 0.3499999940395355224609375f))) * 0.17299999296665191650390625f) + (float2(-0.0170000009238719940185546875f, 0.02199999988079071044921875f) * clock)).xy - 0.5f.xx;
    }
    float2 vast = waterNormalA.Sample(_waterNormalA_sampler, (mul(spot, float2x2(float2(0.800000011920928955078125f, 0.60000002384185791015625f), float2(-0.60000002384185791015625f, 0.800000011920928955078125f))) * 0.007100000046193599700927734375f) - (float2(0.007000000216066837310791015625f, 0.0040000001899898052215576171875f) * clock)).xy - 0.5f.xx;
    float rain = gx_rain.x;
    float3 drops = 0.0f.xxx;
    if ((rain > 0.0f) && (detail > 0.0f))
    {
        float2 param = spot;
        float param_1 = gx_rain.y;
        drops = (rainOnWater(param, param_1) * rain) * detail;
    }
    float2 slope = (((((swell * 0.300000011920928955078125f) * swellFade) + (vast * 0.300000011920928955078125f)) * (1.0f + (0.5f * rain))) + ((((first * 0.4199999868869781494140625f) + (second * 0.3300000131130218505859375f)) * detail) * (1.0f + (0.4000000059604644775390625f * rain)))) + (drops.xy * 1.2999999523162841796875f);
    float3 normal = normalize(float3(slope.x, 1.0f, slope.y));
    float incidence = clamp(view.y, 0.0f, 1.0f);
    float grazing = 1.0f - incidence;
    float fresnel = grazing * grazing;
    fresnel *= (fresnel * grazing);
    float path = depth / max(incidence, 0.3499999940395355224609375f);
    float fade = path / (path + 3.7000000476837158203125f);
    float crest = (dot(swell, float2(0.800000011920928955078125f, 0.60000002384185791015625f)) * 0.180000007152557373046875f) * swellFade;
    float reflectance = clamp(((0.070000000298023223876953125f + (0.7200000286102294921875f * fresnel)) * 1.13999998569488525390625f) + crest, 0.02500000037252902984619140625f, 0.949999988079071044921875f) * shore;
    float3 _823;
    if (gx_waterFlags.x != 0)
    {
        _823 = waterReflection.Sample(_waterReflection_sampler, screen + ((((first + second) * 0.0030000000260770320892333984375f) * shore) * detail)).xyz;
    }
    else
    {
        _823 = gx_fog.xyz;
    }
    float3 reflected = _823;
    body *= min(1.0f, 0.2800000011920928955078125f / max(dot(body, float3(0.2989999949932098388671875f, 0.58700001239776611328125f, 0.114000000059604644775390625f)), 0.001000000047497451305389404296875f));
    float3 water = lerp(body, dot(body, float3(0.2989999949932098388671875f, 0.58700001239776611328125f, 0.114000000059604644775390625f)).xxx, 0.699999988079071044921875f.xxx);
    water = lerp(water * float3(0.519999980926513671875f, 0.910000026226043701171875f, 0.86000001430511474609375f), deepTint, (fade * 0.800000011920928955078125f).xxx);
    float warp = swell.y * 0.07999999821186065673828125f;
    float crossingA = 1.0f - smoothstep(0.01600000075995922088623046875f, 0.0949999988079071044921875f, abs((first.x + second.y) + warp));
    float crossingB = 1.0f - smoothstep(0.01600000075995922088623046875f, 0.0949999988079071044921875f, abs((first.y - second.x) - warp));
    float focus = max(crossingA, crossingB);
    float2 grainUV = pattern + (first * 0.070000000298023223876953125f);
    float2 grainDX = ddx(grainUV);
    float2 grainDY = ddy(grainUV);
    float grain = 0.0f;
    if (detail > 0.0f)
    {
        float3 drawn = tex0.SampleGrad(_tex0_sampler, grainUV, grainDX, grainDY).xyz * gx_color.xyz;
        grain = (clamp(dot(drawn, float3(0.2989999949932098388671875f, 0.58700001239776611328125f, 0.114000000059604644775390625f)) - 0.319999992847442626953125f, -0.1599999964237213134765625f, 0.1599999964237213134765625f) * detail) * shore;
    }
    float bottomLight = ((((((focus * shore) * (1.0f - fade)) * (1.0f - fade)) * detail) * sunLit) * 0.819999992847442626953125f) * skyLevel;
    water += (float3(0.189999997615814208984375f, 0.2599999904632568359375f, 0.20999999344348907470703125f) * bottomLight);
    water *= (1.0f + (grain * 0.7400000095367431640625f));
    float far_ = smoothstep(8.0f, 160.0f, distanceToEye);
    float3 bounced = reflect(-view, normal);
    float align = max(dot(bounced, astroDirection), 0.0f);
    float road = pow(align, lerp(15.0f, 3.5f, far_)) * lerp(0.4199999868869781494140625f, 0.7200000286102294921875f, far_);
    float halo = (pow(align, 1.60000002384185791015625f) * 0.12999999523162841796875f) * far_;
    float sparkles = pow(align, lerp(480.0f, 85.0f, far_)) * lerp(1.2000000476837158203125f, 1.7999999523162841796875f, far_);
    float low = 1.0f - smoothstep(0.3499999940395355224609375f, 0.89999997615814208984375f, astroDirection.y);
    float glint = (((((road + halo) * (0.449999988079071044921875f + (0.550000011920928955078125f * low))) + sparkles) * shore) * sunLit) * astroStrength;
    glint = clamp(glint, 0.0f, 0.949999988079071044921875f);
    float sunFace = dot(normal, astroDirection);
    water *= (1.0f + (((clamp((sunFace * 1.60000002384185791015625f) - 0.1500000059604644775390625f, -0.5f, 0.800000011920928955078125f) * 0.319999992847442626953125f) * sunLit) * astroStrength));
    float absorption = ((0.180000007152557373046875f + (0.63999998569488525390625f * fade)) * shore) * lerp(0.449999988079071044921875f, 1.0f, skyLevel);
    float tintWeight = absorption * (1.0f - reflectance);
    float alpha = tintWeight + reflectance;
    float3 color = ((water * tintWeight) + (reflected * reflectance)) / max(alpha, 0.001000000047497451305389404296875f).xxx;
    color = lerp(color, astroColor, glint.xxx);
    alpha += ((1.0f - alpha) * glint);
    bool _1112 = gx_waterFlags.x != 0;
    bool _1118;
    if (_1112)
    {
        _1118 = gx_waterFlags.y != 0;
    }
    else
    {
        _1118 = _1112;
    }
    if (_1118)
    {
        float2 bend = clamp(slope * 0.0089999996125698089599609375f, (-0.008000000379979610443115234375f).xx, 0.008000000379979610443115234375f.xx) * shore;
        float3 bed = waterBackground.Sample(_waterBackground_sampler, screen + bend).xyz;
        float3 dye = lerp(1.0f.xxx, lerp(float3(0.819999992847442626953125f, 0.939999997615814208984375f, 0.9900000095367431640625f), lerp(float3(0.819999992847442626953125f, 0.939999997615814208984375f, 0.9900000095367431640625f), deepTint, 0.7200000286102294921875f.xxx), fade.xxx), skyLevel.xxx);
        float3 clearBed = (bed * dye) * ((1.0f + (bottomLight * 0.4000000059604644775390625f)) + (grain * 0.7400000095367431640625f));
        float3 transmitted = lerp(clearBed, deepTint, (fade * lerp(0.20000000298023223876953125f, 0.7799999713897705078125f, skyLevel)).xxx);
        color = lerp(transmitted, reflected, reflectance.xxx);
        color = lerp(color, astroColor, glint.xxx);
        alpha = shore;
    }
    else
    {
        if (gx_waterFlags.x != 0)
        {
            float3 dye_1 = lerp(1.0f.xxx, lerp(float3(0.819999992847442626953125f, 0.939999997615814208984375f, 0.9900000095367431640625f), lerp(float3(0.819999992847442626953125f, 0.939999997615814208984375f, 0.9900000095367431640625f), deepTint, 0.7200000286102294921875f.xxx), fade.xxx), skyLevel.xxx);
            float gain = dot(dye_1, 0.33329999446868896484375f.xxx) * ((1.0f + (bottomLight * 0.4000000059604644775390625f)) + (grain * 0.7400000095367431640625f));
            float murk = fade * lerp(0.20000000298023223876953125f, 0.7799999713897705078125f, skyLevel);
            float keep = min((((1.0f - murk) * (1.0f - reflectance)) * (1.0f - glint)) * gain, 1.0f);
            float3 shown = ((((deepTint * murk) * (1.0f - reflectance)) + (reflected * reflectance)) * (1.0f - glint)) + (astroColor * glint);
            keep = 1.0f - (shore * (1.0f - keep));
            alpha = 1.0f - keep;
            color = (shown * shore) / max(alpha, 0.001000000047497451305389404296875f).xxx;
        }
    }
    float washDepth = depth + (dot(swell, float2(0.4799999892711639404296875f, 0.2599999904632568359375f)) * swellFade);
    float wash = 1.0f - smoothstep(0.04500000178813934326171875f, 0.25f, abs(washDepth - 0.2800000011920928955078125f));
    float breaks = smoothstep(-0.0900000035762786865234375f, 0.17000000178813934326171875f, (first.x + second.y) + (swell.x * 0.550000011920928955078125f));
    float foam = ((wash * breaks) * shore) * detail;
    float3 foamColor = lerp(float3(0.85000002384185791015625f, 0.930000007152557373046875f, 0.949999988079071044921875f), reflected, 0.23999999463558197021484375f.xxx);
    color = lerp(color, foamColor, ((foam * 0.4000000059604644775390625f) * lerp(0.37999999523162841796875f, 1.0f, skyLevel)).xxx);
    alpha = max(alpha, (foam * 0.4799999892711639404296875f) * skyLevel);
    return float4(clamp(color, 0.0f.xxx, 1.0f.xxx), alpha);
}

float3 daylight(float3 c)
{
    float3 _120;
    if (gx_dayLight.w > 0.0f)
    {
        _120 = (c * gx_dayLight.xyz) + (gx_dayLift.xyz * (1.0f.xxx - clamp(c, 0.0f.xxx, 1.0f.xxx)));
    }
    else
    {
        _120 = c;
    }
    return _120;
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
    int _1358;
    spvTextureSize(tex, 0u, _1358);
    float levels = float(int(_1358));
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

float4 richTerrain(Texture2D<float4> tex, SamplerState _tex_sampler, float2 uv, float alpha, float cut, float far)
{
    if (alpha <= cut)
    {
        return float4(0.0f, 0.0f, 0.0f, alpha);
    }
    float2 param = uv;
    float3 param_1 = tex.SampleBias(_tex_sampler, uv, -0.699999988079071044921875f).xyz;
    float param_2 = alpha;
    float param_3 = far;
    float4 _1488 = richShade(tex, _tex_sampler, param, param_1, param_2, param_3);
    return _1488;
}

bool terrainLayerEnabled(float2 worldXZ, uint layerBit)
{
    if (layerBit == 0u)
    {
        return true;
    }
    uint _2263_dummy_parameter;
    int2 block = clamp(int2(worldXZ / 32.0f.xx), int2(0, 0), int2(spvTextureSize(terrainLayerBlocks, uint(0), _2263_dummy_parameter)) - int2(1, 1));
    return (terrainLayerBlocks.Load(int3(block, 0)).x & layerBit) != 0u;
}

void frag_main()
{
    bool _2284 = int(gx_materialFlags.x) == 0;
    bool _2292;
    if (!_2284)
    {
        _2292 = int(gx_materialFlags.x) == 1;
    }
    else
    {
        _2292 = _2284;
    }
    bool _2301;
    if (!_2292)
    {
        _2301 = int(gx_materialFlags.x) == 4;
    }
    else
    {
        _2301 = _2292;
    }
    bool _2309;
    if (!_2301)
    {
        _2309 = int(gx_materialFlags.x) == 9;
    }
    else
    {
        _2309 = _2301;
    }
    bool _2317;
    if (!_2309)
    {
        _2317 = int(gx_materialFlags.x) == 10;
    }
    else
    {
        _2317 = _2309;
    }
    bool receivesSun = _2317;
    float2 receiverSlope = 0.0f.xx;
    bool _2340;
    if (!receivesSun)
    {
        bool _2327 = int(gx_materialFlags.x) == 6;
        bool _2333;
        if (_2327)
        {
            _2333 = gx_sunParams.w > 0.0f;
        }
        else
        {
            _2333 = _2327;
        }
        bool _2339;
        if (_2333)
        {
            _2339 = gx_waterFlags.z == 0;
        }
        else
        {
            _2339 = _2333;
        }
        _2340 = _2339;
    }
    else
    {
        _2340 = receivesSun;
    }
    if (_2340)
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
        bool _2369 = gx_fogTileAlpha.w >= 0.0f;
        bool _2381;
        if (_2369)
        {
            _2381 = tex0.Sample(_tex0_sampler, vUV).w <= gx_fogTileAlpha.w;
        }
        else
        {
            _2381 = _2369;
        }
        if (_2381)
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
        bool _2427 = gx_fogTileAlpha.w >= 0.0f;
        bool _2438;
        if (_2427)
        {
            _2438 = tex1.Sample(_tex1_sampler, vUV).w <= gx_fogTileAlpha.w;
        }
        else
        {
            _2438 = _2427;
        }
        if (_2438)
        {
            discard;
        }
        float2 uv = ((vProjection.xy / vProjection.w.xx) * 0.5f) + 0.5f.xx;
        bool _2455 = any(bool2(uv.x < 0.0f.xx.x, uv.y < 0.0f.xx.y));
        bool _2462;
        if (!_2455)
        {
            _2462 = any(bool2(uv.x > 1.0f.xx.x, uv.y > 1.0f.xx.y));
        }
        else
        {
            _2462 = _2455;
        }
        if (_2462)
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
        float2 _2510 = abs(vUV2 - gx_color.xy);
        bool _2515 = any(bool2(_2510.x > gx_color.zw.x, _2510.y > gx_color.zw.y));
        bool _2522;
        if (!_2515)
        {
            _2522 = vProjection.w <= 0.0f;
        }
        else
        {
            _2522 = _2515;
        }
        if (_2522)
        {
            discard;
        }
        float2 uv_1 = ((vProjection.xy / vProjection.w.xx) * float2(9.80000019073486328125f, -9.80000019073486328125f)) + 0.5f.xx;
        bool _2541 = any(bool2(uv_1.x < 0.0f.xx.x, uv_1.y < 0.0f.xx.y));
        bool _2548;
        if (!_2541)
        {
            _2548 = any(bool2(uv_1.x > 1.0f.xx.x, uv_1.y > 1.0f.xx.y));
        }
        else
        {
            _2548 = _2541;
        }
        if (_2548)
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
    float _2584;
    if (int(gx_materialFlags.x) == 10)
    {
        _2584 = max(gx_uvTimeFade.w, vEffectColor.x);
    }
    else
    {
        _2584 = gx_uvTimeFade.w;
    }
    float fade = _2584;
    if (fade > 0.0f)
    {
        int2 pixel = int2(gl_FragCoord.xy) & int2(3, 3);
        float threshold = (float(_2610[(pixel.y * 4) + pixel.x]) + 0.5f) / 16.0f;
        if ((1.0f - fade) <= threshold)
        {
            discard;
        }
    }
    float4 c;
    if (int(gx_materialFlags.x) == 7)
    {
        float _2641;
        if (gx_fogTileAlpha.w < 0.0f)
        {
            _2641 = 1.0f;
        }
        else
        {
            _2641 = tex0.Sample(_tex0_sampler, vUV).w;
        }
        float a_1 = _2641;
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
            bool _2680 = int(gx_materialFlags.x) == 6;
            bool _2686;
            if (_2680)
            {
                _2686 = gx_sunParams.w > 0.0f;
            }
            else
            {
                _2686 = _2680;
            }
            bool _2692;
            if (_2686)
            {
                _2692 = gx_waterFlags.z == 0;
            }
            else
            {
                _2692 = _2686;
            }
            if (_2692)
            {
                float2 spot = float2(vUV2.x, -vUV2.y);
                uint _2705_dummy_parameter;
                float side = float(int2(spvTextureSize(tex1, uint(0), _2705_dummy_parameter)).x);
                float4 bed = tex1.SampleLevel(_tex1_sampler, (((spot / gx_uvTimeFade.x.xx) * (side - 1.0f)) + 0.5f.xx) / side.xx, 0.0f);
                float depth = bed.x * 8.0f;
                float2 screen = (gl_FragCoord.xy - gx_reflectionViewport.xy) / max(gx_reflectionViewport.zw, 1.0f.xx);
                float4 param_3 = vSun;
                float2 param_4 = receiverSlope;
                float2 param_5 = spot;
                float3 param_6 = vEffectColor.xyz;
                float param_7 = depth;
                float3 param_8 = bed.yzw;
                float2 param_9 = vUV2 / gx_fogTileAlpha.z.xx;
                float param_10 = gx_uvTimeFade.z;
                float2 param_11 = screen;
                float param_12 = sunVisibility(param_3, param_4);
                float4 _2767 = realisticWater(param_5, param_6, param_7, param_8, param_9, param_10, param_11, param_12);
                c = _2767;
                float3 param_13 = c.xyz;
                float3 _2771 = daylight(param_13);
                c.x = _2771.x;
                c.y = _2771.y;
                c.z = _2771.z;
                if (gx_fogTileAlpha.y > gx_fogTileAlpha.x)
                {
                    float4 _2788 = c;
                    float3 _2802 = lerp(gx_fog.xyz, _2788.xyz, clamp((gx_fogTileAlpha.y - vDepth) / (gx_fogTileAlpha.y - gx_fogTileAlpha.x), 0.0f, 1.0f).xxx);
                    c.x = _2802.x;
                    c.y = _2802.y;
                    c.z = _2802.z;
                }
                frag = c;
                return;
            }
            else
            {
                if (int(gx_materialFlags.x) == 6)
                {
                    c = tex0.Sample(_tex0_sampler, vUV2 / gx_fogTileAlpha.z.xx) * gx_color;
                    if (gx_waterFlags.x != 0)
                    {
                        float2 uv_2 = (gl_FragCoord.xy - gx_reflectionViewport.xy) / gx_reflectionViewport.zw;
                        if (gx_waterFlags.y != 0)
                        {
                            float2 base = vUV2 * 0.48828125f;
                            float2 n = waterNormalA.Sample(_waterNormalA_sampler, (base * 0.1500000059604644775390625f) + float2(0.0f, gx_uvTimeFade.z * 0.04500000178813934326171875f)).xy * 0.64999997615814208984375f;
                            n += (waterNormalA.Sample(_waterNormalA_sampler, (base * 0.17000000178813934326171875f) + float2(0.0f, gx_uvTimeFade.z * 0.014999999664723873138427734375f)).xy * 0.449999988079071044921875f);
                            n += (waterNormalB.Sample(_waterNormalB_sampler, (base * 0.5f) + float2(0.0f, gx_uvTimeFade.z * 0.0900000035762786865234375f)).xy * 0.1599999964237213134765625f);
                            n += (waterNormalB.Sample(_waterNormalB_sampler, (base * 0.550000011920928955078125f) + float2(0.0f, gx_uvTimeFade.z * 0.02999999932944774627685546875f)).xy * 0.14000000059604644775390625f);
                            n -= 0.699999988079071044921875f.xx;
                            float divisor = max(vDepth, 0.100000001490116119384765625f);
                            float2 reflectedUV = uv_2 + ((n + float2(0.0f, -0.25f)) * ((-0.12800000607967376708984375f) / divisor));
                            float2 refractedUV = uv_2 + (n * (0.070000000298023223876953125f / divisor));
                            float3 water;
                            if (gx_waterFlags.z != 0)
                            {
                                water = waterReflection.Sample(_waterReflection_sampler, refractedUV).xyz;
                            }
                            else
                            {
                                float3 refraction = waterBackground.Sample(_waterBackground_sampler, refractedUV).xyz;
                                float3 reflection = waterReflection.Sample(_waterReflection_sampler, reflectedUV).xyz;
                                float3 combined = lerp(refraction, reflection, 0.5f.xxx);
                                water = mad(float3(0.25f, 0.62000000476837158203125f, 0.4000000059604644775390625f) - combined, 0.0500000007450580596923828125f.xxx, combined);
                            }
                            float4 _2963 = c;
                            float3 _2967 = lerp(_2963.xyz, water, 0.5f.xxx);
                            c.x = _2967.x;
                            c.y = _2967.y;
                            c.z = _2967.z;
                        }
                        else
                        {
                            float4 _2975 = c;
                            float4 _2979 = waterReflection.Sample(_waterReflection_sampler, uv_2);
                            float3 _2986 = lerp(_2975.xyz, _2979.xyz, ((gx_waterFlags.z != 0) ? 0.5f : 0.100000001490116119384765625f).xxx);
                            c.x = _2986.x;
                            c.y = _2986.y;
                            c.z = _2986.z;
                        }
                    }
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
                            float mask = tex0.Sample(_tex0_sampler, vUV).w;
                            if (gx_sunParams.w > 0.0f)
                            {
                                float2 param_14 = vUV2 / gx_fogTileAlpha.z.xx;
                                float param_15 = mask;
                                float param_16 = gx_fogTileAlpha.w;
                                float param_17 = vDepth;
                                c = richTerrain(tex1, _tex1_sampler, param_14, param_15, param_16, param_17);
                            }
                            else
                            {
                                c = float4(tex1.Sample(_tex1_sampler, vUV2 / gx_fogTileAlpha.z.xx).xyz, mask);
                            }
                            if (int(gx_materialFlags.z) != 0)
                            {
                                float4 _3058 = c;
                                float3 _3060 = _3058.xyz * terrainLight.Sample(_terrainLight_sampler, vUV).xyz;
                                c.x = _3060.x;
                                c.y = _3060.y;
                                c.z = _3060.z;
                            }
                            float2 param_18 = vUV2;
                            uint param_19 = gx_materialFlags.w;
                            if (!terrainLayerEnabled(param_18, param_19))
                            {
                                discard;
                            }
                        }
                        else
                        {
                            if (int(gx_materialFlags.x) == 4)
                            {
                                c = tex0.Sample(_tex0_sampler, vUV);
                                float4 _3091 = c;
                                float3 _3093 = _3091.xyz * tex1.Sample(_tex1_sampler, vUV2).xyz;
                                c.x = _3093.x;
                                c.y = _3093.y;
                                c.z = _3093.z;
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
                                        float4 _3142 = c;
                                        float3 _3144 = _3142.xyz * vDiffuse;
                                        c.x = _3144.x;
                                        c.y = _3144.y;
                                        c.z = _3144.z;
                                    }
                                }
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
    bool _3171 = int(gx_materialFlags.x) == 9;
    bool _3179;
    if (!_3171)
    {
        _3179 = int(gx_materialFlags.x) == 10;
    }
    else
    {
        _3179 = _3171;
    }
    if (_3179)
    {
        float _3186;
        if (int(gx_materialFlags.x) == 9)
        {
            _3186 = gx_color.w;
        }
        else
        {
            _3186 = vEffectColor.w;
        }
        c.w = _3186;
    }
    if (receivesSun)
    {
        float4 param_20 = vSun;
        float2 param_21 = receiverSlope;
        float visibility = sunVisibility(param_20, param_21);
        if ((int(gx_materialFlags.y) & 2) != 0)
        {
            float _3217;
            if (int(gx_materialFlags.x) == 10)
            {
                _3217 = vEffectColor.y;
            }
            else
            {
                float _3228;
                if ((int(gx_materialFlags.y) & 1) != 0)
                {
                    _3228 = gx_lightAmbient.w;
                }
                else
                {
                    _3228 = 1.0f;
                }
                _3217 = _3228;
            }
            float fill = _3217;
            float direct = max(vDiffuse - fill, 0.0f);
            visibility = 1.0f - (((1.0f - visibility) * direct) / max(vDiffuse, 0.001000000047497451305389404296875f));
        }
        float3 param_22 = c.xyz * visibility;
        float3 _3254 = daylight(param_22);
        c.x = _3254.x;
        c.y = _3254.y;
        c.z = _3254.z;
    }
    else
    {
        if (int(gx_materialFlags.x) == 6)
        {
            float3 param_23 = c.xyz;
            float3 _3271 = daylight(param_23);
            c.x = _3271.x;
            c.y = _3271.y;
            c.z = _3271.z;
        }
    }
    if (gx_fogTileAlpha.y > gx_fogTileAlpha.x)
    {
        float f = clamp((gx_fogTileAlpha.y - vDepth) / (gx_fogTileAlpha.y - gx_fogTileAlpha.x), 0.0f, 1.0f);
        float4 _3300 = c;
        float3 _3304 = lerp(gx_fog.xyz, _3300.xyz, f.xxx);
        c.x = _3304.x;
        c.y = _3304.y;
        c.z = _3304.z;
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
