package d3d11

import "unsafe"

// DXGI_FORMAT values the renderer uses.
const (
	FormatRGBA32Float uint32 = 2
	FormatRG32Float   uint32 = 16
	FormatRGBA8       uint32 = 28
	FormatBC1         uint32 = 71
	FormatBC2         uint32 = 74
	FormatBC3         uint32 = 77
)

const (
	usageDynamic = 2
	usageStaging = 3

	bindVertex         = 0x1
	bindConstant       = 0x4
	bindShaderResource = 0x8
	bindRenderTarget   = 0x20

	cpuWrite = 0x10000
	cpuRead  = 0x20000

	mapRead             = 1
	mapWriteDiscard     = 4
	mapWriteNoOverwrite = 5
)

// Blend selects one of the sprite blend states.
type Blend int

const (
	BlendAlpha Blend = iota
	BlendAddAlpha
	BlendAdd
	blendCount
)

type sampleDesc struct{ Count, Quality uint32 }

type swapChainDesc struct {
	Width, Height     uint32
	RefreshNum        uint32
	RefreshDen        uint32
	Format            uint32
	ScanlineOrdering  uint32
	Scaling           uint32
	Sample            sampleDesc
	BufferUsage       uint32
	BufferCount       uint32
	OutputWindow      uintptr
	Windowed          int32
	SwapEffect, Flags uint32
}

type texture2DDesc struct {
	Width, Height, MipLevels, ArraySize, Format uint32
	Sample                                      sampleDesc
	Usage, BindFlags, CPUAccessFlags, MiscFlags uint32
}

type bufferDesc struct {
	ByteWidth, Usage, BindFlags, CPUAccessFlags, MiscFlags, Stride uint32
}

type subresource struct {
	Data       unsafe.Pointer
	Pitch      uint32
	SlicePitch uint32
}

type mapped struct {
	Data       unsafe.Pointer
	RowPitch   uint32
	DepthPitch uint32
}

type inputElement struct {
	Name                        *byte
	Index, Format, Slot, Offset uint32
	Class, StepRate             uint32
}

type renderTargetBlend struct {
	Enable                      int32
	Src, Dst, Op                uint32
	SrcAlpha, DstAlpha, OpAlpha uint32
	WriteMask                   uint8
}

type blendDesc struct {
	AlphaToCoverage, Independent int32
	Targets                      [8]renderTargetBlend
}

type samplerDesc struct {
	Filter, AddressU, AddressV, AddressW uint32
	MipLODBias                           float32
	MaxAnisotropy, Comparison            uint32
	Border                               [4]float32
	MinLOD, MaxLOD                       float32
}

type rasterizerDesc struct {
	Fill, Cull                               uint32
	FrontCCW, DepthBias                      int32
	DepthBiasClamp, SlopeBias                float32
	DepthClip, Scissor, Multisample, AALines int32
}

type viewport struct{ X, Y, Width, Height, MinDepth, MaxDepth float32 }
