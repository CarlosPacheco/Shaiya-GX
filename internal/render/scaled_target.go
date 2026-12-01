package render

import (
	"fmt"

	"github.com/Spelunkern/Shaiya-GX/internal/render/gl"
)

// ScaledTarget renders the 3D scene below the window resolution (the Details
// option). Resolve stretches its color to the bound target with linear
// filtering and its depth without filtering, so name/hover depth reads and the
// UI drawn afterwards keep working at full resolution.
type ScaledTarget struct {
	fbo, color, depth  uint32
	width, height      int32
	bytes              uint64
	parent, readParent int32
	viewport, scissor  [4]int32
	scissored          bool
}

func NewScaledTarget(width, height int) (*ScaledTarget, error) {
	if width <= 0 || height <= 0 {
		return nil, fmt.Errorf("scaled target: invalid %dx%d", width, height)
	}
	t := &ScaledTarget{width: int32(width), height: int32(height)}
	gl.CreateFramebuffers(1, &t.fbo)
	gl.CreateRenderbuffers(1, &t.color)
	gl.CreateRenderbuffers(1, &t.depth)
	// Formats match the frame target so the depth blit is legal.
	gl.NamedRenderbufferStorage(t.color, gl.RGBA8, t.width, t.height)
	gl.NamedRenderbufferStorage(t.depth, gl.DEPTH_COMPONENT32F, t.width, t.height)
	gl.NamedFramebufferRenderbuffer(t.fbo, gl.COLOR_ATTACHMENT0, gl.RENDERBUFFER, t.color)
	gl.NamedFramebufferRenderbuffer(t.fbo, gl.DEPTH_ATTACHMENT, gl.RENDERBUFFER, t.depth)
	if status := gl.CheckNamedFramebufferStatus(t.fbo, gl.FRAMEBUFFER); status != gl.FRAMEBUFFER_COMPLETE {
		t.Delete()
		return nil, fmt.Errorf("scaled target: framebuffer %#x", status)
	}
	t.bytes = uint64(width) * uint64(height) * 8
	addGPUBytes(t.bytes)
	return t, nil
}

func (t *ScaledTarget) Matches(width, height int) bool {
	return t != nil && int(t.width) == width && int(t.height) == height
}

// Begin redirects drawing into the scaled target, cleared like the frame
// target (opaque black, current depth clear value).
func (t *ScaledTarget) Begin() {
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

// Resolve stretches the scene over the viewport that was active at Begin and
// binds that target again.
func (t *ScaledTarget) Resolve() {
	gl.Disable(gl.SCISSOR_TEST)
	v := t.viewport
	gl.BlitNamedFramebuffer(t.fbo, uint32(t.parent), 0, 0, t.width, t.height, v[0], v[1], v[0]+v[2], v[1]+v[3], gl.COLOR_BUFFER_BIT, gl.LINEAR)
	gl.BlitNamedFramebuffer(t.fbo, uint32(t.parent), 0, 0, t.width, t.height, v[0], v[1], v[0]+v[2], v[1]+v[3], gl.DEPTH_BUFFER_BIT, gl.NEAREST)
	gl.BindFramebuffer(gl.DRAW_FRAMEBUFFER, uint32(t.parent))
	gl.BindFramebuffer(gl.READ_FRAMEBUFFER, uint32(t.readParent))
	gl.Viewport(v[0], v[1], v[2], v[3])
	gl.Scissor(t.scissor[0], t.scissor[1], t.scissor[2], t.scissor[3])
	if t.scissored {
		gl.Enable(gl.SCISSOR_TEST)
	}
}

func (t *ScaledTarget) Delete() {
	if t == nil {
		return
	}
	gl.DeleteFramebuffers(1, &t.fbo)
	gl.DeleteRenderbuffers(1, &t.color)
	gl.DeleteRenderbuffers(1, &t.depth)
	removeGPUBytes(t.bytes)
	*t = ScaledTarget{}
}
