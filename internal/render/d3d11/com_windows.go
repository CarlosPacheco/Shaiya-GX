package d3d11

import (
	"fmt"
	"syscall"
	"unsafe"
)

// object is the layout every COM interface pointer shares.
type object struct{ vtbl *[128]uintptr }

// call invokes a vtable slot. Arguments that point to Go memory must be
// converted to uintptr in the argument list itself (see the unsafe rules).
//
//go:uintptrescapes
func (o *object) call(slot int, args ...uintptr) uintptr {
	all := make([]uintptr, 1, len(args)+1)
	all[0] = uintptr(unsafe.Pointer(o))
	r, _, _ := syscall.SyscallN(o.vtbl[slot], append(all, args...)...)
	return r
}

// Release drops one reference; nil is allowed.
func (o *object) Release() {
	if o != nil {
		o.call(2)
	}
}

func check(what string, hr uintptr) error {
	if int32(hr) < 0 {
		return fmt.Errorf("d3d11: %s: HRESULT 0x%08X", what, uint32(hr))
	}
	return nil
}
