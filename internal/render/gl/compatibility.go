package gl

import "unsafe"

var compatibility bool

// InitCompatibility loads only commands in the OpenGL 3.3 Core specification.
func InitCompatibility(resolve func(string) unsafe.Pointer, debug bool) error {
	compatibility = true
	vertexLayouts = make(map[uint32]*vertexLayout)
	return initCommands(func(name string) unsafe.Pointer {
		if post33[name] && !(debug && name == "glDebugMessageCallback") {
			return nil
		}
		return resolve(name)
	}, post33)
}

// DefineCompressedTextureLevel uploads an authored DDS level on the 3.3 path.
func DefineCompressedTextureLevel(texture uint32, level, width, height int32, format uint32, size int32, data unsafe.Pointer) {
	withTexture(texture, func() {
		CompressedTexImage2D(TEXTURE_2D, level, format, width, height, 0, size, data)
	})
}

func withTexture(texture uint32, action func()) {
	var previous int32
	GetIntegerv(TEXTURE_BINDING_2D, &previous)
	BindTexture(TEXTURE_2D, texture)
	action()
	BindTexture(TEXTURE_2D, uint32(previous))
}

func withFramebuffer(target, framebuffer uint32, action func()) {
	var previous int32
	binding := uint32(DRAW_FRAMEBUFFER_BINDING)
	if target == READ_FRAMEBUFFER {
		binding = READ_FRAMEBUFFER_BINDING
	}
	GetIntegerv(binding, &previous)
	BindFramebuffer(target, framebuffer)
	action()
	BindFramebuffer(target, uint32(previous))
}

func withRenderbuffer(buffer uint32, action func()) {
	var previous int32
	GetIntegerv(RENDERBUFFER_BINDING, &previous)
	BindRenderbuffer(RENDERBUFFER, buffer)
	action()
	BindRenderbuffer(RENDERBUFFER, uint32(previous))
}

type vertexFormat struct {
	binding, kind, offset        uint32
	size                         int32
	integer, normalized, enabled bool
}

type vertexBinding struct {
	buffer, divisor uint32
	offset          int
	stride          int32
}

type vertexLayout struct {
	attributes [16]vertexFormat
	bindings   [16]vertexBinding
}

var vertexLayouts map[uint32]*vertexLayout

func withVertexArray(array uint32, action func()) {
	var previous int32
	GetIntegerv(VERTEX_ARRAY_BINDING, &previous)
	BindVertexArray(array)
	action()
	BindVertexArray(uint32(previous))
}

func applyVertexLayout(array uint32, changed func(uint32, vertexFormat) bool) {
	layout := vertexLayouts[array]
	withVertexArray(array, func() {
		var previous int32
		GetIntegerv(ARRAY_BUFFER_BINDING, &previous)
		for index, attribute := range layout.attributes {
			if !attribute.enabled || attribute.size == 0 || !changed(uint32(index), attribute) {
				continue
			}
			binding := layout.bindings[attribute.binding]
			if binding.buffer == 0 {
				continue
			}
			BindBuffer(ARRAY_BUFFER, binding.buffer)
			offset := uintptr(binding.offset) + uintptr(attribute.offset)
			if attribute.integer {
				VertexAttribIPointerWithOffset(uint32(index), attribute.size, attribute.kind, binding.stride, offset)
			} else {
				VertexAttribPointerWithOffset(uint32(index), attribute.size, attribute.kind, attribute.normalized, binding.stride, offset)
			}
			VertexAttribDivisor(uint32(index), binding.divisor)
		}
		BindBuffer(ARRAY_BUFFER, uint32(previous))
	})
}

func BindTextureUnit(unit uint32, texture uint32) {
	if !compatibility {
		nativeBindTextureUnit(unit, texture)
		return
	}
	ActiveTexture(TEXTURE0 + unit)
	BindTexture(TEXTURE_2D, texture)
}

func BindTextures(first uint32, count int32, textures *uint32) {
	if !compatibility {
		nativeBindTextures(first, count, textures)
		return
	}
	for i, texture := range unsafe.Slice(textures, count) {
		BindTextureUnit(first+uint32(i), texture)
	}
}

func BlitNamedFramebuffer(readFramebuffer uint32, drawFramebuffer uint32, srcX0 int32, srcY0 int32, srcX1 int32, srcY1 int32, dstX0 int32, dstY0 int32, dstX1 int32, dstY1 int32, mask uint32, filter uint32) {
	if !compatibility {
		nativeBlitNamedFramebuffer(readFramebuffer, drawFramebuffer, srcX0, srcY0, srcX1, srcY1, dstX0, dstY0, dstX1, dstY1, mask, filter)
		return
	}
	withFramebuffer(READ_FRAMEBUFFER, readFramebuffer, func() {
		withFramebuffer(DRAW_FRAMEBUFFER, drawFramebuffer, func() {
			BlitFramebuffer(srcX0, srcY0, srcX1, srcY1, dstX0, dstY0, dstX1, dstY1, mask, filter)
		})
	})
}

func CheckNamedFramebufferStatus(framebuffer uint32, target uint32) uint32 {
	if !compatibility {
		return nativeCheckNamedFramebufferStatus(framebuffer, target)
	}
	var status uint32
	withFramebuffer(DRAW_FRAMEBUFFER, framebuffer, func() { status = CheckFramebufferStatus(DRAW_FRAMEBUFFER) })
	return status
}

func CompressedTextureSubImage2D(texture uint32, level int32, xoffset int32, yoffset int32, width int32, height int32, format uint32, imageSize int32, data unsafe.Pointer) {
	if !compatibility {
		nativeCompressedTextureSubImage2D(texture, level, xoffset, yoffset, width, height, format, imageSize, data)
		return
	}
	withTexture(texture, func() {
		CompressedTexSubImage2D(TEXTURE_2D, level, xoffset, yoffset, width, height, format, imageSize, data)
	})
}

func CopyTextureSubImage2D(texture uint32, level int32, xoffset int32, yoffset int32, x int32, y int32, width int32, height int32) {
	if !compatibility {
		nativeCopyTextureSubImage2D(texture, level, xoffset, yoffset, x, y, width, height)
		return
	}
	withTexture(texture, func() { CopyTexSubImage2D(TEXTURE_2D, level, xoffset, yoffset, x, y, width, height) })
}

func CreateBuffers(n int32, buffers *uint32) {
	if !compatibility {
		nativeCreateBuffers(n, buffers)
		return
	}
	GenBuffers(n, buffers)
}

func CreateFramebuffers(n int32, framebuffers *uint32) {
	if !compatibility {
		nativeCreateFramebuffers(n, framebuffers)
		return
	}
	GenFramebuffers(n, framebuffers)
}

func CreateQueries(target uint32, n int32, ids *uint32) {
	if !compatibility {
		nativeCreateQueries(target, n, ids)
		return
	}
	GenQueries(n, ids)
}

func CreateRenderbuffers(n int32, renderbuffers *uint32) {
	if !compatibility {
		nativeCreateRenderbuffers(n, renderbuffers)
		return
	}
	GenRenderbuffers(n, renderbuffers)
}

func CreateTextures(target uint32, n int32, textures *uint32) {
	if !compatibility {
		nativeCreateTextures(target, n, textures)
		return
	}
	GenTextures(n, textures)
}

func CreateVertexArrays(n int32, arrays *uint32) {
	if !compatibility {
		nativeCreateVertexArrays(n, arrays)
		return
	}
	GenVertexArrays(n, arrays)
	for _, array := range unsafe.Slice(arrays, n) {
		vertexLayouts[array] = new(vertexLayout)
	}
}

func DeleteVertexArrays(n int32, arrays *uint32) {
	if compatibility {
		for _, array := range unsafe.Slice(arrays, n) {
			delete(vertexLayouts, array)
		}
	}
	nativeDeleteVertexArrays(n, arrays)
}

func EnableVertexArrayAttrib(vaobj uint32, index uint32) {
	if !compatibility {
		nativeEnableVertexArrayAttrib(vaobj, index)
		return
	}
	vertexLayouts[vaobj].attributes[index].enabled = true
	withVertexArray(vaobj, func() { EnableVertexAttribArray(index) })
	applyVertexLayout(vaobj, func(attributeIndex uint32, _ vertexFormat) bool { return attributeIndex == index })
}

func GenerateTextureMipmap(texture uint32) {
	if !compatibility {
		nativeGenerateTextureMipmap(texture)
		return
	}
	withTexture(texture, func() { GenerateMipmap(TEXTURE_2D) })
}

func GetNamedBufferParameteri64v(buffer uint32, pname uint32, params *int64) {
	if !compatibility {
		nativeGetNamedBufferParameteri64v(buffer, pname, params)
		return
	}
	BindBuffer(COPY_READ_BUFFER, buffer)
	GetBufferParameteri64v(COPY_READ_BUFFER, pname, params)
	BindBuffer(COPY_READ_BUFFER, 0)
}

func GetNamedBufferSubData(buffer uint32, offset int, size int, data unsafe.Pointer) {
	if !compatibility {
		nativeGetNamedBufferSubData(buffer, offset, size, data)
		return
	}
	BindBuffer(COPY_READ_BUFFER, buffer)
	GetBufferSubData(COPY_READ_BUFFER, offset, size, data)
	BindBuffer(COPY_READ_BUFFER, 0)
}

func GetNamedFramebufferParameteriv(framebuffer uint32, pname uint32, param *int32) {
	if !compatibility {
		nativeGetNamedFramebufferParameteriv(framebuffer, pname, param)
		return
	}
	withFramebuffer(DRAW_FRAMEBUFFER, framebuffer, func() { GetIntegerv(pname, param) })
}

func GetTextureSubImage(texture uint32, level int32, xoffset int32, yoffset int32, zoffset int32, width int32, height int32, depth int32, format uint32, xtype uint32, bufSize int32, pixels unsafe.Pointer) {
	if !compatibility {
		nativeGetTextureSubImage(texture, level, xoffset, yoffset, zoffset, width, height, depth, format, xtype, bufSize, pixels)
		return
	}
	var fbo uint32
	GenFramebuffers(1, &fbo)
	attachment := uint32(COLOR_ATTACHMENT0)
	if format == DEPTH_COMPONENT {
		attachment = DEPTH_ATTACHMENT
	}
	withFramebuffer(DRAW_FRAMEBUFFER, fbo, func() {
		FramebufferTexture2D(DRAW_FRAMEBUFFER, attachment, TEXTURE_2D, texture, level)
		if attachment == DEPTH_ATTACHMENT {
			DrawBuffer(NONE)
		}
	})
	withFramebuffer(READ_FRAMEBUFFER, fbo, func() {
		if attachment == DEPTH_ATTACHMENT {
			ReadBuffer(NONE)
		}
		ReadPixels(xoffset, yoffset, width, height, format, xtype, pixels)
	})
	DeleteFramebuffers(1, &fbo)
}

func NamedBufferData(buffer uint32, size int, data unsafe.Pointer, usage uint32) {
	if !compatibility {
		nativeNamedBufferData(buffer, size, data, usage)
		return
	}
	BindBuffer(COPY_WRITE_BUFFER, buffer)
	BufferData(COPY_WRITE_BUFFER, size, data, usage)
	BindBuffer(COPY_WRITE_BUFFER, 0)
}

func NamedBufferStorage(buffer uint32, size int, data unsafe.Pointer, flags uint32) {
	if !compatibility {
		nativeNamedBufferStorage(buffer, size, data, flags)
		return
	}
	usage := uint32(STATIC_DRAW)
	if flags != 0 {
		usage = DYNAMIC_DRAW
	}
	NamedBufferData(buffer, size, data, usage)
}

func NamedBufferSubData(buffer uint32, offset int, size int, data unsafe.Pointer) {
	if !compatibility {
		nativeNamedBufferSubData(buffer, offset, size, data)
		return
	}
	BindBuffer(COPY_WRITE_BUFFER, buffer)
	BufferSubData(COPY_WRITE_BUFFER, offset, size, data)
	BindBuffer(COPY_WRITE_BUFFER, 0)
}

func NamedFramebufferRenderbuffer(framebuffer uint32, attachment uint32, renderbuffertarget uint32, renderbuffer uint32) {
	if !compatibility {
		nativeNamedFramebufferRenderbuffer(framebuffer, attachment, renderbuffertarget, renderbuffer)
		return
	}
	withFramebuffer(DRAW_FRAMEBUFFER, framebuffer, func() { FramebufferRenderbuffer(DRAW_FRAMEBUFFER, attachment, renderbuffertarget, renderbuffer) })
}

func NamedFramebufferTexture(framebuffer uint32, attachment uint32, texture uint32, level int32) {
	if !compatibility {
		nativeNamedFramebufferTexture(framebuffer, attachment, texture, level)
		return
	}
	withFramebuffer(DRAW_FRAMEBUFFER, framebuffer, func() { FramebufferTexture2D(DRAW_FRAMEBUFFER, attachment, TEXTURE_2D, texture, level) })
}

func NamedRenderbufferStorage(renderbuffer uint32, internalformat uint32, width int32, height int32) {
	if !compatibility {
		nativeNamedRenderbufferStorage(renderbuffer, internalformat, width, height)
		return
	}
	withRenderbuffer(renderbuffer, func() { RenderbufferStorage(RENDERBUFFER, internalformat, width, height) })
}

func NamedRenderbufferStorageMultisample(renderbuffer uint32, samples int32, internalformat uint32, width int32, height int32) {
	if !compatibility {
		nativeNamedRenderbufferStorageMultisample(renderbuffer, samples, internalformat, width, height)
		return
	}
	withRenderbuffer(renderbuffer, func() { RenderbufferStorageMultisample(RENDERBUFFER, samples, internalformat, width, height) })
}

func ProgramUniform1i(program uint32, location int32, v0 int32) {
	if !compatibility {
		nativeProgramUniform1i(program, location, v0)
		return
	}
	var previous int32
	GetIntegerv(CURRENT_PROGRAM, &previous)
	UseProgram(program)
	Uniform1i(location, v0)
	UseProgram(uint32(previous))
}

func TextureParameteri(texture uint32, pname uint32, param int32) {
	if !compatibility {
		nativeTextureParameteri(texture, pname, param)
		return
	}
	withTexture(texture, func() { TexParameteri(TEXTURE_2D, pname, param) })
}

func TextureStorage2D(texture uint32, levels int32, internalformat uint32, width int32, height int32) {
	if !compatibility {
		nativeTextureStorage2D(texture, levels, internalformat, width, height)
		return
	}
	format, kind := uint32(RGBA), uint32(UNSIGNED_BYTE)
	switch internalformat {
	case DEPTH_COMPONENT32F, DEPTH_COMPONENT24:
		format, kind = DEPTH_COMPONENT, FLOAT
	case R8UI:
		format = RED_INTEGER
	}
	withTexture(texture, func() {
		for level := int32(0); level < levels; level++ {
			TexImage2D(TEXTURE_2D, level, int32(internalformat), width, height, 0, format, kind, nil)
			width, height = max(width/2, 1), max(height/2, 1)
		}
	})
}

func TextureSubImage2D(texture uint32, level int32, xoffset int32, yoffset int32, width int32, height int32, format uint32, xtype uint32, pixels unsafe.Pointer) {
	if !compatibility {
		nativeTextureSubImage2D(texture, level, xoffset, yoffset, width, height, format, xtype, pixels)
		return
	}
	withTexture(texture, func() { TexSubImage2D(TEXTURE_2D, level, xoffset, yoffset, width, height, format, xtype, pixels) })
}

func VertexArrayAttribBinding(vaobj uint32, attribindex uint32, bindingindex uint32) {
	if !compatibility {
		nativeVertexArrayAttribBinding(vaobj, attribindex, bindingindex)
		return
	}
	vertexLayouts[vaobj].attributes[attribindex].binding = bindingindex
	applyVertexLayout(vaobj, func(index uint32, _ vertexFormat) bool { return index == attribindex })
}

func VertexArrayAttribFormat(vaobj uint32, attribindex uint32, size int32, xtype uint32, normalized bool, relativeoffset uint32) {
	if !compatibility {
		nativeVertexArrayAttribFormat(vaobj, attribindex, size, xtype, normalized, relativeoffset)
		return
	}
	a := &vertexLayouts[vaobj].attributes[attribindex]
	a.size, a.kind, a.normalized, a.offset, a.integer = size, xtype, normalized, relativeoffset, false
	applyVertexLayout(vaobj, func(index uint32, _ vertexFormat) bool { return index == attribindex })
}

func VertexArrayAttribIFormat(vaobj uint32, attribindex uint32, size int32, xtype uint32, relativeoffset uint32) {
	if !compatibility {
		nativeVertexArrayAttribIFormat(vaobj, attribindex, size, xtype, relativeoffset)
		return
	}
	a := &vertexLayouts[vaobj].attributes[attribindex]
	a.size, a.kind, a.offset, a.integer = size, xtype, relativeoffset, true
	applyVertexLayout(vaobj, func(index uint32, _ vertexFormat) bool { return index == attribindex })
}

func VertexArrayBindingDivisor(vaobj uint32, bindingindex uint32, divisor uint32) {
	if !compatibility {
		nativeVertexArrayBindingDivisor(vaobj, bindingindex, divisor)
		return
	}
	vertexLayouts[vaobj].bindings[bindingindex].divisor = divisor
	applyVertexLayout(vaobj, func(_ uint32, attribute vertexFormat) bool { return attribute.binding == bindingindex })
}

func VertexArrayElementBuffer(vaobj uint32, buffer uint32) {
	if !compatibility {
		nativeVertexArrayElementBuffer(vaobj, buffer)
		return
	}
	withVertexArray(vaobj, func() { BindBuffer(ELEMENT_ARRAY_BUFFER, buffer) })
}

func VertexArrayVertexBuffer(vaobj uint32, bindingindex uint32, buffer uint32, offset int, stride int32) {
	if !compatibility {
		nativeVertexArrayVertexBuffer(vaobj, bindingindex, buffer, offset, stride)
		return
	}
	binding := &vertexLayouts[vaobj].bindings[bindingindex]
	binding.buffer, binding.offset, binding.stride = buffer, offset, stride
	applyVertexLayout(vaobj, func(_ uint32, attribute vertexFormat) bool { return attribute.binding == bindingindex })
}
