package render

import (
	"unsafe"

	"github.com/Spelunkern/Shaiya-GX/internal/render/gl"
)

type streamBuffer struct {
	id    uint32
	bytes uint64
}

func (u *streamBuffer) upload(size int, data unsafe.Pointer) {
	if u.id == 0 {
		gl.CreateBuffers(1, &u.id)
	}
	gl.NamedBufferData(u.id, size, data, gl.STREAM_DRAW)
	removeGPUBytes(u.bytes)
	u.bytes = uint64(size)
	addGPUBytes(u.bytes)
}

func (u *streamBuffer) delete() {
	if u.id != 0 {
		gl.DeleteBuffers(1, &u.id)
		removeGPUBytes(u.bytes)
		*u = streamBuffer{}
	}
}
