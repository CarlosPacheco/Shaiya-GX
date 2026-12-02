//go:build gx_bgfx && cgo && (windows || darwin || (linux && !x11 && !wayland))

package bgfxgpu

/*
#include <bgfx/c99/bgfx.h>

static void gx_debug_line_layout(bgfx_vertex_layout_t *layout) {
	bgfx_vertex_layout_begin(layout, bgfx_get_renderer_type());
	bgfx_vertex_layout_add(layout, BGFX_ATTRIB_POSITION, 3, BGFX_ATTRIB_TYPE_FLOAT, false, false);
	bgfx_vertex_layout_add(layout, BGFX_ATTRIB_COLOR0, 4, BGFX_ATTRIB_TYPE_FLOAT, false, false);
	bgfx_vertex_layout_end(layout);
}

static void gx_debug_lines(bgfx_view_id_t view, bgfx_program_handle_t program,
                           const bgfx_transient_vertex_buffer_t *buffer, uint32_t count) {
	bgfx_set_transient_vertex_buffer(0, buffer, 0, count);
	bgfx_set_state(BGFX_STATE_WRITE_RGB | BGFX_STATE_MSAA | BGFX_STATE_PT_LINES |
		BGFX_STATE_BLEND_FUNC(BGFX_STATE_BLEND_SRC_ALPHA, BGFX_STATE_BLEND_INV_SRC_ALPHA), 0);
	bgfx_submit(view, program, 0, BGFX_DISCARD_ALL);
}
*/
import "C"

import (
	"fmt"
	"unsafe"

	"github.com/Spelunkern/Shaiya-GX/internal/render"
)

type DebugLines struct {
	program C.bgfx_program_handle_t
}

func NewDebugLines(vertex, fragment []byte) (*DebugLines, error) {
	program, err := createProgram(vertex, fragment)
	if err != nil {
		return nil, err
	}
	return &DebugLines{program: program}, nil
}

// Draw submits the x-ray overlay after the scene without changing depth.
func (d *DebugLines) Draw(pass *StaticModels, vertices []render.DebugLineVertex) error {
	if len(vertices) == 0 {
		return nil
	}
	var layout C.bgfx_vertex_layout_t
	C.gx_debug_line_layout(&layout)
	count := C.uint32_t(len(vertices))
	if C.bgfx_get_avail_transient_vertex_buffer(count, &layout) != count {
		return fmt.Errorf("bgfx collision line buffer is full")
	}
	var buffer C.bgfx_transient_vertex_buffer_t
	C.bgfx_alloc_transient_vertex_buffer(&buffer, count, &layout)
	copy(unsafe.Slice((*render.DebugLineVertex)(unsafe.Pointer(buffer.data)), len(vertices)), vertices)
	C.gx_debug_lines(pass.worldView(), d.program, &buffer, count)
	return nil
}

func (d *DebugLines) Close() {
	if d != nil && d.program.idx != invalidHandle {
		C.bgfx_destroy_program(d.program)
		d.program.idx = invalidHandle
	}
}
