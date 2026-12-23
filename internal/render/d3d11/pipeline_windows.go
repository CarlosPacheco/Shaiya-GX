package d3d11

import (
	"fmt"
	"math"
	"runtime"
	"unsafe"
)

// Element is one vertex attribute.
type Element struct {
	Semantic      string
	Index, Format uint32
	Slot, Offset  int
	PerInstance   bool
}

// PipelineDesc describes the fixed state of a draw.
type PipelineDesc struct {
	Vertex, Fragment string // HLSL source, entry point main
	Elements         []Element

	Blend              bool
	Src, Dst           uint32
	SrcAlpha, DstAlpha uint32
	WriteMask          uint8

	DepthTest, DepthWrite bool
	DepthFunc             uint32

	CullBack, FrontCCW, Lines bool
	DepthBias                 float32
}

// Pipeline bundles the state objects of one PipelineDesc.
type Pipeline struct {
	vs, ps, layout       *object
	blend, depth, raster *object
	lines                bool
}

// Shaders caches compiled programs by source.
type Shaders struct {
	d        *Device
	vertex   map[string]*object
	code     map[string][]byte
	fragment map[string]*object
}

// NewShaders creates an empty program cache.
func (d *Device) NewShaders() *Shaders {
	return &Shaders{d: d, vertex: map[string]*object{}, code: map[string][]byte{}, fragment: map[string]*object{}}
}

func compile(source, target string) ([]byte, error) {
	src := []byte(source)
	e, t := []byte("main\x00"), append([]byte(target), 0)
	var code, messages *object
	const optimize3 = 1 << 15
	hr, _, _ := procCompile.Call(uintptr(unsafe.Pointer(&src[0])), uintptr(len(src)), 0, 0, 0,
		uintptr(unsafe.Pointer(&e[0])), uintptr(unsafe.Pointer(&t[0])), optimize3, 0,
		uintptr(unsafe.Pointer(&code)), uintptr(unsafe.Pointer(&messages)))
	defer messages.Release()
	defer code.Release()
	if int32(hr) < 0 {
		detail := ""
		if messages != nil {
			detail = string(messages.bytes())
		}
		return nil, fmt.Errorf("d3d11: compile %s: HRESULT 0x%08X %s", target, uint32(hr), detail)
	}
	return append([]byte(nil), code.bytes()...), nil
}

// bytes views an ID3DBlob's contents. The blob owns C memory.
func (o *object) bytes() []byte {
	p, n := o.call(slotBlobGetBufferPointer), o.call(slotBlobGetBufferSize)
	return unsafe.Slice(*(**byte)(unsafe.Pointer(&p)), n)
}

// Pipeline builds the state for a description.
func (s *Shaders) Pipeline(desc PipelineDesc) (*Pipeline, error) {
	d := s.d
	p := &Pipeline{lines: desc.Lines}
	code := s.code[desc.Vertex]
	if code == nil {
		var err error
		if code, err = compile(desc.Vertex, "vs_5_0"); err != nil {
			return nil, err
		}
		var vs *object
		if err := check("CreateVertexShader", d.dev.call(slotDeviceCreateVertexShader, uintptr(unsafe.Pointer(&code[0])), uintptr(len(code)), 0, uintptr(unsafe.Pointer(&vs)))); err != nil {
			return nil, err
		}
		s.code[desc.Vertex], s.vertex[desc.Vertex] = code, vs
	}
	p.vs = s.vertex[desc.Vertex]
	if p.ps = s.fragment[desc.Fragment]; p.ps == nil && desc.Fragment != "" {
		ps, err := compile(desc.Fragment, "ps_5_0")
		if err != nil {
			return nil, err
		}
		if err := check("CreatePixelShader", d.dev.call(slotDeviceCreatePixelShader, uintptr(unsafe.Pointer(&ps[0])), uintptr(len(ps)), 0, uintptr(unsafe.Pointer(&p.ps)))); err != nil {
			return nil, err
		}
		s.fragment[desc.Fragment] = p.ps
	}
	if len(desc.Elements) != 0 {
		var pin runtime.Pinner
		defer pin.Unpin()
		elements := make([]inputElement, len(desc.Elements))
		for i, e := range desc.Elements {
			name := append([]byte(e.Semantic), 0)
			pin.Pin(&name[0])
			elements[i] = inputElement{Name: &name[0], Index: e.Index, Format: e.Format, Slot: uint32(e.Slot), Offset: uint32(e.Offset)}
			if e.PerInstance {
				elements[i].Class, elements[i].StepRate = 1, 1
			}
		}
		if err := check("CreateInputLayout", d.dev.call(slotDeviceCreateInputLayout, uintptr(unsafe.Pointer(&elements[0])), uintptr(len(elements)),
			uintptr(unsafe.Pointer(&code[0])), uintptr(len(code)), uintptr(unsafe.Pointer(&p.layout)))); err != nil {
			return nil, err
		}
	}
	blend := &blendDesc{}
	target := renderTargetBlend{Src: One, Dst: Zero, Op: 1, SrcAlpha: One, DstAlpha: Zero, OpAlpha: 1, WriteMask: desc.WriteMask}
	if desc.Blend {
		target.Enable = 1
		target.Src, target.Dst, target.SrcAlpha, target.DstAlpha = desc.Src, desc.Dst, alphaFactor(desc.SrcAlpha), alphaFactor(desc.DstAlpha)
	}
	blend.Targets[0] = target
	if err := check("CreateBlendState", d.dev.call(slotDeviceCreateBlendState, uintptr(unsafe.Pointer(blend)), uintptr(unsafe.Pointer(&p.blend)))); err != nil {
		return nil, err
	}
	keep := depthOp{1, 1, 1, CompareAlways}
	depth := &depthDesc{Func: max(desc.DepthFunc, 1), Front: keep, Back: keep}
	if desc.DepthTest {
		depth.Enable = 1
		if desc.DepthWrite {
			depth.WriteMask = 1
		}
	}
	if err := check("CreateDepthStencilState", d.dev.call(slotDeviceCreateDepthStencilState, uintptr(unsafe.Pointer(depth)), uintptr(unsafe.Pointer(&p.depth)))); err != nil {
		return nil, err
	}
	raster := &rasterizerDesc{Fill: 3, Cull: 1, DepthClip: 1, Scissor: 1, Multisample: 1,
		DepthBias: int32(math.Round(float64(desc.DepthBias))), SlopeBias: desc.DepthBias}
	if desc.CullBack {
		raster.Cull = 3
	}
	if desc.FrontCCW {
		raster.FrontCCW = 1
	}
	if err := check("CreateRasterizerState", d.dev.call(slotDeviceCreateRasterizerState, uintptr(unsafe.Pointer(raster)), uintptr(unsafe.Pointer(&p.raster)))); err != nil {
		return nil, err
	}
	return p, nil
}

// alphaFactor maps a color blend factor to its alpha-channel equivalent.
func alphaFactor(f uint32) uint32 {
	switch f {
	case SrcColor:
		return SrcAlpha
	case InvSrcColor:
		return InvSrcAlpha
	case DstColor:
		return DstAlpha
	case InvDstColor:
		return InvDstAlpha
	}
	return f
}

// Sampler is a texture sampling state.
type Sampler struct{ o *object }

// NewSampler creates a sampler with linear magnification and minification.
func (d *Device) NewSampler(point, repeat, nearestMip bool) (Sampler, error) {
	filter := uint32(0x15) // trilinear
	switch {
	case point:
		filter = 0
	case nearestMip:
		filter = 0x14
	}
	address := uint32(3)
	if repeat {
		address = 1
	}
	desc := &samplerDesc{Filter: filter, AddressU: address, AddressV: address, AddressW: address,
		MaxAnisotropy: 1, Comparison: 1, MaxLOD: 1000}
	var s Sampler
	err := check("CreateSamplerState", d.dev.call(slotDeviceCreateSamplerState, uintptr(unsafe.Pointer(desc)), uintptr(unsafe.Pointer(&s.o))))
	return s, err
}

// Targets binds the color and depth outputs; either may be nil.
func (d *Device) Targets(color, depth *Image) {
	var rtv, dsv *object
	if color != nil {
		rtv = color.rtv
	}
	if depth != nil {
		dsv = depth.dsv
	}
	count := uintptr(1)
	if rtv == nil {
		count = 0
	}
	d.bound.textures = [16]*object{}
	d.ctx.call(slotDeviceContextOMSetRenderTargets, count, uintptr(unsafe.Pointer(&rtv)), uintptr(unsafe.Pointer(dsv)))
}

// Clear fills the targets.
func (d *Device) Clear(color *Image, rgba [4]float32, depth *Image, value float32) {
	if color != nil {
		d.ctx.call(slotDeviceContextClearRenderTargetView, uintptr(unsafe.Pointer(color.rtv)), uintptr(unsafe.Pointer(&rgba)))
	}
	if depth != nil {
		d.ctx.call(slotDeviceContextClearDepthStencilView, uintptr(unsafe.Pointer(depth.dsv)), 1, uintptr(math.Float32bits(value)), 0)
	}
}

// Viewport sets the viewport in storage coordinates and a matching scissor.
func (d *Device) Viewport(x, y, width, height int) {
	v := viewport{X: float32(x), Y: float32(y), Width: float32(width), Height: float32(height), MaxDepth: 1}
	d.ctx.call(slotDeviceContextRSSetViewports, 1, uintptr(unsafe.Pointer(&v)))
	d.Scissor(x, y, width, height)
}

// Scissor limits rasterization.
func (d *Device) Scissor(x, y, width, height int) {
	r := rect{int32(max(x, 0)), int32(max(y, 0)), int32(x + width), int32(y + height)}
	d.ctx.call(slotDeviceContextRSSetScissorRects, 1, uintptr(unsafe.Pointer(&r)))
}

// Each state call crosses into Windows, so bindings that have not changed are
// not sent again. Forget drops the record; releasing or retargeting requires it.
type bound struct {
	pipeline Pipeline
	textures [16]*object
	samplers [16]*object
	vertex   [2]struct {
		buffer *object
		stride uint32
	}
	index     *object
	wide      bool
	constants [14]*object
	// Arguments live here so a call does not allocate.
	arg    *object
	stride uint32
	offset uint32
}

// Forget makes the next bindings reach the context again.
func (d *Device) Forget() { d.bound = bound{} }

// Use makes a pipeline current.
func (d *Device) Use(p *Pipeline) {
	ctx, last := d.ctx, &d.bound.pipeline
	if p.layout != last.layout || last.vs == nil {
		ctx.call(slotDeviceContextIASetInputLayout, uintptr(unsafe.Pointer(p.layout)))
	}
	if p.lines != last.lines || last.vs == nil {
		topology := uintptr(4)
		if p.lines {
			topology = 2
		}
		ctx.call(slotDeviceContextIASetPrimitiveTopology, topology)
	}
	if p.vs != last.vs {
		ctx.call(slotDeviceContextVSSetShader, uintptr(unsafe.Pointer(p.vs)), 0, 0)
	}
	if p.ps != last.ps || last.vs == nil {
		ctx.call(slotDeviceContextPSSetShader, uintptr(unsafe.Pointer(p.ps)), 0, 0)
	}
	if p.raster != last.raster {
		ctx.call(slotDeviceContextRSSetState, uintptr(unsafe.Pointer(p.raster)))
	}
	if p.depth != last.depth {
		ctx.call(slotDeviceContextOMSetDepthStencilState, uintptr(unsafe.Pointer(p.depth)), 0)
	}
	if p.blend != last.blend {
		ctx.call(slotDeviceContextOMSetBlendState, uintptr(unsafe.Pointer(p.blend)), 0, 0xffffffff)
	}
	*last = *p
}

// VertexBuffer binds a vertex stream.
func (d *Device) VertexBuffer(slot int, b *Buffer, stride int) {
	v := &d.bound.vertex[slot]
	if v.buffer == b.buf && v.stride == uint32(stride) {
		return
	}
	v.buffer, v.stride = b.buf, uint32(stride)
	d.bound.arg, d.bound.stride, d.bound.offset = b.buf, uint32(stride), 0
	d.ctx.call(slotDeviceContextIASetVertexBuffers, uintptr(slot), 1, uintptr(unsafe.Pointer(&d.bound.arg)),
		uintptr(unsafe.Pointer(&d.bound.stride)), uintptr(unsafe.Pointer(&d.bound.offset)))
}

// IndexBuffer binds 16 or 32 bit indices.
func (d *Device) IndexBuffer(b *Buffer, wide bool) {
	if d.bound.index == b.buf && d.bound.wide == wide {
		return
	}
	d.bound.index, d.bound.wide = b.buf, wide
	format := uintptr(57)
	if wide {
		format = uintptr(FormatR32UInt)
	}
	d.ctx.call(slotDeviceContextIASetIndexBuffer, uintptr(unsafe.Pointer(b.buf)), format, 0)
}

// Constants binds a constant buffer to both stages. Its contents may change
// while it stays bound.
func (d *Device) Constants(slot int, b *Buffer) {
	if d.bound.constants[slot] == b.buf {
		return
	}
	d.bound.constants[slot], d.bound.arg = b.buf, b.buf
	d.ctx.call(slotDeviceContextVSSetConstantBuffers, uintptr(slot), 1, uintptr(unsafe.Pointer(&d.bound.arg)))
	d.ctx.call(slotDeviceContextPSSetConstantBuffers, uintptr(slot), 1, uintptr(unsafe.Pointer(&d.bound.arg)))
}

// Texture binds a sampled image and its sampler to the fragment stage.
func (d *Device) Texture(slot int, i *Image, s Sampler) {
	var view *object
	if i != nil {
		view = i.srv
	}
	if d.bound.textures[slot] != view || view == nil {
		d.bound.textures[slot], d.bound.arg = view, view
		d.ctx.call(slotDeviceContextPSSetShaderResources, uintptr(slot), 1, uintptr(unsafe.Pointer(&d.bound.arg)))
	}
	if d.bound.samplers[slot] != s.o {
		d.bound.samplers[slot], d.bound.arg = s.o, s.o
		d.ctx.call(slotDeviceContextPSSetSamplers, uintptr(slot), 1, uintptr(unsafe.Pointer(&d.bound.arg)))
	}
}

// ArrayTextures binds images past the single slots Texture tracks.
func (d *Device) ArrayTextures(first int, images []*Image) {
	var views [16]*object
	for i, image := range images {
		if image != nil {
			views[i] = image.srv
		}
	}
	d.ctx.call(slotDeviceContextPSSetShaderResources, uintptr(first), uintptr(len(images)), uintptr(unsafe.Pointer(&views[0])))
}

// Sampler binds a sampling state to the fragment stage on its own.
func (d *Device) Sampler(slot int, s Sampler) {
	if d.bound.samplers[slot] != s.o {
		d.bound.samplers[slot], d.bound.arg = s.o, s.o
		d.ctx.call(slotDeviceContextPSSetSamplers, uintptr(slot), 1, uintptr(unsafe.Pointer(&d.bound.arg)))
	}
}

// Unbind drops fragment textures so their images can become targets.
func (d *Device) Unbind() {
	var views [16]*object
	d.ctx.call(slotDeviceContextPSSetShaderResources, 0, uintptr(len(views)), uintptr(unsafe.Pointer(&views[0])))
	d.ctx.call(slotDeviceContextPSSetShaderResources, 16, uintptr(len(views)), uintptr(unsafe.Pointer(&views[0])))
	d.bound.textures = [16]*object{}
}

// VertexData binds a raw buffer to the vertex stage.
func (d *Device) VertexData(slot int, b *Buffer) {
	d.ctx.call(slotDeviceContextVSSetShaderResources, uintptr(slot), 1, uintptr(unsafe.Pointer(&b.srv)))
}

// Draw issues unindexed vertices.
func (d *Device) Draw(count, first int) {
	d.ctx.call(slotDeviceContextDraw, uintptr(count), uintptr(first))
}

// DrawIndexed issues an indexed, optionally instanced, draw.
func (d *Device) DrawIndexed(count, instances, first, baseVertex, firstInstance int) {
	d.ctx.call(slotDeviceContextDrawIndexedInstanced, uintptr(count), uintptr(instances), uintptr(first), uintptr(baseVertex), uintptr(firstInstance))
}
