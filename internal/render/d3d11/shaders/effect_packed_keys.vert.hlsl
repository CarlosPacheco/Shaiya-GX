struct EffectKey
{
    float4 position;
    float4 uv;
};

ByteAddressBuffer _52 : register(t0);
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


static float4 gl_Position;
static float gl_ClipDistance[1];
static int gl_VertexIndex;
static uint vEffectTexture;
static uint instanceTexture;
static float3 pos;
static float2 vUV;
static float2 uv;
static float2 vUV2;
static float2 uv2;
static float4 instancePose;
static float4x4 instanceWorld;
static float4x4 instanceWorldView;
static float4x4 instanceWorldViewProjection;
static float4 vEffectColor;
static float4 vProjection;
static float4 vInstanceColor;
static float4 instanceColor;
static float vDepth;
static float4 vSun;
static float vDiffuse;

struct SPIRV_Cross_Input
{
    float3 pos : TEXCOORD0;
    float4 instancePose : TEXCOORD1;
    float2 uv : TEXCOORD2;
    float2 uv2 : TEXCOORD3;
    float4 instanceWorld_0 : TEXCOORD4_0;
    float4 instanceWorld_1 : TEXCOORD4_1;
    float4 instanceWorld_2 : TEXCOORD4_2;
    float4 instanceWorld_3 : TEXCOORD4_3;
    float4 instanceWorldView_0 : TEXCOORD8_0;
    float4 instanceWorldView_1 : TEXCOORD8_1;
    float4 instanceWorldView_2 : TEXCOORD8_2;
    float4 instanceWorldView_3 : TEXCOORD8_3;
    float4 instanceWorldViewProjection_0 : TEXCOORD12_0;
    float4 instanceWorldViewProjection_1 : TEXCOORD12_1;
    float4 instanceWorldViewProjection_2 : TEXCOORD12_2;
    float4 instanceWorldViewProjection_3 : TEXCOORD12_3;
    float4 instanceColor : TEXCOORD16;
    uint instanceTexture : TEXCOORD17;
    uint gl_VertexIndex : SV_VertexID;
};

struct SPIRV_Cross_Output
{
    float2 vUV : TEXCOORD0;
    float2 vUV2 : TEXCOORD1;
    float vDiffuse : TEXCOORD2;
    float vDepth : TEXCOORD3;
    float4 vEffectColor : TEXCOORD4;
    float4 vProjection : TEXCOORD5;
    nointerpolation float4 vInstanceColor : TEXCOORD7;
    nointerpolation uint vEffectTexture : TEXCOORD8;
    float4 vSun : TEXCOORD9;
    float4 gl_Position : SV_Position;
    float gl_ClipDistance0 : SV_ClipDistance0;
};

void vert_main()
{
    vEffectTexture = instanceTexture;
    float4 local = float4(pos, 1.0f);
    vUV = uv;
    vUV2 = uv2;
    if (instancePose.w != 0.0f)
    {
        EffectKey _65;
        _65.position = asfloat(_52.Load4((int(instancePose.x) + gl_VertexIndex) * 32 + 0));
        _65.uv = asfloat(_52.Load4((int(instancePose.x) + gl_VertexIndex) * 32 + 16));
        EffectKey _66;
        _66.position = _65.position;
        _66.uv = _65.uv;
        EffectKey keyA = _66;
        EffectKey _75;
        _75.position = asfloat(_52.Load4((int(instancePose.y) + gl_VertexIndex) * 32 + 0));
        _75.uv = asfloat(_52.Load4((int(instancePose.y) + gl_VertexIndex) * 32 + 16));
        EffectKey _76;
        _76.position = _75.position;
        _76.uv = _75.uv;
        EffectKey keyB = _76;
        precise float3 _88 = keyB.position.xyz - keyA.position.xyz;
        precise float3 _92 = _88 * instancePose.z;
        precise float3 _93 = keyA.position.xyz + _92;
        float3 position = _93;
        precise float2 _106 = keyB.uv.xy - keyA.uv.xy;
        precise float2 _109 = _106 * instancePose.z;
        precise float2 _110 = keyA.uv.xy + _109;
        float2 texCoord = _110;
        local = float4(position, 1.0f);
        vUV = texCoord;
    }
    float4x4 wm = instanceWorld;
    float4x4 mv = instanceWorldView;
    float4x4 mvp = instanceWorldViewProjection;
    vEffectColor = 1.0f.xxxx;
    gl_Position = mul(local, mvp);
    vProjection = mul(local, gx_projector);
    if (int(gx_materialFlags.x) == 13)
    {
        vEffectColor = float4(0.0f, 1.0f, 0.0f, uv.x);
    }
    if (int(gx_materialFlags.x) == 14)
    {
        vEffectColor = float4(local.xyz, 1.0f);
    }
    if (int(gx_materialFlags.x) == 6)
    {
        vEffectColor = float4((-mul(mv[3].xyz, transpose(float3x3(mv[0].xyz, mv[1].xyz, mv[2].xyz)))) - mul(local, wm).xyz, 1.0f);
    }
    vInstanceColor = instanceColor;
    gl_ClipDistance[0] = dot(mul(local, wm), gx_plane);
    vDepth = mul(local, mv).z;
    vSun = mul(mul(local, wm), gx_sunMatrix);
    float3 n = mul(float4(0.0f, 1.0f, 0.0f, 0.0f), wm).xyz;
    n *= rsqrt(max(dot(n, n), 9.9999999600419720025001879548654e-13f));
    float _260;
    if ((int(gx_materialFlags.y) & 1) != 0)
    {
        _260 = clamp(gx_lightAmbient.w + max(0.0f, dot(n, -normalize(gx_lightAmbient.xyz))), 0.0f, 1.0f);
    }
    else
    {
        _260 = 1.0f;
    }
    vDiffuse = _260;
}

SPIRV_Cross_Output main(SPIRV_Cross_Input stage_input)
{
    gl_VertexIndex = int(stage_input.gl_VertexIndex);
    instanceTexture = stage_input.instanceTexture;
    pos = stage_input.pos;
    uv = stage_input.uv;
    uv2 = stage_input.uv2;
    instancePose = stage_input.instancePose;
    instanceWorld[0] = stage_input.instanceWorld_0;
    instanceWorld[1] = stage_input.instanceWorld_1;
    instanceWorld[2] = stage_input.instanceWorld_2;
    instanceWorld[3] = stage_input.instanceWorld_3;
    instanceWorldView[0] = stage_input.instanceWorldView_0;
    instanceWorldView[1] = stage_input.instanceWorldView_1;
    instanceWorldView[2] = stage_input.instanceWorldView_2;
    instanceWorldView[3] = stage_input.instanceWorldView_3;
    instanceWorldViewProjection[0] = stage_input.instanceWorldViewProjection_0;
    instanceWorldViewProjection[1] = stage_input.instanceWorldViewProjection_1;
    instanceWorldViewProjection[2] = stage_input.instanceWorldViewProjection_2;
    instanceWorldViewProjection[3] = stage_input.instanceWorldViewProjection_3;
    instanceColor = stage_input.instanceColor;
    vert_main();
    SPIRV_Cross_Output stage_output;
    stage_output.gl_Position = gl_Position;
    stage_output.gl_ClipDistance0.x = gl_ClipDistance[0];
    stage_output.vEffectTexture = vEffectTexture;
    stage_output.vUV = vUV;
    stage_output.vUV2 = vUV2;
    stage_output.vEffectColor = vEffectColor;
    stage_output.vProjection = vProjection;
    stage_output.vInstanceColor = vInstanceColor;
    stage_output.vDepth = vDepth;
    stage_output.vSun = vSun;
    stage_output.vDiffuse = vDiffuse;
    return stage_output;
}
