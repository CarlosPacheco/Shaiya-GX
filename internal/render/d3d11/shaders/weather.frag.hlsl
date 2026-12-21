static const float _620[3] = { 0.89999997615814208984375f, 2.2000000476837158203125f, 5.5f };
static const float _1488[3] = { 3.5f, 8.0f, 17.0f };

cbuffer Weather
{
    float4 w_right : packoffset(c0);
    float4 w_up : packoffset(c1);
    float4 w_forward : packoffset(c2);
    float4 w_eye : packoffset(c3);
    float4 w_amount : packoffset(c4);
    float4 w_haze : packoffset(c5);
    float4 w_extra : packoffset(c6);
    float4 w_sun : packoffset(c7);
};

Texture2D<float4> depthTexture : register(t1);
SamplerState _depthTexture_sampler : register(s1);
Texture2D<float4> layerTexture : register(t2);
SamplerState _layerTexture_sampler : register(s2);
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

static int2 size;

float mod(float x, float y)
{
    return x - y * floor(x / y);
}

float2 mod(float2 x, float2 y)
{
    return x - y * floor(x / y);
}

float3 mod(float3 x, float3 y)
{
    return x - y * floor(x / y);
}

float4 mod(float4 x, float4 y)
{
    return x - y * floor(x / y);
}

uint2 spvTextureSize(Texture2D<float4> Tex, uint Level, out uint Param)
{
    uint2 ret;
    Tex.GetDimensions(Level, ret.x, ret.y, Param);
    return ret;
}

float3 viewAt(inout int2 p)
{
    p = clamp(p, int2(0, 0), size - int2(1, 1));
    float d = depthTexture.Load(int3(p, 0)).x;
    float near_ = w_up.w;
    float far_ = w_extra.x;
    float _202;
    if (d > 0.0f)
    {
        _202 = (near_ * far_) / ((d * (far_ - near_)) + near_);
    }
    else
    {
        _202 = 100000.0f;
    }
    float z = _202;
    float2 ndc = (((float2(p) + 0.5f.xx) / float2(size)) * 2.0f) - 1.0f.xx;
    return float3((((ndc.x * float(size.x)) / float(size.y)) * w_right.w) * z, (ndc.y * w_right.w) * z, z);
}

float3 toWorld(float3 v)
{
    return ((w_right.xyz * v.x) + (w_up.xyz * v.y)) + (w_forward.xyz * v.z);
}

float hash(float2 p)
{
    float3 q = frac(p.xyx * 0.103100001811981201171875f);
    q += dot(q, q.yzx + 33.3300018310546875f.xxx).xxx;
    return frac((q.x + q.y) * q.z);
}

float snowfall(float3 dir, float distance_, float pixel)
{
    float time = w_forward.w;
    float3 eye = w_eye.xyz;
    float total = 0.0f;
    for (int layer = 0; layer < 3; layer++)
    {
        float cs = _620[layer];
        int first = (layer == 0) ? 0 : 2;
        for (int k = 0; k < 6; k++)
        {
            float t = (float(k + first) + 0.5f) * cs;
            if ((t > distance_) || (t > 26.0f))
            {
                break;
            }
            float3 cell = floor(((eye + (dir * t)) - (float3(2.2000000476837158203125f, -1.2999999523162841796875f, 0.89999997615814208984375f) * time)) / cs.xxx);
            float2 param = float2(cell.x + (cell.y * 57.0f), cell.z + (float(layer) * 131.0f));
            float seed = hash(param);
            if (seed > 0.920000016689300537109375f)
            {
                continue;
            }
            float2 param_1 = cell.xz + 3.0f.xx;
            float2 param_2 = cell.yx + 8.0f.xx;
            float2 param_3 = cell.zy + 13.0f.xx;
            float3 jitter = float3(hash(param_1), hash(param_2), hash(param_3));
            float3 flake = ((cell + 0.1500000059604644775390625f.xxx) + (jitter * 0.699999988079071044921875f)) * cs;
            flake.x += ((sin((time * (0.800000011920928955078125f + seed)) + (seed * 40.0f)) * 0.119999997317790985107421875f) * cs);
            float3 away = (flake + (float3(2.2000000476837158203125f, -1.2999999523162841796875f, 0.89999997615814208984375f) * time)) - eye;
            float along = dot(away, dir);
            if (along < 0.20000000298023223876953125f)
            {
                continue;
            }
            float perp = length(away - (dir * along));
            float r = max(cs * (0.010999999940395355224609375f + (0.0089999996125698089599609375f * seed)), (along * pixel) * 0.60000002384185791015625f);
            float soft = 1.0f - smoothstep(0.0f, r, perp);
            soft *= soft;
            float strength = (1.0f - smoothstep(6.0f, 26.0f, along)) * (0.449999988079071044921875f + (0.4000000059604644775390625f * seed));
            total += ((soft * strength) * 0.800000011920928955078125f);
        }
    }
    return total;
}

float curtain(float3 dir, float radius, float layer, float pixel, bool snow)
{
    float time = w_forward.w;
    float flat_ = max(length(dir.xz), 0.20000000298023223876953125f);
    float bearing = atan2(dir.x, dir.z);
    float2 at = float2(bearing * radius, w_eye.y + ((dir.y / flat_) * radius));
    float2 cellSize = snow ? float2(0.550000011920928955078125f, 0.60000002384185791015625f) : float2(0.550000011920928955078125f, 4.19999980926513671875f);
    float columns = floor((6.283185482025146484375f * radius) / cellSize.x);
    cellSize.x = (6.283185482025146484375f * radius) / columns;
    float _857;
    if (snow)
    {
        _857 = (time * (1.5f + (layer * 0.25f))) + (sin((time * 0.4000000059604644775390625f) + layer) * 0.5f);
    }
    else
    {
        _857 = at.y * 0.070000000298023223876953125f;
    }
    at.x += _857;
    float _885;
    if (snow)
    {
        _885 = 1.10000002384185791015625f + (layer * 0.119999997317790985107421875f);
    }
    else
    {
        _885 = 15.0f + layer;
    }
    at.y += (time * _885);
    float column = mod(floor(at.x / cellSize.x), columns);
    float2 param = float2(column, layer);
    at.y += (hash(param) * cellSize.y);
    float2 cell = float2(column, floor(at.y / cellSize.y));
    float2 local = float2(frac(at.x / cellSize.x), frac(at.y / cellSize.y)) * cellSize;
    float2 param_1 = cell + (layer * 71.0f).xx;
    float seed = hash(param_1);
    if (seed > (snow ? 0.699999988079071044921875f : 0.62000000476837158203125f))
    {
        return 0.0f;
    }
    float2 param_2 = cell + 5.0f.xx;
    float2 param_3 = cell + 9.0f.xx;
    float2 spot = float2(0.20000000298023223876953125f + (0.60000002384185791015625f * hash(param_2)), 0.25f + (0.5f * hash(param_3))) * cellSize;
    if (!snow)
    {
        float2 param_4 = cell + 9.0f.xx;
        spot.y = hash(param_4) * (cellSize.y - 1.89999997615814208984375f);
    }
    if (snow)
    {
        spot.x += (sin((time * (0.800000011920928955078125f + seed)) + (seed * 40.0f)) * 0.0900000035762786865234375f);
        float r = max(0.017999999225139617919921875f + (seed * 0.02500000037252902984619140625f), pixel * 0.800000011920928955078125f);
        return 1.0f - smoothstep(r * 0.300000011920928955078125f, r, length(local - spot));
    }
    float length_ = 0.800000011920928955078125f + (seed * 1.7000000476837158203125f);
    float halfWidth = max(0.007000000216066837310791015625f, pixel * 1.10000002384185791015625f);
    float across = 1.0f - smoothstep(0.0f, halfWidth, abs(local.x - spot.x));
    float along = (local.y - spot.y) / length_;
    if ((along < 0.0f) || (along > 1.0f))
    {
        return 0.0f;
    }
    float tail = (smoothstep(0.0f, 0.119999997317790985107421875f, along) * (1.0f - along)) * (1.0f - along);
    float2 param_5 = cell + 3.0f.xx;
    return (across * tail) * (0.75f + (0.449999988079071044921875f * hash(param_5)));
}

float precipitation(float3 dir, float distance_, bool snow)
{
    if (w_amount.x <= 0.0f)
    {
        return 0.0f;
    }
    float pixel = (4.0f * w_right.w) / float(size.y);
    float steep = 1.0f - smoothstep(0.75f, 0.949999988079071044921875f, abs(dir.y));
    if (snow)
    {
        float3 param = dir;
        float param_1 = distance_;
        float param_2 = pixel;
        return (clamp(snowfall(param, param_1, param_2), 0.0f, 1.0f) * w_amount.x) * steep;
    }
    float total = 0.0f;
    for (int i = 0; i < 3; i++)
    {
        if ((_1488[i] / max(length(dir.xz), 0.20000000298023223876953125f)) > distance_)
        {
            break;
        }
        float3 param_3 = dir;
        float param_4 = _1488[i];
        float param_5 = float(i);
        float param_6 = (pixel * _1488[i]) * 0.60000002384185791015625f;
        bool param_7 = snow;
        total += (curtain(param_3, param_4, param_5, param_6, param_7) * (1.0f - (float(i) * 0.20000000298023223876953125f)));
    }
    return (clamp(total, 0.0f, 1.0f) * w_amount.x) * steep;
}

float4 upsampleLayer(int2 p)
{
    uint _1667_dummy_parameter;
    int2 half_ = int2(spvTextureSize(layerTexture, uint(0), _1667_dummy_parameter));
    float2 at = ((float2(p) + 0.5f.xx) * 0.5f) - 0.5f.xx;
    int2 base = int2(floor(at));
    float2 f = at - float2(base);
    int2 param = p;
    float3 _1688 = viewAt(param);
    float z0 = _1688.z;
    float4 sum = 0.0f.xxxx;
    float total = 0.0f;
    float _1736;
    float _1749;
    for (int i = 0; i < 4; i++)
    {
        int2 o = int2(i & 1, i >> 1);
        int2 q = clamp(base + o, int2(0, 0), half_ - int2(1, 1));
        int2 param_1 = q * int2(2, 2);
        float3 _1721 = viewAt(param_1);
        float zq = _1721.z;
        float near = abs(zq - z0) / ((0.039999999105930328369140625f * z0) + 0.0500000007450580596923828125f);
        if (o.x == 0)
        {
            _1736 = 1.0f - f.x;
        }
        else
        {
            _1736 = f.x;
        }
        if (o.y == 0)
        {
            _1749 = 1.0f - f.y;
        }
        else
        {
            _1749 = f.y;
        }
        float wgt = (_1736 * _1749) / (1.0f + ((near * near) * 8.0f));
        sum += (layerTexture.Load(int3(q, 0)) * wgt);
        total += wgt;
    }
    float4 _1782;
    if (total > 9.9999997473787516355514526367188e-05f)
    {
        _1782 = sum / total.xxxx;
    }
    else
    {
        _1782 = layerTexture.Load(int3(clamp(p / int2(2, 2), int2(0, 0), half_ - int2(1, 1)), 0));
    }
    return _1782;
}

float3 along(int2 p, float3 v, int2 axis)
{
    int2 param = p - axis;
    float3 _1153 = viewAt(param);
    float3 before = v - _1153;
    int2 param_1 = p + axis;
    float3 _1160 = viewAt(param_1);
    float3 after = _1160 - v;
    return (abs(before.z) < abs(after.z)) ? before : after;
}

float _noise(float2 p)
{
    float2 i = floor(p);
    float2 f = frac(p);
    f = (f * f) * (3.0f.xx - (f * 2.0f));
    float2 param = i;
    float2 param_1 = i + float2(1.0f, 0.0f);
    float2 param_2 = i + float2(0.0f, 1.0f);
    float2 param_3 = i + 1.0f.xx;
    return lerp(lerp(hash(param), hash(param_1), f.x), lerp(hash(param_2), hash(param_3), f.x), f.y);
}

float patchNoise(inout float2 p)
{
    float2 param = p * 0.310000002384185791015625f;
    float2 param_1 = (p * 0.310000002384185791015625f) + 7.0f.xx;
    p += ((float2(_noise(param), _noise(param_1)) - 0.5f.xx) * 3.2000000476837158203125f);
    float amp = 0.5f;
    float sum = 0.0f;
    for (int i = 0; i < 3; i++)
    {
        float2 param_2 = p;
        sum += (amp * _noise(param_2));
        p = (mul(p, float2x2(float2(0.800000011920928955078125f, 0.60000002384185791015625f), float2(-0.60000002384185791015625f, 0.800000011920928955078125f))) * 2.0299999713897705078125f) + 17.0f.xx;
        amp *= 0.5f;
    }
    return sum / 0.875f;
}

float ripples(float2 at, float time)
{
    float2 cell = floor(at);
    float2 param = cell;
    float phase = frac((time * 1.89999997615814208984375f) + hash(param));
    float2 param_1 = cell + 17.0f.xx;
    float2 param_2 = cell + 43.0f.xx;
    float2 centre = (float2(hash(param_1), hash(param_2)) * 0.5f) + 0.25f.xx;
    float r = length((at - cell) - centre);
    float ring = abs(r - (phase * 0.319999992847442626953125f));
    float inner = abs(r - (phase * 0.20000000298023223876953125f));
    float rings = (1.0f - smoothstep(0.01200000010430812835693359375f, 0.0599999986588954925537109375f, ring)) + (0.5f * (1.0f - smoothstep(0.00999999977648258209228515625f, 0.04500000178813934326171875f, inner)));
    return (rings * (1.0f - phase)) * (1.0f - (phase * 0.60000002384185791015625f));
}

float3 settle(inout float3 c, int2 p, float3 v, bool snow)
{
    float settled = w_amount.y;
    bool _1180 = settled <= 0.0f;
    bool _1188;
    if (!_1180)
    {
        _1188 = v.z > 140.0f;
    }
    else
    {
        _1188 = _1180;
    }
    if (_1188)
    {
        return c;
    }
    int2 param = p;
    float3 param_1 = v;
    int2 param_2 = int2(1, 0);
    float3 _dx = along(param, param_1, param_2);
    int2 param_3 = p;
    float3 param_4 = v;
    int2 param_5 = int2(0, 1);
    float3 dy = along(param_3, param_4, param_5);
    float edge = max(abs(_dx.z), abs(dy.z)) / max(v.z, 0.100000001490116119384765625f);
    float sure = 1.0f - smoothstep(0.0500000007450580596923828125f, 0.1599999964237213134765625f, edge);
    float3 param_6 = cross(_dx, dy);
    float3 n = normalize(toWorld(param_6));
    float3 param_7 = v;
    float3 ray = normalize(toWorld(param_7));
    if (dot(n, ray) > 0.0f)
    {
        n = -n;
    }
    float range_ = 1.0f - smoothstep(60.0f, 130.0f, v.z);
    float3 param_8 = v;
    float3 at = w_eye.xyz + toWorld(param_8);
    float luma = dot(c, float3(0.2125999927520751953125f, 0.715200006961822509765625f, 0.072200000286102294921875f));
    if (snow)
    {
        float up = (smoothstep(0.3499999940395355224609375f, 0.89999997615814208984375f, n.y) * sure) * range_;
        float2 param_9 = at.xz * 0.17000000178813934326171875f;
        float _1285 = patchNoise(param_9);
        float patches = _1285;
        float catch_ = (patches * 0.87999999523162841796875f) + (clamp(luma * 1.2000000476837158203125f, 0.0f, 1.0f) * 0.119999997317790985107421875f);
        float cover = up * smoothstep(0.920000016689300537109375f - (settled * 0.550000011920928955078125f), 1.12000000476837158203125f - (settled * 0.25f), catch_);
        float3 white = float3(0.800000011920928955078125f, 0.85000002384185791015625f, 0.930000007152557373046875f) * (0.660000026226043701171875f + (0.4000000059604644775390625f * luma));
        return lerp(c, white, (cover * 0.87999999523162841796875f).xxx);
    }
    float wet = settled * range_;
    float flat_ = smoothstep(0.550000011920928955078125f, 0.89999997615814208984375f, n.y) * sure;
    c *= (1.0f - (0.23999999463558197021484375f * wet));
    float2 param_10 = at.xz * 0.070000000298023223876953125f;
    float _1344 = patchNoise(param_10);
    float pools = _1344;
    float puddle = ((smoothstep(0.64999997615814208984375f, 0.800000011920928955078125f, pools) * flat_) * wet) * smoothstep(0.3499999940395355224609375f, 1.0f, settled);
    float graze = pow(1.0f - clamp(-ray.y, 0.0f, 1.0f), 3.0f);
    float3 sky = ((w_haze.xyz * 1.10000002384185791015625f) + float3(0.039999999105930328369140625f, 0.0500000007450580596923828125f, 0.070000000298023223876953125f)) + (w_amount.z * 0.5f).xxx;
    c *= (1.0f - (0.14000000059604644775390625f * puddle));
    c = lerp(c, sky * (0.550000011920928955078125f + (0.3499999940395355224609375f * luma)), (puddle * (0.07999999821186065673828125f + (0.300000011920928955078125f * graze))).xxx);
    bool _1398 = w_amount.x > 0.0f;
    bool _1404;
    if (_1398)
    {
        _1404 = v.z < 40.0f;
    }
    else
    {
        _1404 = _1398;
    }
    if (_1404)
    {
        float2 param_11 = at.xz * 1.5f;
        float param_12 = w_forward.w;
        c += (((((ripples(param_11, param_12) * smoothstep(0.0f, 0.60000002384185791015625f, puddle)) * w_amount.x) * (1.0f - smoothstep(12.0f, 40.0f, v.z))) * (0.20000000298023223876953125f + (0.25f * graze))) * (0.60000002384185791015625f + (0.800000011920928955078125f * luma))).xxx;
    }
    return c;
}

float3 lightning(float3 dir, float strength)
{
    bool _358 = strength <= 0.0f;
    bool _365;
    if (!_358)
    {
        _365 = dir.y < 0.0f;
    }
    else
    {
        _365 = _358;
    }
    if (_365)
    {
        return 0.0f.xxx;
    }
    float bearing = ((frac(w_eye.w) / 0.38999998569488525390625f) * 6.283185482025146484375f) - 3.1415927410125732421875f;
    float x = atan2(sin(atan2(dir.x, dir.z) - bearing), cos(atan2(dir.x, dir.z) - bearing));
    float y = dir.y;
    float seed = bearing * 3.099999904632568359375f;
    float2 param = float2(y * 8.0f, seed);
    float2 param_1 = float2(y * 21.0f, seed + 9.0f);
    float2 param_2 = float2(y * 3.0f, seed + 4.0f);
    float jag = (((_noise(param) - 0.5f) * 0.1500000059604644775390625f) + ((_noise(param_1) - 0.5f) * 0.0500000007450580596923828125f)) + ((_noise(param_2) - 0.5f) * 0.2199999988079071044921875f);
    float reach = smoothstep(0.0f, 0.0500000007450580596923828125f, y) * (1.0f - smoothstep(0.62000000476837158203125f, 0.86000001430511474609375f, y));
    float d = abs(x - jag);
    float core = exp(((-d) * d) / 5.9999998484272509813308715820312e-05f) * reach;
    float glow = exp(((-d) * d) / 0.0040000001899898052215576171875f) * reach;
    float2 param_3 = float2(seed, 3.0f);
    float forkAt = 0.300000011920928955078125f + (0.100000001490116119384765625f * hash(param_3));
    float2 param_4 = float2(seed, 5.0f);
    float side = (hash(param_4) > 0.5f) ? 1.0f : (-1.0f);
    float branch = max(y - forkAt, 0.0f);
    float2 param_5 = float2(forkAt * 8.0f, seed);
    float2 param_6 = float2(y * 17.0f, seed + 2.0f);
    float db = abs(((x - ((_noise(param_5) - 0.5f) * 0.1500000059604644775390625f)) - ((side * branch) * 0.89999997615814208984375f)) - ((_noise(param_6) - 0.5f) * 0.0500000007450580596923828125f));
    float fork = ((exp(((-db) * db) / 4.9999998736893758177757263183594e-05f) * smoothstep(0.0f, 0.02999999932944774627685546875f, branch)) * (1.0f - smoothstep(0.0500000007450580596923828125f, 0.2199999988079071044921875f, branch))) * reach;
    float2 param_7 = float2(x * 5.0f, (y * 9.0f) + seed);
    float cloud = (exp(((-x) * x) / 0.3499999940395355224609375f) * smoothstep(0.0f, 0.5f, y + 0.20000000298023223876953125f)) * (0.4000000059604644775390625f + (0.60000002384185791015625f * _noise(param_7)));
    return (((float3(0.819999992847442626953125f, 0.87999999523162841796875f, 1.0f) * ((core * 1.39999997615814208984375f) + (fork * 0.89999997615814208984375f))) + ((float3(0.449999988079071044921875f, 0.550000011920928955078125f, 0.949999988079071044921875f) * glow) * 0.550000011920928955078125f)) + ((float3(0.3400000035762786865234375f, 0.4000000059604644775390625f, 0.62000000476837158203125f) * cloud) * 0.64999997615814208984375f)) * strength;
}

float3 volumetricFog(float3 c, int2 p, bool sky)
{
    int2 param = p;
    float3 _1545 = viewAt(param);
    float3 v = _1545;
    float3 param_1 = v;
    float3 dir = normalize(toWorld(param_1));
    float t = length(v);
    float reach = smoothstep(w_sun.w, w_sun.w + w_extra.z, t);
    if (reach <= 0.0f)
    {
        return c;
    }
    float2 drift = float2(w_forward.w * 0.550000011920928955078125f, w_forward.w * 0.20999999344348907470703125f);
    float3 at = w_eye.xyz + (dir * w_sun.w);
    float2 param_2 = (at.xz + drift) * 0.04500000178813934326171875f;
    float2 param_3 = (at.xz - (drift * 1.7000000476837158203125f)) * 0.017999999225139617919921875f;
    float banks = (_noise(param_2) * 0.60000002384185791015625f) + (_noise(param_3) * 0.4000000059604644775390625f);
    float amount = (reach * (0.2800000011920928955078125f + (0.300000011920928955078125f * banks))) * w_extra.w;
    if (sky)
    {
        amount *= (1.0f - smoothstep(0.0f, 0.07999999821186065673828125f, dir.y));
    }
    float glow = pow(max(dot(dir, w_sun.xyz), 0.0f), 8.0f);
    float3 haze = lerp(w_haze.xyz, dot(w_haze.xyz, float3(0.2125999927520751953125f, 0.715200006961822509765625f, 0.072200000286102294921875f)).xxx, 0.550000011920928955078125f.xxx);
    float3 tone = ((haze * 1.13999998569488525390625f) + 0.0500000007450580596923828125f.xxx) + (float3(0.20000000298023223876953125f, 0.14000000059604644775390625f, 0.070000000298023223876953125f) * glow);
    return lerp(c, tone, amount.xxx);
}

void frag_main()
{
    uint _1805_dummy_parameter;
    size = int2(spvTextureSize(depthTexture, uint(0), _1805_dummy_parameter));
    bool snow = w_eye.w > 1.5f;
    if (w_extra.y < 0.5f)
    {
        if (w_eye.w < 0.5f)
        {
            frag = 0.0f.xxxx;
            return;
        }
        int2 p = int2(gl_FragCoord.xy) * int2(2, 2);
        int2 param = p;
        float3 _1834 = viewAt(param);
        float3 v = _1834;
        float3 param_1 = v;
        float3 dir = normalize(toWorld(param_1));
        float3 param_2 = dir;
        float param_3 = length(v);
        bool param_4 = snow;
        frag = float4(0.0f, 0.0f, 0.0f, precipitation(param_2, param_3, param_4));
        return;
    }
    int2 p_1 = int2(gl_FragCoord.xy);
    float4 scene = sceneTexture.Load(int3(p_1, 0));
    int2 param_5 = p_1;
    float4 layer = upsampleLayer(param_5);
    int2 param_6 = p_1;
    float3 _1867 = viewAt(param_6);
    float3 vv = _1867;
    float3 c = scene.xyz;
    bool sky = depthTexture.Load(int3(p_1, 0)).x <= 0.0f;
    float falling = w_amount.x;
    float settled = w_amount.y;
    float luma = dot(c, float3(0.2125999927520751953125f, 0.715200006961822509765625f, 0.072200000286102294921875f));
    bool _1888 = !sky;
    bool _1895;
    if (_1888)
    {
        _1895 = scene.w > 0.9900000095367431640625f;
    }
    else
    {
        _1895 = _1888;
    }
    bool _1901;
    if (_1895)
    {
        _1901 = w_eye.w > 0.5f;
    }
    else
    {
        _1901 = _1895;
    }
    if (_1901)
    {
        float3 param_7 = c;
        int2 param_8 = p_1;
        float3 param_9 = vv;
        bool param_10 = snow;
        float3 _1912 = settle(param_7, param_8, param_9, param_10);
        c = _1912;
    }
    float _1915;
    if (snow)
    {
        _1915 = max(falling, settled) * 0.5f;
    }
    else
    {
        _1915 = falling;
    }
    float gloom = _1915;
    c = lerp(c, dot(c, float3(0.2125999927520751953125f, 0.715200006961822509765625f, 0.072200000286102294921875f)).xxx, (0.180000007152557373046875f * gloom).xxx);
    c *= (1.0f - ((snow ? 0.0f : 0.07999999821186065673828125f) * falling));
    if (sky)
    {
        int2 param_11 = p_1;
        float3 _1947 = viewAt(param_11);
        float3 v_1 = _1947;
        float3 param_12 = v_1;
        float3 param_13 = normalize(toWorld(param_12));
        float param_14 = w_amount.z;
        c += (lightning(param_13, param_14) + (float3(0.100000001490116119384765625f, 0.119999997317790985107421875f, 0.180000007152557373046875f) * w_amount.z));
    }
    else
    {
        c += ((float3(0.62000000476837158203125f, 0.699999988079071044921875f, 0.949999988079071044921875f) * w_amount.z) * 0.17000000178813934326171875f);
    }
    if (w_extra.w > 0.0f)
    {
        float3 param_15 = c;
        int2 param_16 = p_1;
        bool param_17 = sky;
        c = volumetricFog(param_15, param_16, param_17);
    }
    float3 _1986;
    if (snow)
    {
        _1986 = float3(0.949999988079071044921875f, 0.959999978542327880859375f, 0.980000019073486328125f);
    }
    else
    {
        _1986 = ((c * 1.35000002384185791015625f) + float3(0.070000000298023223876953125f, 0.085000000894069671630859375f, 0.100000001490116119384765625f)) + (w_amount.z * 0.60000002384185791015625f).xxx;
    }
    float3 drop = _1986;
    c = lerp(c, drop, (layer.w * (snow ? 0.699999988079071044921875f : 0.5f)).xxx);
    float _2021;
    if (w_amount.w > 0.5f)
    {
        _2021 = scene.w;
    }
    else
    {
        _2021 = 1.0f;
    }
    frag = float4(clamp(c, 0.0f.xxx, 1.0f.xxx), _2021);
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
