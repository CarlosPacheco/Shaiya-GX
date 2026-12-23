package vulkan

import "github.com/Spelunkern/Shaiya-GX/internal/render/d3d11"

// dxHoverSide is the pointer neighborhood RequestHoverDepth covers.
const dxHoverSide = 9

// dxProbe reads a few depth texels without copying the whole image.
type dxProbe struct {
	target   *d3d11.Image
	readback *d3d11.Readback
	values   []float32
	side     int
	queued   bool // the GPU may still be producing the copy
	ready    bool // values hold the queued copy
}

const dxProbePixels = `Texture2D<float> t : register(t0);
cbuffer C : register(b0) { int2 origin; };
float main(float4 p : SV_Position) : SV_Target { return t.Load(int3(int2(p.xy) + origin, 0)); }`

func (x *dxDevice) probe(p *dxProbe, side int, depth *d3d11.Image, left, bottom int) error {
	if p.target == nil {
		target, err := x.d.NewFloatTarget(side, side)
		if err != nil {
			return err
		}
		readback, err := x.d.NewReadback(side, side)
		if err != nil {
			target.Close()
			return err
		}
		p.target, p.readback, p.side, p.values = target, readback, side, make([]float32, side*side)
	}
	pipeline := x.helpers["probe"]
	if pipeline == nil {
		var err error
		pipeline, err = x.shaders.Pipeline(d3d11.PipelineDesc{Vertex: dxBlitVertex, Fragment: dxProbePixels, WriteMask: 0xf})
		if err != nil {
			return err
		}
		x.helpers["probe"] = pipeline
	}
	origin := [2]int32{int32(left), int32(bottom)}
	if err := x.constants(bytesOf(origin[:])); err != nil {
		return err
	}
	x.screenDraw(p.target, pipeline, []*d3d11.Image{depth})
	x.d.Draw(3, 0)
	x.d.Unbind()
	x.d.Targets(nil, nil)
	p.readback.Copy(p.target)
	p.queued, p.ready = true, false
	return nil
}

func (p *dxProbe) value(column, row int, wait bool) (float32, bool) {
	if p.queued && p.readback.Read(p.values, wait) {
		p.queued, p.ready = false, true
	}
	if !p.ready || column >= p.side || row >= p.side {
		return 0, false
	}
	return p.values[row*p.side+column], true
}

func (p *dxProbe) close() {
	p.target.Close()
	p.readback.Close()
	*p = dxProbe{}
}

// hoverDepth reads the neighborhood copied by this frame's last submission.
func (x *dxDevice) hoverDepth(f *Frame, column, row int) (float32, bool) {
	v, ok := f.dx.(*dxFrame).hover.value(column, row, f.hoverWait)
	if ok && f.depth == 0 {
		v = 1 - v
	}
	return v, ok
}

// depthAt takes top-left window coordinates and waits: only clicks use it.
func (x *dxDevice) depthAt(f *Frame, px, py int) (float32, bool) {
	d := f.dx.(*dxFrame)
	if d.annotation == nil {
		return 0, false
	}
	_, h := f.Size()
	if err := x.probe(&d.point, 1, d.annotation, px, h-1-py); err != nil {
		return 0, false
	}
	return d.point.value(0, 0, true)
}
