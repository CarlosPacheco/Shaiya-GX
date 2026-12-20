package gl

import "unsafe"

// The GL state the client changes and reads back, mirrored in memory. Asking
// the driver for it, or setting what is already set, costs CPU on every draw.
// Only these entry points may change that state.

const stateUnits = 32

type glState struct {
	activeUnit                       uint32
	textures                         [stateUnits]uint32
	program, vertexArray             uint32
	drawFramebuffer, readFramebuffer uint32
	renderbuffer                     uint32
	caps                             map[uint32]bool
	viewport, scissor                [4]int32
	viewportKnown, scissorKnown      bool
}

var state = glState{caps: map[uint32]bool{}}

// ResetState forgets the mirror for a new context, which starts at GL defaults.
func ResetState() { state = glState{caps: map[uint32]bool{}} }

func ActiveTexture(texture uint32) {
	if unit := texture - TEXTURE0; unit != state.activeUnit {
		rawActiveTexture(texture)
		state.activeUnit = unit
	}
}

func BindTexture(target uint32, texture uint32) {
	if target == TEXTURE_2D && state.activeUnit < stateUnits {
		if state.textures[state.activeUnit] == texture {
			return
		}
		state.textures[state.activeUnit] = texture
	}
	rawBindTexture(target, texture)
}

func UseProgram(program uint32) {
	if program != state.program {
		rawUseProgram(program)
		state.program = program
	}
}

func BindVertexArray(array uint32) {
	if array != state.vertexArray {
		rawBindVertexArray(array)
		state.vertexArray = array
	}
}

func BindFramebuffer(target uint32, framebuffer uint32) {
	draw := target == FRAMEBUFFER || target == DRAW_FRAMEBUFFER
	read := target == FRAMEBUFFER || target == READ_FRAMEBUFFER
	if (!draw || state.drawFramebuffer == framebuffer) && (!read || state.readFramebuffer == framebuffer) {
		return
	}
	rawBindFramebuffer(target, framebuffer)
	if draw {
		state.drawFramebuffer = framebuffer
	}
	if read {
		state.readFramebuffer = framebuffer
	}
}

func BindRenderbuffer(target uint32, renderbuffer uint32) {
	if renderbuffer != state.renderbuffer {
		rawBindRenderbuffer(target, renderbuffer)
		state.renderbuffer = renderbuffer
	}
}

func GetIntegerv(pname uint32, data *int32) {
	switch pname {
	case ACTIVE_TEXTURE:
		*data = int32(TEXTURE0 + state.activeUnit)
		return
	case TEXTURE_BINDING_2D:
		if state.activeUnit < stateUnits {
			*data = int32(state.textures[state.activeUnit])
			return
		}
	case CURRENT_PROGRAM:
		*data = int32(state.program)
		return
	case VERTEX_ARRAY_BINDING:
		*data = int32(state.vertexArray)
		return
	case DRAW_FRAMEBUFFER_BINDING:
		*data = int32(state.drawFramebuffer)
		return
	case READ_FRAMEBUFFER_BINDING:
		*data = int32(state.readFramebuffer)
		return
	case RENDERBUFFER_BINDING:
		*data = int32(state.renderbuffer)
		return
	case VIEWPORT:
		if state.viewportKnown {
			copyBox(data, state.viewport)
			return
		}
	case SCISSOR_BOX:
		if state.scissorKnown {
			copyBox(data, state.scissor)
			return
		}
	}
	rawGetIntegerv(pname, data)
}

func copyBox(data *int32, box [4]int32) { *(*[4]int32)(unsafe.Pointer(data)) = box }

func Viewport(x, y, width, height int32) {
	box := [4]int32{x, y, width, height}
	if !state.viewportKnown || box != state.viewport {
		rawViewport(x, y, width, height)
		state.viewport, state.viewportKnown = box, true
	}
}

func Scissor(x, y, width, height int32) {
	box := [4]int32{x, y, width, height}
	if !state.scissorKnown || box != state.scissor {
		rawScissor(x, y, width, height)
		state.scissor, state.scissorKnown = box, true
	}
}

func IsEnabled(cap uint32) bool {
	if on, known := state.caps[cap]; known {
		return on
	}
	on := rawIsEnabled(cap)
	state.caps[cap] = on
	return on
}

func Enable(cap uint32)  { setCap(cap, true) }
func Disable(cap uint32) { setCap(cap, false) }

func setCap(cap uint32, on bool) {
	if was, known := state.caps[cap]; known && was == on {
		return
	}
	if on {
		rawEnable(cap)
	} else {
		rawDisable(cap)
	}
	state.caps[cap] = on
}

// Deleting a bound object unbinds it, and its name may be reused.
func forget(n int32, names *uint32, bindings ...*uint32) {
	for _, name := range unsafe.Slice(names, n) {
		for _, bound := range bindings {
			if *bound == name {
				*bound = 0
			}
		}
	}
}

func DeleteTextures(n int32, textures *uint32) {
	rawDeleteTextures(n, textures)
	for i := range state.textures {
		forget(n, textures, &state.textures[i])
	}
}

func DeleteFramebuffers(n int32, framebuffers *uint32) {
	rawDeleteFramebuffers(n, framebuffers)
	forget(n, framebuffers, &state.drawFramebuffer, &state.readFramebuffer)
}

func DeleteRenderbuffers(n int32, renderbuffers *uint32) {
	rawDeleteRenderbuffers(n, renderbuffers)
	forget(n, renderbuffers, &state.renderbuffer)
}

func forgetVertexArrays(n int32, arrays *uint32) {
	rawDeleteVertexArrays(n, arrays)
	forget(n, arrays, &state.vertexArray)
}

// A current program survives deletion until replaced, so replace it first.
func DeleteProgram(program uint32) {
	if program != 0 && program == state.program {
		UseProgram(0)
	}
	rawDeleteProgram(program)
}
