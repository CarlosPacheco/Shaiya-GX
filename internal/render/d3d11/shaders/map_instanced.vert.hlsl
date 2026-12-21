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
static float3 pos;
static float4x4 instanceWorldViewProjection;
static float4 vSun;
static float4x4 instanceWorld;
static float vDepth;
static float4x4 instanceWorldView;
static float vDiffuse;
static float3 nrm;
static float2 vUV;
static float2 uv;
static float2 vUV2;
static float2 uv2;

struct SPIRV_Cross_Input
{
    float3 pos : TEXCOORD0;
    float3 nrm : TEXCOORD1;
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
};

struct SPIRV_Cross_Output
{
    float2 vUV : TEXCOORD0;
    float2 vUV2 : TEXCOORD1;
    float vDepth : TEXCOORD2;
    float vDiffuse : TEXCOORD3;
    float4 vSun : TEXCOORD7;
    float4 gl_Position : SV_Position;
    float gl_ClipDistance0 : SV_ClipDistance0;
};

float3 normalized(float3 v)
{
    precise float _45 = v.x * v.x;
    precise float _50 = v.y * v.y;
    precise float _51 = _45 + _50;
    precise float _56 = v.z * v.z;
    precise float _57 = _51 + _56;
    float magnitude = _57;
    return v * rsqrt(magnitude);
}

float lightDot(float3 a, float3 b)
{
    return mad(a.z, b.z, mad(a.y, b.y, a.x * b.x));
}

void vert_main()
{
    float4 local = float4(pos, 1.0f);
    gl_Position = mul(local, instanceWorldViewProjection);
    vSun = mul(mul(local, instanceWorld), gx_sunMatrix);
    gl_ClipDistance[0] = dot(mul(local, instanceWorld), gx_plane);
    vDepth = mul(local, instanceWorldView).z;
    float3 param = mul(float4(nrm, 0.0f), instanceWorld).xyz;
    float3 param_1 = gx_lightAmbient.xyz;
    float3 param_2 = normalized(param);
    float3 param_3 = -normalized(param_1);
    vDiffuse = clamp(gx_lightAmbient.w + max(0.0f, lightDot(param_2, param_3)), 0.0f, 1.0f);
    vUV = uv;
    vUV2 = uv2;
    gl_Position.y = -gl_Position.y;
}

SPIRV_Cross_Output main(SPIRV_Cross_Input stage_input)
{
    pos = stage_input.pos;
    instanceWorldViewProjection[0] = stage_input.instanceWorldViewProjection_0;
    instanceWorldViewProjection[1] = stage_input.instanceWorldViewProjection_1;
    instanceWorldViewProjection[2] = stage_input.instanceWorldViewProjection_2;
    instanceWorldViewProjection[3] = stage_input.instanceWorldViewProjection_3;
    instanceWorld[0] = stage_input.instanceWorld_0;
    instanceWorld[1] = stage_input.instanceWorld_1;
    instanceWorld[2] = stage_input.instanceWorld_2;
    instanceWorld[3] = stage_input.instanceWorld_3;
    instanceWorldView[0] = stage_input.instanceWorldView_0;
    instanceWorldView[1] = stage_input.instanceWorldView_1;
    instanceWorldView[2] = stage_input.instanceWorldView_2;
    instanceWorldView[3] = stage_input.instanceWorldView_3;
    nrm = stage_input.nrm;
    uv = stage_input.uv;
    uv2 = stage_input.uv2;
    vert_main();
    SPIRV_Cross_Output stage_output;
    stage_output.gl_Position = gl_Position;
    stage_output.gl_ClipDistance0.x = gl_ClipDistance[0];
    stage_output.vSun = vSun;
    stage_output.vDepth = vDepth;
    stage_output.vDiffuse = vDiffuse;
    stage_output.vUV = vUV;
    stage_output.vUV2 = vUV2;
    return stage_output;
}
