package d3d11

import (
	"runtime"
	"unsafe"
)

// SpriteVertex is one UI vertex; the layout matches render's sprite vertex
// position, UV, color and label fields.
type SpriteVertex struct {
	Position, UV [2]float32
	Color        [4]float32
	Label        [2]float32 // name depth (negative: none), flat fill
}

// SpriteConstants is the per-batch constant buffer of the sprite shader.
type SpriteConstants struct {
	Screen            [2]float32
	Masked, Grayscale int32
	Circle            [3]float32
	ReversedDepth     int32
	HasWorldDepth     int32
	TargetSize        [2]float32
	_                 float32
}

// Sprites streams textured quads in pixel coordinates.
type Sprites struct {
	d                   *Device
	vs, ps, layout      *object
	vertices, constants *object
	sampler, raster     *object
	blends              [blendCount]*object
	capacity, head      int
}

// NewSprites builds the UI pipeline with room for maxVertices per batch.
func (d *Device) NewSprites(maxVertices int) (*Sprites, error) {
	vsCode, err := compile(spriteHLSL, "vsMain", "vs_5_0")
	if err != nil {
		return nil, err
	}
	psCode, err := compile(spriteHLSL, "psMain", "ps_5_0")
	if err != nil {
		return nil, err
	}
	s := &Sprites{d: d, capacity: maxVertices * 4}
	fail := func(err error) (*Sprites, error) { s.Close(); return nil, err }
	hr := d.dev.call(slotDeviceCreateVertexShader, uintptr(unsafe.Pointer(&vsCode[0])), uintptr(len(vsCode)), 0, uintptr(unsafe.Pointer(&s.vs)))
	if err := check("CreateVertexShader", hr); err != nil {
		return fail(err)
	}
	hr = d.dev.call(slotDeviceCreatePixelShader, uintptr(unsafe.Pointer(&psCode[0])), uintptr(len(psCode)), 0, uintptr(unsafe.Pointer(&s.ps)))
	if err := check("CreatePixelShader", hr); err != nil {
		return fail(err)
	}

	var pin runtime.Pinner
	defer pin.Unpin()
	name := func(v string) *byte {
		b := append([]byte(v), 0)
		pin.Pin(&b[0])
		return &b[0]
	}
	var v SpriteVertex
	elements := []inputElement{
		{Name: name("POSITION"), Format: FormatRG32Float, Offset: uint32(unsafe.Offsetof(v.Position))},
		{Name: name("TEXCOORD"), Format: FormatRG32Float, Offset: uint32(unsafe.Offsetof(v.UV))},
		{Name: name("COLOR"), Format: FormatRGBA32Float, Offset: uint32(unsafe.Offsetof(v.Color))},
		{Name: name("TEXCOORD"), Index: 1, Format: FormatRG32Float, Offset: uint32(unsafe.Offsetof(v.Label))},
	}
	hr = d.dev.call(slotDeviceCreateInputLayout, uintptr(unsafe.Pointer(&elements[0])), uintptr(len(elements)),
		uintptr(unsafe.Pointer(&vsCode[0])), uintptr(len(vsCode)), uintptr(unsafe.Pointer(&s.layout)))
	if err := check("CreateInputLayout", hr); err != nil {
		return fail(err)
	}

	buffer := func(size int, bind uint32, out **object) error {
		desc := &bufferDesc{ByteWidth: uint32(size), Usage: usageDynamic, BindFlags: bind, CPUAccessFlags: cpuWrite}
		return check("CreateBuffer", d.dev.call(slotDeviceCreateBuffer, uintptr(unsafe.Pointer(desc)), 0, uintptr(unsafe.Pointer(out))))
	}
	if err := buffer(s.capacity*int(unsafe.Sizeof(v)), bindVertex, &s.vertices); err != nil {
		return fail(err)
	}
	if err := buffer(int(unsafe.Sizeof(SpriteConstants{})), bindConstant, &s.constants); err != nil {
		return fail(err)
	}

	const linear, clampAddress = 0x15, 3
	sampler := &samplerDesc{Filter: linear, AddressU: clampAddress, AddressV: clampAddress, AddressW: clampAddress,
		MaxAnisotropy: 1, Comparison: 1, MaxLOD: 1000}
	if err := check("CreateSamplerState", d.dev.call(slotDeviceCreateSamplerState, uintptr(unsafe.Pointer(sampler)), uintptr(unsafe.Pointer(&s.sampler)))); err != nil {
		return fail(err)
	}
	raster := &rasterizerDesc{Fill: 3, Cull: 1, DepthClip: 1}
	if err := check("CreateRasterizerState", d.dev.call(slotDeviceCreateRasterizerState, uintptr(unsafe.Pointer(raster)), uintptr(unsafe.Pointer(&s.raster)))); err != nil {
		return fail(err)
	}

	const one, srcAlpha, invSrcAlpha, add = 2, 5, 6, 1
	factors := [blendCount][2]uint32{BlendAlpha: {srcAlpha, invSrcAlpha}, BlendAddAlpha: {srcAlpha, one}, BlendAdd: {one, one}}
	for i, f := range factors {
		desc := &blendDesc{}
		desc.Targets[0] = renderTargetBlend{Enable: 1, Src: f[0], Dst: f[1], Op: add,
			SrcAlpha: one, DstAlpha: invSrcAlpha, OpAlpha: add, WriteMask: 0xf}
		if err := check("CreateBlendState", d.dev.call(slotDeviceCreateBlendState, uintptr(unsafe.Pointer(desc)), uintptr(unsafe.Pointer(&s.blends[i])))); err != nil {
			return fail(err)
		}
	}
	return s, nil
}

// Close releases the pipeline; nil is allowed.
func (s *Sprites) Close() {
	if s == nil {
		return
	}
	for _, o := range append([]*object{s.vs, s.ps, s.layout, s.vertices, s.constants, s.sampler, s.raster}, s.blends[:]...) {
		o.Release()
	}
	*s = Sprites{}
}

func (s *Sprites) write(buffer *object, mode, offset int, data unsafe.Pointer, size int) bool {
	var m mapped
	ctx := s.d.ctx
	if int32(ctx.call(slotDeviceContextMap, uintptr(unsafe.Pointer(buffer)), 0, uintptr(mode), 0, uintptr(unsafe.Pointer(&m)))) < 0 {
		return false
	}
	copy(unsafe.Slice((*byte)(unsafe.Add(m.Data, offset)), size), unsafe.Slice((*byte)(data), size))
	ctx.call(slotDeviceContextUnmap, uintptr(unsafe.Pointer(buffer)), 0)
	return true
}

// Draw renders one batch with a single texture and state.
func (s *Sprites) Draw(vertices []SpriteVertex, tex, mask *Texture, blend Blend, constants SpriteConstants) {
	if len(vertices) == 0 || len(vertices) > s.capacity || tex == nil {
		return
	}
	mode := mapWriteNoOverwrite
	if s.head+len(vertices) > s.capacity || s.head == 0 {
		s.head, mode = 0, mapWriteDiscard
	}
	stride := int(unsafe.Sizeof(SpriteVertex{}))
	constants.TargetSize = [2]float32{float32(s.d.width), float32(s.d.height)}
	if !s.write(s.vertices, mode, s.head*stride, unsafe.Pointer(&vertices[0]), len(vertices)*stride) ||
		!s.write(s.constants, mapWriteDiscard, 0, unsafe.Pointer(&constants), int(unsafe.Sizeof(constants))) {
		return
	}
	ctx := s.d.ctx
	vertexStride, offset := uint32(stride), uint32(0)
	ctx.call(slotDeviceContextIASetInputLayout, uintptr(unsafe.Pointer(s.layout)))
	ctx.call(slotDeviceContextIASetPrimitiveTopology, 4) // triangle list
	ctx.call(slotDeviceContextIASetVertexBuffers, 0, 1, uintptr(unsafe.Pointer(&s.vertices)),
		uintptr(unsafe.Pointer(&vertexStride)), uintptr(unsafe.Pointer(&offset)))
	ctx.call(slotDeviceContextVSSetShader, uintptr(unsafe.Pointer(s.vs)), 0, 0)
	ctx.call(slotDeviceContextPSSetShader, uintptr(unsafe.Pointer(s.ps)), 0, 0)
	ctx.call(slotDeviceContextVSSetConstantBuffers, 0, 1, uintptr(unsafe.Pointer(&s.constants)))
	ctx.call(slotDeviceContextPSSetConstantBuffers, 0, 1, uintptr(unsafe.Pointer(&s.constants)))
	views := [2]*object{tex.view}
	if mask != nil {
		views[1] = mask.view
	}
	ctx.call(slotDeviceContextPSSetShaderResources, 0, 2, uintptr(unsafe.Pointer(&views[0])))
	ctx.call(slotDeviceContextPSSetSamplers, 0, 1, uintptr(unsafe.Pointer(&s.sampler)))
	ctx.call(slotDeviceContextRSSetState, uintptr(unsafe.Pointer(s.raster)))
	ctx.call(slotDeviceContextOMSetDepthStencilState, 0, 0)
	ctx.call(slotDeviceContextOMSetBlendState, uintptr(unsafe.Pointer(s.blends[blend])), 0, 0xffffffff)
	ctx.call(slotDeviceContextDraw, uintptr(len(vertices)), uintptr(s.head))
	s.head += len(vertices)
}
