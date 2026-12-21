package d3d11

// Ported from the DX11 rewrite of GX shared by a contributor (dx11_sprites.cpp).
const spriteHLSL = `
cbuffer SpriteCB : register(b0) {
    float2 screen;
    int masked;
    int grayscale;
    float3 circle;
    int reversedDepth;
    int hasWorldDepth;
    float2 rtSize;
    float _pad;
};
Texture2D tex0 : register(t0);
Texture2D maskTex : register(t1);
Texture2D<float> worldDepthTex : register(t2);
SamplerState samp0 : register(s0);

struct VSIn {
    float2 pos : POSITION;
    float2 uv : TEXCOORD0;
    float4 color : COLOR0;
    float2 labelState : TEXCOORD1;
};
struct PSIn {
    float4 svPos : SV_Position;
    float2 uv : TEXCOORD0;
    float4 color : COLOR0;
    nointerpolation float2 labelState : TEXCOORD1;
    float2 uiPos : TEXCOORD2;
};

PSIn vsMain(VSIn input) {
    PSIn o;
    o.uiPos = input.pos;
    o.uv = input.uv;
    o.color = input.color;
    o.labelState = input.labelState;
    o.svPos = float4(input.pos.x / screen.x * 2.0 - 1.0, 1.0 - input.pos.y / screen.y * 2.0, 0.0, 1.0);
    return o;
}
float4 psMain(PSIn input) : SV_Target {
    if (input.labelState.x >= 0.0 && hasWorldDepth != 0) {
        uint dw = 0, dh = 0;
        worldDepthTex.GetDimensions(dw, dh);
        int2 depthCoord = int2(input.svPos.xy);
        if (dw > 0 && dh > 0 && rtSize.x > 0.0 && rtSize.y > 0.0) {
            depthCoord = clamp(int2(input.svPos.xy * float2(dw, dh) / rtSize), int2(0, 0), int2(int(dw) - 1, int(dh) - 1));
        }
        float sampledDepth = worldDepthTex.Load(int3(depthCoord, 0));
        if (reversedDepth != 0) {
            sampledDepth = 1.0 - sampledDepth;
        }
        if (sampledDepth + 0.000001 < input.labelState.x) {
            discard;
        }
    }

    float2 uv = input.uv;
    float4 frag;
    if (input.labelState.y != 0.0) {
        frag = input.color;
    } else if (masked != 0) {
        float2 dx = ddx(uv);
        float2 dy = ddy(uv);
        float4 face = float4(0.0, 0.0, 0.0, 0.0);
        [unroll]
        for (int y = 0; y < 4; y++) {
            [unroll]
            for (int x = 0; x < 4; x++) {
                float2 offset = (float2(x, y) + 0.5) / 4.0 - 0.5;
                face += tex0.Sample(samp0, clamp(uv + offset.x * dx + offset.y * dy, float2(0.0, 0.0), float2(1.0, 1.0)));
            }
        }
        frag = face * (1.0 / 16.0) * input.color;
        if (masked == 1) {
            frag.a *= maskTex.Sample(samp0, input.uv).a;
        } else {
            frag.a *= 1.0 - smoothstep(0.88, 0.96, length((input.uv - float2(0.5, 0.5)) * 2.0));
        }
    } else {
        frag = tex0.Sample(samp0, uv) * input.color;
    }

    if (grayscale != 0) {
        float gray = dot(frag.rgb, float3(0.299, 0.587, 0.114));
        frag.rgb = float3(gray, gray, gray);
    }
    if (circle.z > 0.0) {
        float radius = length(input.uiPos - circle.xy);
        frag.a *= 1.0 - smoothstep(circle.z - 1.0, circle.z, radius);
    }
    return frag;
}
`
