package d3d11

import (
	"errors"
	"runtime"
	"unsafe"
)

// Image is a 2D texture with whichever views its use needs.
type Image struct {
	d             *Device
	tex           *object
	srv, rtv, dsv *object
	W, H, Samples int
	Format        uint32
	depth         bool
}

// Close releases the views and storage; nil is allowed.
func (i *Image) Close() {
	if i == nil {
		return
	}
	if i.d != nil {
		i.d.Forget()
	}
	i.srv.Release()
	i.rtv.Release()
	i.dsv.Release()
	i.tex.Release()
	*i = Image{}
}

func (d *Device) texture2D(desc *texture2DDesc, data []subresource) (*object, error) {
	var initial *subresource
	if len(data) != 0 {
		initial = &data[0]
	}
	var out *object
	hr := d.dev.call(slotDeviceCreateTexture2D, uintptr(unsafe.Pointer(desc)),
		uintptr(unsafe.Pointer(initial)), uintptr(unsafe.Pointer(&out)))
	return out, check("CreateTexture2D", hr)
}

// Mip is one level of texel data; Pitch is bytes per row (of blocks for BC).
type Mip struct {
	Data  []byte
	Pitch int
}

// NewTexture uploads sampled texel data.
func (d *Device) NewTexture(width, height int, format uint32, mips []Mip) (*Image, error) {
	if len(mips) == 0 {
		return nil, errors.New("d3d11: texture without levels")
	}
	var pin runtime.Pinner
	defer pin.Unpin()
	data := make([]subresource, len(mips))
	for i, m := range mips {
		pin.Pin(&m.Data[0])
		data[i] = subresource{Data: unsafe.Pointer(&m.Data[0]), Pitch: uint32(m.Pitch)}
	}
	// BC textures need a top level in whole blocks.
	if format == FormatBC1 || format == FormatBC2 || format == FormatBC3 {
		if width%4 != 0 || height%4 != 0 {
			return nil, errors.New("d3d11: block texture size is not a multiple of four")
		}
	}
	tex, err := d.texture2D(&texture2DDesc{Width: uint32(width), Height: uint32(height), MipLevels: uint32(len(mips)),
		ArraySize: 1, Format: format, Sample: sampleDesc{Count: 1}, BindFlags: bindShaderResource}, data)
	if err != nil {
		return nil, err
	}
	img := &Image{d: d, tex: tex, W: width, H: height, Samples: 1, Format: format}
	hr := d.dev.call(slotDeviceCreateShaderResourceView, uintptr(unsafe.Pointer(tex)), 0, uintptr(unsafe.Pointer(&img.srv)))
	if err := check("CreateShaderResourceView", hr); err != nil {
		img.Close()
		return nil, err
	}
	return img, nil
}

// NewColorTarget creates an RGBA8 target; single-sampled ones can be sampled.
func (d *Device) NewColorTarget(width, height, samples int) (*Image, error) {
	bind := uint32(bindRenderTarget)
	if samples == 1 {
		bind |= bindShaderResource
	}
	tex, err := d.texture2D(&texture2DDesc{Width: uint32(width), Height: uint32(height), MipLevels: 1, ArraySize: 1,
		Format: FormatRGBA8, Sample: sampleDesc{Count: uint32(samples)}, BindFlags: bind}, nil)
	if err != nil {
		return nil, err
	}
	img := &Image{d: d, tex: tex, W: width, H: height, Samples: samples, Format: FormatRGBA8}
	err = check("CreateRenderTargetView", d.dev.call(slotDeviceCreateRenderTargetView, uintptr(unsafe.Pointer(tex)), 0, uintptr(unsafe.Pointer(&img.rtv))))
	if err == nil && samples == 1 {
		err = check("CreateShaderResourceView", d.dev.call(slotDeviceCreateShaderResourceView, uintptr(unsafe.Pointer(tex)), 0, uintptr(unsafe.Pointer(&img.srv))))
	}
	if err != nil {
		img.Close()
		return nil, err
	}
	return img, nil
}

// NewDepthTarget creates a float depth buffer that shaders can read.
func (d *Device) NewDepthTarget(width, height, samples int) (*Image, error) {
	tex, err := d.texture2D(&texture2DDesc{Width: uint32(width), Height: uint32(height), MipLevels: 1, ArraySize: 1,
		Format: formatR32Typeless, Sample: sampleDesc{Count: uint32(samples)}, BindFlags: bindDepthStencil | bindShaderResource}, nil)
	if err != nil {
		return nil, err
	}
	img := &Image{d: d, tex: tex, W: width, H: height, Samples: samples, Format: formatD32Float, depth: true}
	const srvTexture2D, srvTexture2DMS, dsvTexture2D, dsvTexture2DMS = 4, 6, 3, 5
	dsv := &depthViewDesc{Format: formatD32Float, Dimension: dsvTexture2D}
	srv := &viewDesc{Format: FormatR32Float, Dimension: srvTexture2D, Params: [4]uint32{0, 1}}
	if samples > 1 {
		dsv.Dimension, srv.Dimension = dsvTexture2DMS, srvTexture2DMS
	}
	err = check("CreateDepthStencilView", d.dev.call(slotDeviceCreateDepthStencilView, uintptr(unsafe.Pointer(tex)), uintptr(unsafe.Pointer(dsv)), uintptr(unsafe.Pointer(&img.dsv))))
	if err == nil {
		err = check("CreateShaderResourceView", d.dev.call(slotDeviceCreateShaderResourceView, uintptr(unsafe.Pointer(tex)), uintptr(unsafe.Pointer(srv)), uintptr(unsafe.Pointer(&img.srv))))
	}
	if err != nil {
		img.Close()
		return nil, err
	}
	return img, nil
}

// SampleSupported reports whether color targets allow this MSAA level.
func (d *Device) SampleSupported(samples int) bool {
	var levels uint32
	hr := d.dev.call(slotDeviceCheckMultisampleQualityLevels, uintptr(FormatRGBA8), uintptr(samples), uintptr(unsafe.Pointer(&levels)))
	return int32(hr) >= 0 && levels > 0
}

// Read copies a single-sampled image to memory, rows in storage order.
func (d *Device) Read(i *Image, x, y, width, height int) ([]byte, error) {
	format, bind := i.Format, uint32(0)
	if i.depth {
		format = formatR32Typeless
	}
	full := i.depth // depth resources only copy whole
	w, h := width, height
	if full {
		w, h = i.W, i.H
	}
	staging, err := d.texture2D(&texture2DDesc{Width: uint32(w), Height: uint32(h), MipLevels: 1, ArraySize: 1,
		Format: format, Sample: sampleDesc{Count: 1}, Usage: usageStaging, BindFlags: bind, CPUAccessFlags: cpuRead}, nil)
	if err != nil {
		return nil, err
	}
	defer staging.Release()
	ox, oy := 0, 0
	if full {
		d.ctx.call(slotDeviceContextCopyResource, uintptr(unsafe.Pointer(staging)), uintptr(unsafe.Pointer(i.tex)))
		ox, oy = x, y
	} else {
		b := box{Left: uint32(x), Top: uint32(y), Right: uint32(x + width), Bottom: uint32(y + height), Back: 1}
		d.ctx.call(slotDeviceContextCopySubresourceRegion, uintptr(unsafe.Pointer(staging)), 0, 0, 0, 0,
			uintptr(unsafe.Pointer(i.tex)), 0, uintptr(unsafe.Pointer(&b)))
	}
	var m mapped
	hr := d.ctx.call(slotDeviceContextMap, uintptr(unsafe.Pointer(staging)), 0, mapRead, 0, uintptr(unsafe.Pointer(&m)))
	if err := check("Map readback", hr); err != nil {
		return nil, err
	}
	defer d.ctx.call(slotDeviceContextUnmap, uintptr(unsafe.Pointer(staging)), 0)
	out := make([]byte, width*height*4)
	for row := range height {
		src := unsafe.Slice((*byte)(unsafe.Add(m.Data, (oy+row)*int(m.RowPitch)+ox*4)), width*4)
		copy(out[row*width*4:], src)
	}
	return out, nil
}

// Copy duplicates a same-sized region between images of one format.
func (d *Device) Copy(dst, src *Image, x, y, width, height int) {
	if x == 0 && y == 0 && width == src.W && height == src.H && dst.W == src.W && dst.H == src.H {
		d.ctx.call(slotDeviceContextCopyResource, uintptr(unsafe.Pointer(dst.tex)), uintptr(unsafe.Pointer(src.tex)))
		return
	}
	b := box{Left: uint32(x), Top: uint32(y), Right: uint32(x + width), Bottom: uint32(y + height), Back: 1}
	d.ctx.call(slotDeviceContextCopySubresourceRegion, uintptr(unsafe.Pointer(dst.tex)), 0, uintptr(x), uintptr(y), 0,
		uintptr(unsafe.Pointer(src.tex)), 0, uintptr(unsafe.Pointer(&b)))
}

// Resolve averages a multisampled color target into a plain one.
func (d *Device) Resolve(dst, src *Image) {
	d.ctx.call(slotDeviceContextResolveSubresource, uintptr(unsafe.Pointer(dst.tex)), 0, uintptr(unsafe.Pointer(src.tex)), 0, uintptr(FormatRGBA8))
}

// BufferKind is the pipeline stage a buffer feeds.
type BufferKind uint8

const (
	VertexBuffer BufferKind = iota
	IndexBuffer
	ConstantBuffer
	RawBuffer // ByteAddressBuffer
)

// Buffer is a CPU-writable GPU buffer.
type Buffer struct {
	d        *Device
	buf, srv *object
	Size     int
}

// NewBuffer allocates at least size bytes.
func (d *Device) NewBuffer(kind BufferKind, size int) (*Buffer, error) {
	size = (max(size, 16) + 15) &^ 15
	desc := &bufferDesc{ByteWidth: uint32(size), Usage: usageDynamic, CPUAccessFlags: cpuWrite}
	switch kind {
	case VertexBuffer:
		desc.BindFlags = bindVertex
	case IndexBuffer:
		desc.BindFlags = bindIndex
	case ConstantBuffer:
		desc.BindFlags = bindConstant
	case RawBuffer:
		desc.BindFlags, desc.MiscFlags = bindShaderResource, miscRawViews
	}
	b := &Buffer{d: d, Size: size}
	if err := check("CreateBuffer", d.dev.call(slotDeviceCreateBuffer, uintptr(unsafe.Pointer(desc)), 0, uintptr(unsafe.Pointer(&b.buf)))); err != nil {
		return nil, err
	}
	if kind == RawBuffer {
		const bufferEx, rawFlag = 11, 1
		view := &viewDesc{Format: formatR32Typeless, Dimension: bufferEx, Params: [4]uint32{0, uint32(size / 4), rawFlag}}
		if err := check("CreateShaderResourceView", d.dev.call(slotDeviceCreateShaderResourceView, uintptr(unsafe.Pointer(b.buf)), uintptr(unsafe.Pointer(view)), uintptr(unsafe.Pointer(&b.srv)))); err != nil {
			b.Close()
			return nil, err
		}
	}
	return b, nil
}

// Write replaces the start of the buffer, discarding its previous contents.
func (b *Buffer) Write(data []byte) error {
	if len(data) == 0 {
		return nil
	}
	if len(data) > b.Size {
		return errors.New("d3d11: buffer overflow")
	}
	var m mapped
	ctx := b.d.ctx
	if err := check("Map buffer", ctx.call(slotDeviceContextMap, uintptr(unsafe.Pointer(b.buf)), 0, mapWriteDiscard, 0, uintptr(unsafe.Pointer(&m)))); err != nil {
		return err
	}
	copy(unsafe.Slice((*byte)(m.Data), len(data)), data)
	ctx.call(slotDeviceContextUnmap, uintptr(unsafe.Pointer(b.buf)), 0)
	return nil
}

// Close releases the buffer; nil is allowed.
func (b *Buffer) Close() {
	if b != nil {
		if b.d != nil {
			b.d.Forget()
		}
		b.srv.Release()
		b.buf.Release()
		*b = Buffer{}
	}
}

// NewFloatTarget creates a sampled single channel render target.
func (d *Device) NewFloatTarget(width, height int) (*Image, error) {
	desc := &texture2DDesc{Width: uint32(width), Height: uint32(height), MipLevels: 1, ArraySize: 1,
		Format: FormatR32Float, Sample: sampleDesc{Count: 1}, BindFlags: 0x20} // render target
	tex, err := d.texture2D(desc, nil)
	if err != nil {
		return nil, err
	}
	img := &Image{d: d, tex: tex, W: width, H: height, Samples: 1, Format: FormatR32Float}
	if err := check("CreateRenderTargetView", d.dev.call(slotDeviceCreateRenderTargetView, uintptr(unsafe.Pointer(tex)), 0, uintptr(unsafe.Pointer(&img.rtv)))); err != nil {
		img.Close()
		return nil, err
	}
	return img, nil
}

// Readback is a CPU copy of a small single channel target.
type Readback struct {
	d    *Device
	tex  *object
	w, h int
}

// NewReadback creates a staging copy for targets of that size.
func (d *Device) NewReadback(width, height int) (*Readback, error) {
	tex, err := d.texture2D(&texture2DDesc{Width: uint32(width), Height: uint32(height), MipLevels: 1, ArraySize: 1,
		Format: FormatR32Float, Sample: sampleDesc{Count: 1}, Usage: usageStaging, CPUAccessFlags: cpuRead}, nil)
	if err != nil {
		return nil, err
	}
	return &Readback{d: d, tex: tex, w: width, h: height}, nil
}

// Copy queues the copy of a same sized float target.
func (r *Readback) Copy(src *Image) {
	r.d.ctx.call(slotDeviceContextCopyResource, uintptr(unsafe.Pointer(r.tex)), uintptr(unsafe.Pointer(src.tex)))
}

// Read returns the queued copy. Without wait it reports false while the GPU
// is still producing it.
func (r *Readback) Read(out []float32, wait bool) bool {
	const doNotWait = 0x100000
	flags := uintptr(doNotWait)
	if wait {
		flags = 0
	}
	var m mapped
	if int32(r.d.ctx.call(slotDeviceContextMap, uintptr(unsafe.Pointer(r.tex)), 0, mapRead, flags, uintptr(unsafe.Pointer(&m)))) < 0 {
		return false
	}
	for row := range r.h {
		copy(out[row*r.w:(row+1)*r.w], unsafe.Slice((*float32)(unsafe.Add(m.Data, row*int(m.RowPitch))), r.w))
	}
	r.d.ctx.call(slotDeviceContextUnmap, uintptr(unsafe.Pointer(r.tex)), 0)
	return true
}

// Close releases the copy; nil is allowed.
func (r *Readback) Close() {
	if r != nil {
		r.tex.Release()
	}
}
