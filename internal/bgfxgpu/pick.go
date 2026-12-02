//go:build gx_bgfx && cgo && (windows || darwin || (linux && !x11 && !wayland))

package bgfxgpu

/*
#include <stdlib.h>
#include <bgfx/c99/bgfx.h>
#include "views.h"

static bgfx_uniform_handle_t gx_pick_uniform(int index) {
	static const char *names[] = { "s_pickDepth", "u_pickRegion", "u_pickFlags" };
	return bgfx_create_uniform(names[index], index == 0 ? BGFX_UNIFORM_TYPE_SAMPLER : BGFX_UNIFORM_TYPE_VEC4, 1);
}

static uint32_t gx_pick_depth(bgfx_frame_buffer_handle_t target, bgfx_texture_handle_t color,
                              bgfx_texture_handle_t staging, bgfx_texture_handle_t depth,
                              bgfx_program_handle_t program, const bgfx_uniform_handle_t *uniforms,
                              const float *region, const float *flags, void *pixels, uint16_t side) {
	bgfx_set_view_frame_buffer(GX_VIEW_DEPTH_SAMPLE, target);
	bgfx_set_view_rect(GX_VIEW_DEPTH_SAMPLE, 0, 0, side, side, 0, 1);
	bgfx_set_texture(0, uniforms[0], depth, BGFX_SAMPLER_U_CLAMP | BGFX_SAMPLER_V_CLAMP |
		BGFX_SAMPLER_MIN_POINT | BGFX_SAMPLER_MAG_POINT);
	bgfx_set_uniform(uniforms[1], region, 1);
	bgfx_set_uniform(uniforms[2], flags, 1);
	bgfx_set_vertex_count(3);
	bgfx_set_state(BGFX_STATE_WRITE_RGB | BGFX_STATE_WRITE_A, 0);
	bgfx_submit(GX_VIEW_DEPTH_SAMPLE, program, 0, BGFX_DISCARD_ALL);
	bgfx_texture_region_t src = { .handle = color };
	bgfx_texture_region_t dst = { .handle = staging };
	bgfx_blit(GX_VIEW_DEPTH_TRANSFER, &dst, &src);
	return bgfx_read_texture(&dst, pixels);
}
*/
import "C"

import (
	"fmt"
	"math"
	"unsafe"
)

const pickSide = 9
const pickBytes = pickSide * pickSide * 4

type depthTransfer struct {
	staging           C.bgfx_texture_handle_t
	data              unsafe.Pointer
	left, top         int
	width, height     int
	frame, readyFrame uint32
	pending           bool
}

// DepthPicker transfers a small region under the pointer asynchronously.
type DepthPicker struct {
	device      *Device
	program     C.bgfx_program_handle_t
	target      C.bgfx_frame_buffer_handle_t
	uniforms    [3]C.bgfx_uniform_handle_t
	slots       [3]depthTransfer
	lastRequest uint32
	requested   bool
	bottomUp    bool
}

func (d *Device) NewDepthPicker(vertex, fragment []byte) (*DepthPicker, error) {
	program, err := createProgram(vertex, fragment)
	if err != nil {
		return nil, err
	}
	p := &DepthPicker{device: d, program: program, target: C.bgfx_frame_buffer_handle_t{idx: invalidHandle},
		bottomUp: bool(C.bgfx_get_caps().originBottomLeft)}
	for i := range p.uniforms {
		p.uniforms[i].idx = invalidHandle
	}
	for i := range p.slots {
		p.slots[i].staging.idx = invalidHandle
	}
	p.target = C.bgfx_create_frame_buffer(pickSide, pickSide, C.BGFX_TEXTURE_FORMAT_RGBA8, 0)
	if p.target.idx == invalidHandle {
		p.Close()
		return nil, fmt.Errorf("bgfx could not allocate depth sampling target")
	}
	for i := range p.uniforms {
		p.uniforms[i] = C.gx_pick_uniform(C.int(i))
		if p.uniforms[i].idx == invalidHandle {
			p.Close()
			return nil, fmt.Errorf("bgfx could not create depth sampling uniforms")
		}
	}
	for i := range p.slots {
		slot := &p.slots[i]
		slot.staging = C.bgfx_create_texture_2d(pickSide, pickSide, false, 1, C.BGFX_TEXTURE_FORMAT_RGBA8,
			C.BGFX_TEXTURE_READ_BACK|C.BGFX_TEXTURE_BLIT_DST, nil, 0)
		slot.data = C.malloc(pickBytes)
		if slot.staging.idx == invalidHandle || slot.data == nil {
			p.Close()
			return nil, fmt.Errorf("bgfx could not allocate depth readback")
		}
	}
	return p, nil
}

// Request schedules at most one region per rendered frame. A busy transfer
// ring returns false without waiting. Coordinates use the top-left origin.
func (p *DepthPicker) Request(target *RenderTarget, x, y int) (bool, error) {
	if p.program.idx == invalidHandle || target == nil || target.handle.idx == invalidHandle || x < 0 || y < 0 || x >= target.color.width || y >= target.color.height {
		return false, fmt.Errorf("invalid bgfx depth sample coordinates")
	}
	if p.requested && p.lastRequest == p.device.frame {
		return false, nil
	}
	for i := range p.slots {
		slot := &p.slots[i]
		if slot.pending {
			continue
		}
		left, top := x-pickSide/2, y-pickSide/2
		region := [4]C.float{C.float(left), C.float(top), 1 / C.float(target.color.width), 1 / C.float(target.color.height)}
		var flags [4]C.float
		if p.bottomUp {
			flags[0] = 1
		}
		if target.reverseDepth {
			flags[1] = 1
		}
		ready := uint32(C.gx_pick_depth(p.target, C.bgfx_get_texture(p.target, 0), slot.staging, target.depth, p.program,
			&p.uniforms[0], &region[0], &flags[0], slot.data, pickSide))
		if ready == math.MaxUint32 {
			return false, fmt.Errorf("bgfx rejected the depth readback")
		}
		slot.left, slot.top, slot.pending = left, top, true
		slot.width, slot.height = target.color.width, target.color.height
		slot.frame, slot.readyFrame = p.device.frame, ready
		p.lastRequest, p.requested = p.device.frame, true
		return true, nil
	}
	return false, nil
}

type DepthRegion struct {
	Left, Top     int
	Width, Height int
	Frame         uint32
	values        [pickSide * pickSide]float32
}

func (r *DepthRegion) Depth(x, y int) (float32, bool) {
	column, row := x-r.Left, y-r.Top
	if x < 0 || y < 0 || x >= r.Width || y >= r.Height || column < 0 || column >= pickSide || row < 0 || row >= pickSide {
		return 0, false
	}
	return r.values[row*pickSide+column], true
}

func (p *DepthPicker) Poll() (DepthRegion, bool) {
	var latest *depthTransfer
	for i := range p.slots {
		slot := &p.slots[i]
		if slot.pending && int32(p.device.frame-slot.readyFrame) >= 0 {
			slot.pending = false
			if latest == nil || int32(slot.frame-latest.frame) > 0 {
				latest = slot
			}
		}
	}
	if latest == nil {
		return DepthRegion{}, false
	}
	result := DepthRegion{Left: latest.left, Top: latest.top, Width: latest.width, Height: latest.height, Frame: latest.frame}
	raw := unsafe.Slice((*byte)(latest.data), pickBytes)
	for y := range pickSide {
		src := y
		if p.bottomUp {
			src = pickSide - 1 - y
		}
		for x := range pickSide {
			offset := (src*pickSide + x) * 4
			value := uint32(raw[offset])<<16 | uint32(raw[offset+1])<<8 | uint32(raw[offset+2])
			result.values[y*pickSide+x] = float32(value) / 16777214
		}
	}
	return result, true
}

func (p *DepthPicker) Close() {
	if p == nil || p.program.idx == invalidHandle {
		return
	}
	for i := range p.slots {
		slot := &p.slots[i]
		for slot.pending && int32(p.device.frame-slot.readyFrame) < 0 {
			p.device.EndFrame()
		}
		C.free(slot.data)
		if slot.staging.idx != invalidHandle {
			C.bgfx_destroy_texture(slot.staging)
		}
	}
	if p.target.idx != invalidHandle {
		C.bgfx_destroy_frame_buffer(p.target)
	}
	for _, uniform := range p.uniforms {
		if uniform.idx != invalidHandle {
			C.bgfx_destroy_uniform(uniform)
		}
	}
	C.bgfx_destroy_program(p.program)
	p.program.idx = invalidHandle
}
