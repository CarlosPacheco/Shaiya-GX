package d3d11

import (
	"errors"
	"fmt"
	"image"
	"runtime"
	"syscall"
	"unsafe"
)

var (
	d3d11DLL       = syscall.NewLazyDLL("d3d11.dll")
	compilerDLL    = syscall.NewLazyDLL("d3dcompiler_47.dll")
	procCreate     = d3d11DLL.NewProc("D3D11CreateDevice")
	procCreateSwap = d3d11DLL.NewProc("D3D11CreateDeviceAndSwapChain")
	procCompile    = compilerDLL.NewProc("D3DCompile")

	iidTexture2D = syscall.GUID{Data1: 0x6f15aaf2, Data2: 0xd208, Data3: 0x4e89,
		Data4: [8]byte{0x9a, 0xb4, 0x48, 0x95, 0x35, 0xd3, 0x4f, 0x9c}}
)

// Device owns the immediate context and the color target everything draws to.
// All methods must run on the thread that opened it.
type Device struct {
	dev, ctx, swap *object
	target, rtv    *object // offscreen color; copied to the swap chain to present
	width, height  int
	VSync          bool
}

// Open creates a device. A zero window renders offscreen only.
func Open(hwnd uintptr, width, height int) (*Device, error) {
	if err := procCreate.Find(); err != nil {
		return nil, err
	}
	if err := procCompile.Find(); err != nil {
		return nil, err
	}
	d := &Device{}
	levels := [...]uint32{0xb000} // feature level 11_0
	var level uint32
	const hardware, sdk = 1, 7
	var hr uintptr
	if hwnd == 0 {
		hr, _, _ = procCreate.Call(0, hardware, 0, 0, uintptr(unsafe.Pointer(&levels[0])), 1, sdk,
			uintptr(unsafe.Pointer(&d.dev)), uintptr(unsafe.Pointer(&level)), uintptr(unsafe.Pointer(&d.ctx)))
	} else {
		desc := &swapChainDesc{Width: uint32(width), Height: uint32(height), Format: FormatRGBA8,
			Sample: sampleDesc{Count: 1}, BufferUsage: 0x20, BufferCount: 1, OutputWindow: hwnd, Windowed: 1}
		hr, _, _ = procCreateSwap.Call(0, hardware, 0, 0, uintptr(unsafe.Pointer(&levels[0])), 1, sdk,
			uintptr(unsafe.Pointer(desc)), uintptr(unsafe.Pointer(&d.swap)), uintptr(unsafe.Pointer(&d.dev)),
			uintptr(unsafe.Pointer(&level)), uintptr(unsafe.Pointer(&d.ctx)))
	}
	if err := check("create device", hr); err != nil {
		return nil, err
	}
	if err := d.resizeTarget(width, height); err != nil {
		d.Close()
		return nil, err
	}
	return d, nil
}

// Close releases the device.
func (d *Device) Close() {
	for _, o := range []*object{d.rtv, d.target, d.swap, d.ctx, d.dev} {
		o.Release()
	}
	*d = Device{}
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

func (d *Device) resizeTarget(width, height int) error {
	width, height = max(width, 1), max(height, 1)
	d.ctx.call(slotDeviceContextOMSetRenderTargets, 0, 0, 0)
	d.rtv.Release()
	d.target.Release()
	d.rtv, d.target = nil, nil
	target, err := d.texture2D(&texture2DDesc{Width: uint32(width), Height: uint32(height), MipLevels: 1,
		ArraySize: 1, Format: FormatRGBA8, Sample: sampleDesc{Count: 1}, BindFlags: bindRenderTarget}, nil)
	if err != nil {
		return err
	}
	d.target = target
	hr := d.dev.call(slotDeviceCreateRenderTargetView, uintptr(unsafe.Pointer(target)), 0, uintptr(unsafe.Pointer(&d.rtv)))
	if err := check("CreateRenderTargetView", hr); err != nil {
		return err
	}
	d.width, d.height = width, height
	return nil
}

// BeginFrame follows window size changes, binds the target and clears it.
func (d *Device) BeginFrame(width, height int, clear [4]float32) error {
	if width != d.width || height != d.height {
		if err := d.resizeTarget(width, height); err != nil {
			return err
		}
		if d.swap != nil {
			hr := d.swap.call(slotSwapChainResizeBuffers, 0, uintptr(max(width, 1)), uintptr(max(height, 1)), 0, 0)
			if err := check("ResizeBuffers", hr); err != nil {
				return err
			}
		}
	}
	d.ctx.call(slotDeviceContextOMSetRenderTargets, 1, uintptr(unsafe.Pointer(&d.rtv)), 0)
	d.ctx.call(slotDeviceContextClearRenderTargetView, uintptr(unsafe.Pointer(d.rtv)), uintptr(unsafe.Pointer(&clear)))
	v := viewport{Width: float32(d.width), Height: float32(d.height), MaxDepth: 1}
	d.ctx.call(slotDeviceContextRSSetViewports, 1, uintptr(unsafe.Pointer(&v)))
	return nil
}

// Present shows the frame; it does nothing offscreen.
func (d *Device) Present() error {
	if d.swap == nil {
		return nil
	}
	var back *object
	hr := d.swap.call(slotSwapChainGetBuffer, 0, uintptr(unsafe.Pointer(&iidTexture2D)), uintptr(unsafe.Pointer(&back)))
	if err := check("GetBuffer", hr); err != nil {
		return err
	}
	d.ctx.call(slotDeviceContextCopyResource, uintptr(unsafe.Pointer(back)), uintptr(unsafe.Pointer(d.target)))
	back.Release()
	var sync uintptr
	if d.VSync {
		sync = 1
	}
	return check("Present", d.swap.call(slotSwapChainPresent, sync, 0))
}

// Capture reads the color target back.
func (d *Device) Capture() (*image.NRGBA, error) {
	staging, err := d.texture2D(&texture2DDesc{Width: uint32(d.width), Height: uint32(d.height), MipLevels: 1,
		ArraySize: 1, Format: FormatRGBA8, Sample: sampleDesc{Count: 1}, Usage: usageStaging, CPUAccessFlags: cpuRead}, nil)
	if err != nil {
		return nil, err
	}
	defer staging.Release()
	d.ctx.call(slotDeviceContextCopyResource, uintptr(unsafe.Pointer(staging)), uintptr(unsafe.Pointer(d.target)))
	var m mapped
	hr := d.ctx.call(slotDeviceContextMap, uintptr(unsafe.Pointer(staging)), 0, mapRead, 0, uintptr(unsafe.Pointer(&m)))
	if err := check("Map readback", hr); err != nil {
		return nil, err
	}
	defer d.ctx.call(slotDeviceContextUnmap, uintptr(unsafe.Pointer(staging)), 0)
	out := image.NewNRGBA(image.Rect(0, 0, d.width, d.height))
	for y := range d.height {
		row := unsafe.Slice((*byte)(unsafe.Add(m.Data, y*int(m.RowPitch))), d.width*4)
		copy(out.Pix[y*out.Stride:], row)
	}
	return out, nil
}

// Texture is a sampled 2D texture with its full authored mip chain.
type Texture struct {
	texture, view *object
	W, H          int
}

// Mip is one level of texel data; Pitch is bytes per row (of blocks for BC).
type Mip struct {
	Data  []byte
	Pitch int
}

// NewTexture uploads immutable texel data.
func (d *Device) NewTexture(width, height int, format uint32, mips []Mip) (*Texture, error) {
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
	tex, err := d.texture2D(&texture2DDesc{Width: uint32(width), Height: uint32(height), MipLevels: uint32(len(mips)),
		ArraySize: 1, Format: format, Sample: sampleDesc{Count: 1}, BindFlags: bindShaderResource}, data)
	if err != nil {
		return nil, err
	}
	t := &Texture{texture: tex, W: width, H: height}
	hr := d.dev.call(slotDeviceCreateShaderResourceView, uintptr(unsafe.Pointer(tex)), 0, uintptr(unsafe.Pointer(&t.view)))
	if err := check("CreateShaderResourceView", hr); err != nil {
		tex.Release()
		return nil, err
	}
	return t, nil
}

// Close releases the texture; nil is allowed.
func (t *Texture) Close() {
	if t != nil {
		t.view.Release()
		t.texture.Release()
		*t = Texture{}
	}
}

func compile(source, entry, target string) ([]byte, error) {
	src := []byte(source)
	e, t := append([]byte(entry), 0), append([]byte(target), 0)
	var code, messages *object
	const strictness, optimize3 = 1 << 11, 1 << 15
	hr, _, _ := procCompile.Call(uintptr(unsafe.Pointer(&src[0])), uintptr(len(src)), 0, 0, 0,
		uintptr(unsafe.Pointer(&e[0])), uintptr(unsafe.Pointer(&t[0])), strictness|optimize3, 0,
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
