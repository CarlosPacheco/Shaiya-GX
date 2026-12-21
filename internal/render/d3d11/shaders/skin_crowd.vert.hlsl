struct CrowdInstance
{
    row_major float4x4 model;
    row_major float4x4 modelView;
    row_major float4x4 modelViewProj;
    int4 palette;
};

ByteAddressBuffer _19 : register(t1);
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

ByteAddressBuffer _66 : register(t0);

static float4 gl_Position;
static float gl_ClipDistance[1];
static int gl_InstanceIndex;
static float3 pos;
static float3 nrm;
static float4 vEffectColor;
static float3 weights;
static uint3 boneIndices;
static float4 vSun;
static float4 vProjection;
static float vDepth;
static float2 vUV;
static float2 uv;
static float2 vUV2;
static float vDiffuse;

struct SPIRV_Cross_Input
{
    float3 pos : TEXCOORD0;
    float3 nrm : TEXCOORD1;
    float2 uv : TEXCOORD2;
    float3 weights : TEXCOORD3;
    uint3 boneIndices : TEXCOORD4;
    uint gl_InstanceIndex : SV_InstanceID;
};

struct SPIRV_Cross_Output
{
    float2 vUV : TEXCOORD0;
    float2 vUV2 : TEXCOORD1;
    float vDiffuse : TEXCOORD2;
    float vDepth : TEXCOORD3;
    float4 vEffectColor : TEXCOORD4;
    float4 vProjection : TEXCOORD5;
    float4 vSun : TEXCOORD9;
    float4 gl_Position : SV_Position;
    float gl_ClipDistance0 : SV_ClipDistance0;
};

float4x4 skinBone(int i, int base)
{
    float4x4 _26 = asfloat(uint4x4(_19.Load4((base + i) * 64 + 0), _19.Load4((base + i) * 64 + 16), _19.Load4((base + i) * 64 + 32), _19.Load4((base + i) * 64 + 48)));
    return _26;
}

void vert_main()
{
    float4 p = float4(pos, 1.0f);
    float3 n = nrm;
    float materialAmbient = gx_lightAmbient.w;
    CrowdInstance _72;
    _72.model = asfloat(uint4x4(_66.Load4(gl_InstanceIndex * 208 + 0), _66.Load4(gl_InstanceIndex * 208 + 16), _66.Load4(gl_InstanceIndex * 208 + 32), _66.Load4(gl_InstanceIndex * 208 + 48)));
    _72.modelView = asfloat(uint4x4(_66.Load4(gl_InstanceIndex * 208 + 64), _66.Load4(gl_InstanceIndex * 208 + 80), _66.Load4(gl_InstanceIndex * 208 + 96), _66.Load4(gl_InstanceIndex * 208 + 112)));
    _72.modelViewProj = asfloat(uint4x4(_66.Load4(gl_InstanceIndex * 208 + 128), _66.Load4(gl_InstanceIndex * 208 + 144), _66.Load4(gl_InstanceIndex * 208 + 160), _66.Load4(gl_InstanceIndex * 208 + 176)));
    _72.palette = int4(_66.Load4(gl_InstanceIndex * 208 + 192));
    CrowdInstance _73;
    _73.model = _72.model;
    _73.modelView = _72.modelView;
    _73.modelViewProj = _72.modelViewProj;
    _73.palette = _72.palette;
    CrowdInstance instance = _73;
    int count = instance.palette.y;
    int base = instance.palette.x;
    float instanceFade = asfloat(instance.palette.z);
    float4x4 model = instance.model;
    float4x4 mv = instance.modelView;
    float4x4 mvp = instance.modelViewProj;
    vEffectColor = float4(instanceFade, materialAmbient, 1.0f, gx_color.w);
    if (count > 0)
    {
        p = 0.0f.xxxx;
        n = 0.0f.xxx;
        for (int i = 0; i < 3; i++)
        {
            float weight = weights[i];
            if (weight > 0.0f)
            {
                int param = clamp(int(boneIndices[i]), 0, count - 1);
                int param_1 = base;
                float4x4 bone = skinBone(param, param_1);
                precise float4 _158 = mul(float4(pos, 1.0f), bone) * weight;
                precise float4 _160 = p + _158;
                p = _160;
                n += (mul(float4(nrm, 0.0f), bone).xyz * weight);
            }
        }
    }
    float4 local = float4(p.xyz, 1.0f);
    gl_Position = mul(local, mvp);
    vSun = mul(mul(local, model), gx_sunMatrix);
    vProjection = 0.0f.xxxx;
    gl_ClipDistance[0] = dot(mul(local, model), gx_plane);
    vDepth = mul(local, mv).z;
    vUV = uv;
    vUV2 = 0.0f.xx;
    n = mul(float4(n, 0.0f), model).xyz;
    n *= rsqrt(max(dot(n, n), 9.9999999600419720025001879548654e-13f));
    vDiffuse = clamp(materialAmbient + max(0.0f, dot(n, -normalize(gx_lightAmbient.xyz))), 0.0f, 1.0f);
    gl_Position.y = -gl_Position.y;
}

SPIRV_Cross_Output main(SPIRV_Cross_Input stage_input)
{
    gl_InstanceIndex = int(stage_input.gl_InstanceIndex);
    pos = stage_input.pos;
    nrm = stage_input.nrm;
    weights = stage_input.weights;
    boneIndices = stage_input.boneIndices;
    uv = stage_input.uv;
    vert_main();
    SPIRV_Cross_Output stage_output;
    stage_output.gl_Position = gl_Position;
    stage_output.gl_ClipDistance0.x = gl_ClipDistance[0];
    stage_output.vEffectColor = vEffectColor;
    stage_output.vSun = vSun;
    stage_output.vProjection = vProjection;
    stage_output.vDepth = vDepth;
    stage_output.vUV = vUV;
    stage_output.vUV2 = vUV2;
    stage_output.vDiffuse = vDiffuse;
    return stage_output;
}
