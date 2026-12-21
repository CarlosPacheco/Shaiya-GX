package vulkan

import (
	"fmt"
	"image"
	"unsafe"

	img "github.com/Spelunkern/Shaiya-GX/internal/data/image"
	"github.com/Spelunkern/Shaiya-GX/internal/render/d3d11"
	vk "github.com/bbredesen/go-vk"
)

// Sampler handles that recorded sprite batches carry.
const (
	dxClamp vk.Sampler = iota + 1
	dxRepeat
	dxPoint
)

type dxDevice struct {
	owner    *Device
	d        *d3d11.Device
	shaders  *d3d11.Shaders
	views    map[vk.ImageView]*d3d11.Image // handles recorded in sprite batches
	nextView vk.ImageView
	samplers [8]d3d11.Sampler // bit 0 repeat, bit 1 nearest mip, bit 2 point
	scene    map[scenePipelineKey]*d3d11.Pipeline
	sprites  [spriteBlendCount * 2]*d3d11.Pipeline
	helpers  map[string]*d3d11.Pipeline

	uniforms, palette, push                    *d3d11.Buffer
	instances, streamVertices, streamIndices   *d3d11.Buffer
	cloth, crowdPalettes, crowdInstances, quad *d3d11.Buffer

	fallback, emptyTerrain *d3d11.Image
}

type dxMesh struct {
	vertices, indices *d3d11.Buffer
	wide              bool
}

type dxFrame struct {
	color, depth     *d3d11.Image // full size, single sampled
	sceneColor       *d3d11.Image // scaled scene, nil at full size
	sceneDepth       *d3d11.Image
	msColor, msDepth *d3d11.Image
	samples          int
	images           map[string]*d3d11.Image // post-processing scratch
	annotation       *d3d11.Image
	history          [2][2]*d3d11.Image // color, depth
}

func openDX11(hwnd uintptr) (*Device, error) {
	device, err := d3d11.Open(hwnd, 1, 1)
	if err != nil {
		return nil, err
	}
	name := device.AdapterName()
	if name == "" {
		name = "DirectX 11"
	}
	owner := &Device{name: name, bc: true, clip: true, maxIndirect: 1, vertexTint: true}
	x := &dxDevice{owner: owner, d: device, shaders: device.NewShaders(), views: map[vk.ImageView]*d3d11.Image{},
		scene: map[scenePipelineKey]*d3d11.Pipeline{}, helpers: map[string]*d3d11.Pipeline{}}
	owner.dx = x
	for i := range x.samplers {
		if x.samplers[i], err = device.NewSampler(i&4 != 0, i&1 != 0, i&2 != 0); err != nil {
			x.close()
			return nil, err
		}
	}
	for _, b := range []struct {
		out  **d3d11.Buffer
		kind d3d11.BufferKind
		size int
	}{{&x.uniforms, d3d11.ConstantBuffer, int(unsafe.Sizeof(SceneUniforms{}))},
		{&x.palette, d3d11.ConstantBuffer, paletteBytes}, {&x.push, d3d11.ConstantBuffer, 128}} {
		if *b.out, err = device.NewBuffer(b.kind, b.size); err != nil {
			x.close()
			return nil, err
		}
	}
	x.fallback, err = device.NewTexture(1, 1, d3d11.FormatRGBA8, []d3d11.Mip{{Data: []byte{255, 255, 255, 255}, Pitch: 4}})
	if err == nil {
		x.emptyTerrain, err = device.NewTexture(1, 1, d3d11.FormatR8UInt, []d3d11.Mip{{Data: []byte{0}, Pitch: 1}})
	}
	if err != nil {
		x.close()
		return nil, err
	}
	return owner, nil
}

// OpenDirectX11 opens an offscreen DirectX 11 device.
func OpenDirectX11() (*Device, error) { return openDX11(0) }

type dxWindow struct {
	x     *dxDevice
	vsync bool
}

// OpenDirectX11Window opens DirectX 11 presentation on a window without a
// client API.
func OpenDirectX11Window(hwnd uintptr) (*Window, error) {
	d, err := openDX11(hwnd)
	if err != nil {
		return nil, err
	}
	return &Window{device: d, dx: &dxWindow{x: d.dx.(*dxDevice), vsync: true}}, nil
}

func (w *dxWindow) setVSync(on bool) { w.vsync = on }
func (w *dxWindow) close()           {}

func (w *dxWindow) present(frame *Frame, width, height int, clear [4]float32, capture bool) (bool, *image.NRGBA, error) {
	x := w.x
	var shot *image.NRGBA
	var err error
	if capture {
		shot, err = x.capture(frameClear(frame, clear))
	} else {
		err = x.render(frame, clear)
	}
	if err != nil {
		return false, nil, err
	}
	back, err := x.d.BackBuffer(width, height)
	if err != nil {
		return false, nil, err
	}
	d := frame.dx.(*dxFrame)
	output := d.color
	if frame.brightness >= 0 {
		output = d.images["toned"]
	}
	if err := x.blit("present", back, nil, output, width, height); err != nil {
		return false, nil, err
	}
	return true, shot, x.d.Present(w.vsync)
}

func (x *dxDevice) close() {
	for _, p := range []*d3d11.Buffer{x.uniforms, x.palette, x.push, x.instances, x.streamVertices, x.streamIndices,
		x.cloth, x.crowdPalettes, x.crowdInstances, x.quad} {
		p.Close()
	}
	x.fallback.Close()
	x.emptyTerrain.Close()
	x.d.Close()
}

func (x *dxDevice) wrap(image *d3d11.Image) *SpriteTexture {
	x.nextView++
	x.views[x.nextView] = image
	t := &SpriteTexture{device: x.owner, dx: image}
	t.image.view = x.nextView
	return t
}

func (x *dxDevice) newTexture(source img.Texture) (*SpriteTexture, error) {
	var out *d3d11.Image
	var err error
	rgba := func(w, h int, levels [][]byte) (*d3d11.Image, error) {
		mips := make([]d3d11.Mip, len(levels))
		for i, level := range levels {
			mips[i] = d3d11.Mip{Data: level, Pitch: max(w>>i, 1) * 4}
		}
		return x.d.NewTexture(w, h, d3d11.FormatRGBA8, mips)
	}
	switch data := source.DDS; {
	case data != nil:
		format, block := uint32(0), 0
		switch data.Format {
		case img.FormatDXT1:
			format, block = d3d11.FormatBC1, 8
		case img.FormatDXT3:
			format, block = d3d11.FormatBC2, 16
		case img.FormatDXT5:
			format, block = d3d11.FormatBC3, 16
		}
		if block != 0 && data.W%4 == 0 && data.H%4 == 0 {
			mips := make([]d3d11.Mip, len(data.Levels))
			for i, level := range data.Levels {
				mips[i] = d3d11.Mip{Data: level, Pitch: (max(data.W>>i, 1) + 3) / 4 * block}
			}
			out, err = x.d.NewTexture(data.W, data.H, format, mips)
			break
		}
		levels := data.Levels
		if data.Format != img.FormatRGBA {
			levels = make([][]byte, len(data.Levels))
			for i := range levels {
				if levels[i], err = data.LevelRGBA(i); err != nil {
					return nil, fmt.Errorf("decode texture level %d: %w", i, err)
				}
			}
		}
		out, err = rgba(data.W, data.H, levels)
	case source.RGBA != nil:
		out, err = rgba(source.RGBA.W, source.RGBA.H, [][]byte{source.RGBA.Pix})
	default:
		err = fmt.Errorf("empty DirectX 11 texture")
	}
	if err != nil {
		return nil, err
	}
	return x.wrap(out), nil
}

func (x *dxDevice) newTerrainBits(side uint32, blocks []byte) (*SpriteTexture, error) {
	out, err := x.d.NewTexture(int(side), int(side), d3d11.FormatR8UInt, []d3d11.Mip{{Data: blocks, Pitch: int(side)}})
	if err != nil {
		return nil, err
	}
	return x.wrap(out), nil
}

func (x *dxDevice) closeTexture(t *SpriteTexture) {
	delete(x.views, t.image.view)
	// Images that belong to a frame are released with it.
	if image, ok := t.dx.(*d3d11.Image); ok && !t.borrowed {
		image.Close()
	}
}

func (x *dxDevice) newMesh(vertices []byte, indices []uint32, stride int, skinned bool) (*Mesh, error) {
	if len(vertices) == 0 || len(vertices)%stride != 0 || len(indices) == 0 {
		return nil, fmt.Errorf("invalid DirectX 11 mesh")
	}
	limit := uint32(len(vertices) / stride)
	maxIndex := uint32(0)
	for _, index := range indices {
		maxIndex = max(maxIndex, index)
	}
	if maxIndex >= limit {
		return nil, fmt.Errorf("mesh index %d is outside its vertex buffer", maxIndex)
	}
	m := &Mesh{device: x.owner, indexCount: uint32(len(indices)), skinned: skinned, vertexSize: len(vertices)}
	out := &dxMesh{wide: maxIndex > 0xffff}
	var data []byte
	if out.wide {
		data = bytesOf(indices)
	} else {
		narrow := make([]uint16, len(indices))
		for i, index := range indices {
			narrow[i] = uint16(index)
		}
		data = bytesOf(narrow)
	}
	var err error
	if out.vertices, err = x.d.NewBuffer(d3d11.VertexBuffer, len(vertices)); err == nil {
		err = out.vertices.Write(vertices)
	}
	if err == nil {
		if out.indices, err = x.d.NewBuffer(d3d11.IndexBuffer, len(data)); err == nil {
			err = out.indices.Write(data)
		}
	}
	if err != nil {
		out.vertices.Close()
		out.indices.Close()
		return nil, err
	}
	m.dx = out
	return m, nil
}

// Draws execute after recording, so a mesh still referenced gets new storage.
func (x *dxDevice) rewriteMesh(m *Mesh, vertices []byte) error {
	return m.dx.(*dxMesh).vertices.Write(vertices)
}

func (x *dxDevice) closeMesh(m *Mesh) {
	if out, ok := m.dx.(*dxMesh); ok {
		out.vertices.Close()
		out.indices.Close()
	}
}

func bytesOf[T any](s []T) []byte {
	if len(s) == 0 {
		return nil
	}
	return unsafe.Slice((*byte)(unsafe.Pointer(&s[0])), len(s)*int(unsafe.Sizeof(s[0])))
}

// stream grows a reusable buffer and fills it.
func (x *dxDevice) stream(b **d3d11.Buffer, kind d3d11.BufferKind, data []byte) error {
	if *b == nil || len(data) > (*b).Size {
		size := max(len(data), 1<<12)
		if *b != nil {
			size = max(size, (*b).Size*2)
			(*b).Close()
			*b = nil
		}
		out, err := x.d.NewBuffer(kind, size)
		if err != nil {
			return err
		}
		*b = out
	}
	return (*b).Write(data)
}

func (x *dxDevice) newFrame(width, height uint32, writeAlpha bool, samples int) (*Frame, error) {
	d := &dxFrame{samples: 1, images: map[string]*d3d11.Image{}}
	f := &Frame{device: x.owner, depth: 1, brightness: -1, writeAlpha: writeAlpha, dx: d,
		target: &offscreen{device: x.owner, width: width, height: height, samples: vk.SAMPLE_COUNT_1_BIT}}
	f.sampler, f.repeatSampler = dxClamp, dxRepeat
	var err error
	if d.color, err = x.d.NewColorTarget(int(width), int(height), 1); err == nil {
		d.depth, err = x.d.NewDepthTarget(int(width), int(height), 1)
	}
	if err == nil {
		f.fallback, err = x.newTexture(img.Texture{RGBA: &img.RGBA{W: 1, H: 1, Pix: []byte{255, 255, 255, 255}}})
	}
	if err == nil && samples > 1 {
		err = x.setSamples(f, samples)
	}
	if err != nil {
		x.closeFrame(f)
		return nil, err
	}
	return f, nil
}

func (x *dxDevice) closeFrame(f *Frame) {
	f.Reset()
	d := f.dx.(*dxFrame)
	if f.textureTarget != nil {
		// The sampled texture now owns the color image.
		if d.color != nil {
			f.textureTarget.borrowed = false
			d.color = nil
		}
		f.textureTarget.Close()
	}
	if f.fallback != nil {
		f.fallback.Close()
	}
	if f.annotation != nil {
		delete(x.views, f.annotation.texture.view)
	}
	for _, i := range []*d3d11.Image{d.color, d.depth, d.sceneColor, d.sceneDepth, d.msColor, d.msDepth, d.annotation,
		d.history[0][0], d.history[0][1], d.history[1][0], d.history[1][1]} {
		i.Close()
	}
	for _, i := range d.images {
		i.Close()
	}
	*f = Frame{}
}

func (x *dxDevice) setSceneSize(f *Frame, width, height int) error {
	d := f.dx.(*dxFrame)
	if w, h := f.Size(); width == w && height == h {
		if f.scaled != nil {
			d.sceneColor.Close()
			d.sceneDepth.Close()
			d.sceneColor, d.sceneDepth, f.scaled = nil, nil, nil
			return x.setSamples(f, 1)
		}
		return nil
	}
	if f.scaled != nil && f.scaled.width == uint32(width) && f.scaled.height == uint32(height) {
		return nil
	}
	color, err := x.d.NewColorTarget(width, height, 1)
	if err != nil {
		return err
	}
	depth, err := x.d.NewDepthTarget(width, height, 1)
	if err != nil {
		color.Close()
		return err
	}
	d.sceneColor.Close()
	d.sceneDepth.Close()
	d.sceneColor, d.sceneDepth = color, depth
	f.scaled = &offscreen{device: x.owner, width: uint32(width), height: uint32(height), samples: vk.SAMPLE_COUNT_1_BIT}
	samples := d.samples
	d.msColor.Close()
	d.msDepth.Close()
	d.msColor, d.msDepth, d.samples = nil, nil, 1
	return x.setSamples(f, samples)
}

func (x *dxDevice) sampleCounts() []int {
	var supported []int
	for _, n := range []int{2, 4, 8, 16} {
		if x.d.SampleSupported(n) {
			supported = append(supported, n)
		}
	}
	return supported
}

func (x *dxDevice) setSamples(f *Frame, samples int) error {
	d := f.dx.(*dxFrame)
	w, h := f.SceneSize()
	if samples == d.samples && (samples == 1 || d.msColor != nil && d.msColor.W == w && d.msColor.H == h) {
		return nil
	}
	var color, depth *d3d11.Image
	if samples > 1 {
		if !x.d.SampleSupported(samples) {
			return fmt.Errorf("DirectX 11 has no %dx antialiasing", samples)
		}
		var err error
		if color, err = x.d.NewColorTarget(w, h, samples); err != nil {
			return err
		}
		if depth, err = x.d.NewDepthTarget(w, h, samples); err != nil {
			color.Close()
			return err
		}
	}
	d.msColor.Close()
	d.msDepth.Close()
	d.msColor, d.msDepth, d.samples = color, depth, samples
	f.sceneTarget().samples = vk.SampleCountFlagBits(samples)
	return nil
}

func (x *dxDevice) newSceneColor(f *Frame) (*SpriteTexture, error) {
	w, h := f.SceneSize()
	image, err := x.d.NewColorTarget(w, h, 1)
	if err != nil {
		return nil, err
	}
	return x.wrap(image), nil
}

func (x *dxDevice) sampledTarget(f *Frame) *SpriteTexture {
	if f.textureTarget == nil {
		f.textureTarget = x.wrap(f.dx.(*dxFrame).color)
		f.textureTarget.borrowed = true
		f.textureTarget.image.image = 1
	}
	return f.textureTarget
}

func (x *dxDevice) requestDepth(f *Frame) error {
	if f.annotation != nil {
		return nil
	}
	d := f.dx.(*dxFrame)
	w, h := f.Size()
	depth, err := x.d.NewDepthTarget(w, h, 1)
	if err != nil {
		return err
	}
	d.annotation = depth
	x.nextView++
	x.views[x.nextView] = depth
	f.annotation = &nameDepth{device: x.owner, sampler: dxPoint, texture: attachment{view: x.nextView}}
	return nil
}

func (x *dxDevice) readDepth(f *Frame, column, row int) (float32, bool) {
	d := f.dx.(*dxFrame)
	if d.annotation == nil {
		return 0, false
	}
	data, err := x.d.Read(d.annotation, column, row, 1, 1)
	if err != nil {
		return 0, false
	}
	return *(*float32)(unsafe.Pointer(&data[0])), true
}

func (x *dxDevice) hoverDepth(f *Frame, column, row int) (float32, bool) {
	area := f.hoverArea
	v, ok := x.readDepth(f, int(area.Offset.X)+column, int(area.Offset.Y)+row)
	if ok && f.depth == 0 {
		v = 1 - v
	}
	return v, ok
}

// depthAt takes top-left window coordinates.
func (x *dxDevice) depthAt(f *Frame, px, py int) (float32, bool) {
	_, h := f.Size()
	return x.readDepth(f, px, h-1-py)
}

func (x *dxDevice) capture(f *Frame) (*image.NRGBA, error) {
	clear := [4]float32{}
	if f.background != nil {
		clear = *f.background
	}
	if err := x.render(f, clear); err != nil {
		return nil, err
	}
	d := f.dx.(*dxFrame)
	output := d.color
	if f.brightness >= 0 {
		output = d.images["toned"]
	}
	w, h := f.Size()
	data, err := x.d.Read(output, 0, 0, w, h)
	if err != nil {
		return nil, err
	}
	out := image.NewNRGBA(image.Rect(0, 0, w, h))
	for y := range h {
		copy(out.Pix[y*out.Stride:(y+1)*out.Stride], data[(h-1-y)*w*4:])
	}
	return out, nil
}

// dxDetached gives a frame new color storage after its image left with a texture.
func dxDetached(f *Frame) {
	d := f.dx.(*dxFrame)
	x := f.device.dx.(*dxDevice)
	w, h := f.Size()
	color, err := x.d.NewColorTarget(w, h, 1)
	if err != nil {
		f.RecordError(err)
	}
	d.color = color
}
