package d3d11

import (
	"fmt"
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

// Device owns the immediate context and the swap chain. All methods must run
// on the thread that opened it.
type Device struct {
	dev, ctx, swap *object
	back           *Image // swap chain buffer view
	width, height  int
	bound          bound
	swapFlags      uint32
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
		width, height = max(width, 1), max(height, 1)
		d.width, d.height = width, height
		// The flip model keeps the CPU ahead of the GPU and may tear without
		// vsync; older systems get the next best presentation.
		const flipDiscard, discard, allowTearing = 4, 0, 2048
		for _, mode := range []struct{ buffers, effect, flags uint32 }{
			{3, flipDiscard, allowTearing}, {3, flipDiscard, 0}, {2, discard, 0},
		} {
			desc := &swapChainDesc{Width: uint32(width), Height: uint32(height), Format: FormatRGBA8,
				Sample: sampleDesc{Count: 1}, BufferUsage: 0x20, BufferCount: mode.buffers, OutputWindow: hwnd,
				Windowed: 1, SwapEffect: mode.effect, Flags: mode.flags}
			hr, _, _ = procCreateSwap.Call(0, hardware, 0, 0, uintptr(unsafe.Pointer(&levels[0])), 1, sdk,
				uintptr(unsafe.Pointer(desc)), uintptr(unsafe.Pointer(&d.swap)), uintptr(unsafe.Pointer(&d.dev)),
				uintptr(unsafe.Pointer(&level)), uintptr(unsafe.Pointer(&d.ctx)))
			if int32(hr) >= 0 {
				d.swapFlags = mode.flags
				break
			}
		}
	}
	if err := check("create device", hr); err != nil {
		return nil, err
	}
	d.limitLatency(2)
	return d, nil
}

// Close releases the device.
func (d *Device) Close() {
	d.back.Close()
	for _, o := range []*object{d.swap, d.ctx, d.dev} {
		o.Release()
	}
	*d = Device{}
}

// BackBuffer returns the swap chain target at the requested size.
func (d *Device) BackBuffer(width, height int) (*Image, error) {
	if d.swap == nil {
		return nil, fmt.Errorf("d3d11: no swap chain")
	}
	if width != d.width || height != d.height {
		d.Targets(nil, nil)
		d.back.Close()
		d.back = nil
		hr := d.swap.call(slotSwapChainResizeBuffers, 0, uintptr(width), uintptr(height), 0, uintptr(d.swapFlags))
		if err := check("ResizeBuffers", hr); err != nil {
			return nil, err
		}
		d.width, d.height = width, height
	}
	if d.back == nil {
		var tex *object
		hr := d.swap.call(slotSwapChainGetBuffer, 0, uintptr(unsafe.Pointer(&iidTexture2D)), uintptr(unsafe.Pointer(&tex)))
		if err := check("GetBuffer", hr); err != nil {
			return nil, err
		}
		img := &Image{d: d, tex: tex, W: width, H: height, Samples: 1, Format: FormatRGBA8}
		hr = d.dev.call(slotDeviceCreateRenderTargetView, uintptr(unsafe.Pointer(tex)), 0, uintptr(unsafe.Pointer(&img.rtv)))
		if err := check("CreateRenderTargetView", hr); err != nil {
			img.Close()
			return nil, err
		}
		d.back = img
	}
	return d.back, nil
}

// Present shows the back buffer.
func (d *Device) Present(vsync bool) error {
	var sync, flags uintptr
	if vsync {
		sync = 1
	} else if d.swapFlags != 0 {
		flags = 0x200 // DXGI_PRESENT_ALLOW_TEARING
	}
	return check("Present", d.swap.call(slotSwapChainPresent, sync, flags))
}

// AdapterName returns the GPU's DXGI description.
func (d *Device) AdapterName() string {
	// IDXGIDevice GUID; GetAdapter and GetDesc follow IUnknown and IDXGIObject.
	iid := syscall.GUID{Data1: 0x54ec77fa, Data2: 0x1377, Data3: 0x44e6,
		Data4: [8]byte{0x8c, 0x32, 0x88, 0xfd, 0x5f, 0x44, 0xc8, 0x4c}}
	const slotGetAdapter, slotGetDesc = 7, 8
	var device, adapter *object
	if int32(d.dev.call(slotDeviceQueryInterface, uintptr(unsafe.Pointer(&iid)), uintptr(unsafe.Pointer(&device)))) < 0 {
		return ""
	}
	defer device.Release()
	if int32(device.call(slotGetAdapter, uintptr(unsafe.Pointer(&adapter)))) < 0 {
		return ""
	}
	defer adapter.Release()
	var desc struct {
		Description                             [128]uint16
		VendorID, DeviceID, SubSysID, Revision  uint32
		VideoMemory, SystemMemory, SharedMemory uintptr
		LuidLow                                 uint32
		LuidHigh                                int32
	}
	if int32(adapter.call(slotGetDesc, uintptr(unsafe.Pointer(&desc)))) < 0 {
		return ""
	}
	return syscall.UTF16ToString(desc.Description[:])
}

// limitLatency bounds the frames queued ahead of the display, as Vulkan does.
func (d *Device) limitLatency(frames int) {
	// IDXGIDevice1; SetMaximumFrameLatency follows the IDXGIDevice methods.
	iid := syscall.GUID{Data1: 0x77db970f, Data2: 0x6276, Data3: 0x48ba,
		Data4: [8]byte{0xba, 0x28, 0x07, 0x01, 0x43, 0xb4, 0x39, 0x2c}}
	const slotSetMaximumFrameLatency = 12
	var device *object
	if int32(d.dev.call(slotDeviceQueryInterface, uintptr(unsafe.Pointer(&iid)), uintptr(unsafe.Pointer(&device)))) < 0 {
		return
	}
	defer device.Release()
	device.call(slotSetMaximumFrameLatency, uintptr(frames))
}
