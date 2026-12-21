package platform

import "unsafe"

// NativeHandle returns the window's HWND.
func (w *Window) NativeHandle() uintptr { return uintptr(unsafe.Pointer(w.GetWin32Window())) }
