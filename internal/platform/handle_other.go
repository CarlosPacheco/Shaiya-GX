//go:build !windows

package platform

// NativeHandle is only used by DirectX 11.
func (w *Window) NativeHandle() uintptr { return 0 }
