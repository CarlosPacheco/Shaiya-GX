package render

import (
	"fmt"

	"github.com/Spelunkern/Shaiya-GX/internal/render/gl"
)

// MaxSamples is the driver limit for multisampled color/depth renderbuffers.
func MaxSamples() int {
	var n int32
	gl.GetIntegerv(gl.MAX_SAMPLES, &n)
	return int(n)
}

// MSAATarget is an offscreen color + float depth target for the 3D scene,
// optionally multisampled and optionally smaller than the frame (render
// scale). The UI is drawn after Resolve, so text and HUD stay sharp.
type MSAATarget struct {
	fbo, color, depth  uint32
	mid, midColor      uint32 // single-sample resolve when MSAA is also scaled
	midDepth           uint32
	width, height      int32
	outW, outH         int32
	samples            int
	bytes              uint64
	parent, readParent int32
	viewport, scissor  [4]int32
	scissored          bool
}

// NewMSAATarget is a full-size multisampled target.
func NewMSAATarget(width, height, samples int) (*MSAATarget, error) {
	if samples < 2 {
		return nil, fmt.Errorf("msaa target: invalid %dx%d x%d", width, height, samples)
	}
	return NewSceneTarget(width, height, width, height, samples)
}

// NewSceneTarget renders width x height (samples 0 or 1 = no MSAA) and
// Resolve scales it to outW x outH in the frame target.
func NewSceneTarget(width, height, outW, outH, samples int) (*MSAATarget, error) {
	if width <= 0 || height <= 0 || outW <= 0 || outH <= 0 || samples < 0 {
		return nil, fmt.Errorf("scene target: invalid %dx%d -> %dx%d x%d", width, height, outW, outH, samples)
	}
	if samples == 1 {
		samples = 0
	}
	t := &MSAATarget{width: int32(width), height: int32(height), outW: int32(outW), outH: int32(outH), samples: samples}
	attach := func(fbo, color, depth *uint32, n int) error {
		gl.CreateFramebuffers(1, fbo)
		gl.CreateRenderbuffers(1, color)
		gl.CreateRenderbuffers(1, depth)
		// Formats match the frame target so the resolve blit is legal for depth too.
		gl.NamedRenderbufferStorageMultisample(*color, int32(n), gl.RGBA8, t.width, t.height)
		gl.NamedRenderbufferStorageMultisample(*depth, int32(n), gl.DEPTH_COMPONENT32F, t.width, t.height)
		gl.NamedFramebufferRenderbuffer(*fbo, gl.COLOR_ATTACHMENT0, gl.RENDERBUFFER, *color)
		gl.NamedFramebufferRenderbuffer(*fbo, gl.DEPTH_ATTACHMENT, gl.RENDERBUFFER, *depth)
		if status := gl.CheckNamedFramebufferStatus(*fbo, gl.FRAMEBUFFER); status != gl.FRAMEBUFFER_COMPLETE {
			return fmt.Errorf("scene target: framebuffer %#x", status)
		}
		return nil
	}
	if err := attach(&t.fbo, &t.color, &t.depth, samples); err != nil {
		t.Delete()
		return nil, err
	}
	t.bytes = uint64(width) * uint64(height) * 8 * uint64(max(samples, 1))
	if samples > 1 && t.scaled() {
		if err := attach(&t.mid, &t.midColor, &t.midDepth, 0); err != nil {
			t.Delete()
			return nil, err
		}
		t.bytes += uint64(width) * uint64(height) * 8
	}
	addGPUBytes(t.bytes)
	return t, nil
}

func (t *MSAATarget) scaled() bool { return t.width != t.outW || t.height != t.outH }

func (t *MSAATarget) Matches(width, height, samples int) bool {
	return t.MatchesScaled(width, height, width, height, samples)
}

func (t *MSAATarget) MatchesScaled(width, height, outW, outH, samples int) bool {
	if samples == 1 {
		samples = 0
	}
	return t != nil && int(t.width) == width && int(t.height) == height && int(t.outW) == outW && int(t.outH) == outH && t.samples == samples
}

// Begin redirects drawing into the target, cleared like the frame target
// (opaque black, current depth clear value).
func (t *MSAATarget) Begin() {
	gl.GetIntegerv(gl.DRAW_FRAMEBUFFER_BINDING, &t.parent)
	gl.GetIntegerv(gl.READ_FRAMEBUFFER_BINDING, &t.readParent)
	gl.GetIntegerv(gl.VIEWPORT, &t.viewport[0])
	gl.GetIntegerv(gl.SCISSOR_BOX, &t.scissor[0])
	t.scissored = gl.IsEnabled(gl.SCISSOR_TEST)
	var mask [4]bool
	var depthMask bool
	gl.GetBooleanv(gl.COLOR_WRITEMASK, &mask[0])
	gl.GetBooleanv(gl.DEPTH_WRITEMASK, &depthMask)
	gl.BindFramebuffer(gl.FRAMEBUFFER, t.fbo)
	gl.Viewport(0, 0, t.width, t.height)
	gl.Disable(gl.SCISSOR_TEST)
	gl.ColorMask(true, true, true, true)
	gl.DepthMask(true)
	black := [4]float32{0, 0, 0, 1}
	gl.ClearBufferfv(gl.COLOR, 0, &black[0])
	gl.Clear(gl.DEPTH_BUFFER_BIT)
	gl.ColorMask(mask[0], mask[1], mask[2], mask[3])
	gl.DepthMask(depthMask)
	if t.scissored {
		gl.Enable(gl.SCISSOR_TEST)
	}
}

// Resolve averages the samples and scales the scene into the target that was
// bound at Begin (color and depth, so later name/water depth reads still
// work) and binds it again.
func (t *MSAATarget) Resolve() {
	gl.Disable(gl.SCISSOR_TEST)
	source := t.fbo
	if t.mid != 0 {
		gl.BlitNamedFramebuffer(t.fbo, t.mid, 0, 0, t.width, t.height, 0, 0, t.width, t.height, gl.COLOR_BUFFER_BIT|gl.DEPTH_BUFFER_BIT, gl.NEAREST)
		source = t.mid
	}
	filter := uint32(gl.NEAREST)
	if t.scaled() {
		filter = gl.LINEAR
	}
	gl.BlitNamedFramebuffer(source, uint32(t.parent), 0, 0, t.width, t.height, 0, 0, t.outW, t.outH, gl.COLOR_BUFFER_BIT, filter)
	gl.BlitNamedFramebuffer(source, uint32(t.parent), 0, 0, t.width, t.height, 0, 0, t.outW, t.outH, gl.DEPTH_BUFFER_BIT, gl.NEAREST)
	gl.BindFramebuffer(gl.DRAW_FRAMEBUFFER, uint32(t.parent))
	gl.BindFramebuffer(gl.READ_FRAMEBUFFER, uint32(t.readParent))
	gl.Viewport(t.viewport[0], t.viewport[1], t.viewport[2], t.viewport[3])
	gl.Scissor(t.scissor[0], t.scissor[1], t.scissor[2], t.scissor[3])
	if t.scissored {
		gl.Enable(gl.SCISSOR_TEST)
	}
}

func (t *MSAATarget) Delete() {
	if t == nil {
		return
	}
	gl.DeleteFramebuffers(1, &t.fbo)
	gl.DeleteRenderbuffers(1, &t.color)
	gl.DeleteRenderbuffers(1, &t.depth)
	if t.mid != 0 {
		gl.DeleteFramebuffers(1, &t.mid)
		gl.DeleteRenderbuffers(1, &t.midColor)
		gl.DeleteRenderbuffers(1, &t.midDepth)
	}
	removeGPUBytes(t.bytes)
	*t = MSAATarget{}
}

// framebufferSamples reports the sample count of a bound framebuffer (0 for
// single-sampled), used to pick blit instead of copy for screen captures.
func framebufferSamples(fbo int32) int32 {
	var samples int32
	gl.GetNamedFramebufferParameteriv(uint32(fbo), gl.SAMPLES, &samples)
	return samples
}

// SupportedMSAASamples intersects the exact colour and depth format counts;
// GL_MAX_SAMPLES alone need not describe DEPTH_COMPONENT32F support.
func SupportedMSAASamples() []int {
	counts := func(format uint32) map[int]bool {
		var n int32
		gl.GetInternalformativ(gl.RENDERBUFFER, format, gl.NUM_SAMPLE_COUNTS, 1, &n)
		out := map[int]bool{}
		if n <= 0 {
			return out
		}
		values := make([]int32, n)
		gl.GetInternalformativ(gl.RENDERBUFFER, format, gl.SAMPLES, n, &values[0])
		for _, v := range values {
			out[int(v)] = true
		}
		return out
	}
	color, depth := counts(gl.RGBA8), counts(gl.DEPTH_COMPONENT32F)
	var supported []int
	for _, n := range []int{2, 4, 8, 16} {
		if color[n] && depth[n] {
			supported = append(supported, n)
		}
	}
	return supported
}
