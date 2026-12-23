cbuffer SpriteParameters
{
    float2 params_size : packoffset(c0);
    float params_scale : packoffset(c0.z);
    int params_maskMode : packoffset(c0.w);
    float4 params_clipCircle : packoffset(c1);
    int params_grayMode : packoffset(c2);
    int params_reverseZ : packoffset(c2.y);
};


static float4 gl_Position;
static uint vTextureSlot;
static uint textureSlot;
static float2 vUV;
static float2 uv;
static float4 vColor;
static float4 color;
static float2 vLabelState;
static float2 labelState;
static float2 pos;

struct SPIRV_Cross_Input
{
    float2 pos : TEXCOORD0;
    float2 uv : TEXCOORD1;
    float4 color : TEXCOORD2;
    float2 labelState : TEXCOORD3;
    uint textureSlot : TEXCOORD4;
};

struct SPIRV_Cross_Output
{
    float2 vUV : TEXCOORD0;
    float4 vColor : TEXCOORD1;
    nointerpolation float2 vLabelState : TEXCOORD2;
    nointerpolation uint vTextureSlot : TEXCOORD3;
    float4 gl_Position : SV_Position;
};

void vert_main()
{
    vTextureSlot = textureSlot;
    vUV = uv;
    vColor = color;
    vLabelState = labelState;
    gl_Position = float4(((pos.x / params_size.x) * 2.0f) - 1.0f, 1.0f - ((pos.y / params_size.y) * 2.0f), 0.0f, 1.0f);
    gl_Position.y = -gl_Position.y;
}

SPIRV_Cross_Output main(SPIRV_Cross_Input stage_input)
{
    textureSlot = stage_input.textureSlot;
    uv = stage_input.uv;
    color = stage_input.color;
    labelState = stage_input.labelState;
    pos = stage_input.pos;
    vert_main();
    SPIRV_Cross_Output stage_output;
    stage_output.gl_Position = gl_Position;
    stage_output.vTextureSlot = vTextureSlot;
    stage_output.vUV = vUV;
    stage_output.vColor = vColor;
    stage_output.vLabelState = vLabelState;
    return stage_output;
}
