package render

import (
	"fmt"
	"log"
	"sort"
	"strings"

	"github.com/Spelunkern/Shaiya-GX/internal/render/gl"
)

// reportCapabilities writes what the driver offers, once at startup, so a
// plain client.log is enough to diagnose a user's graphics problem.
func reportCapabilities(extensions []string) {
	geti := func(name uint32) int32 {
		var v int32
		gl.GetIntegerv(name, &v)
		return v
	}
	var view [2]int32
	gl.GetIntegerv(0x0D3A, &view[0]) // GL_MAX_VIEWPORT_DIMS
	var aniso float32
	if hasExtension(extensions, "GL_EXT_texture_filter_anisotropic") {
		gl.GetFloatv(0x84FF, &aniso) // GL_MAX_TEXTURE_MAX_ANISOTROPY_EXT
	}
	log.Printf("OpenGL limits: texture=%d viewport=%dx%d renderbuffer=%d array_layers=%d texture_units=%d vertex_texture_units=%d combined_units=%d "+
		"samples=%d color_attachments=%d draw_buffers=%d vertex_attribs=%d uniform_block=%d vertex_uniforms=%d fragment_uniforms=%d anisotropy=%.0f",
		geti(gl.MAX_TEXTURE_SIZE), view[0], view[1], geti(0x84E8), geti(0x88FF), geti(0x8872), geti(0x8B4C), geti(0x8B4D),
		geti(gl.MAX_SAMPLES), geti(0x8CDF), geti(0x8824), geti(0x8869), geti(0x8A30), geti(0x8B4A), geti(0x8B49), aniso)
	sorted := append([]string(nil), extensions...)
	sort.Strings(sorted)
	log.Printf("OpenGL extensions (%d): %s", len(sorted), strings.Join(sorted, " "))
}

func hasExtension(list []string, name string) bool {
	for _, e := range list {
		if e == name {
			return true
		}
	}
	return false
}

// TakeGLErrors drains the driver's error queue and describes what was queued.
func TakeGLErrors() string {
	var out []string
	for i := 0; i < 8; i++ {
		e := gl.GetError()
		if e == 0 {
			break
		}
		out = append(out, fmt.Sprintf("%#x", e))
	}
	return strings.Join(out, ",")
}
