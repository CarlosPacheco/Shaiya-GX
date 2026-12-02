//go:build gx_bgfx && cgo && (windows || darwin || (linux && !x11 && !wayland))

package bgfxgpu

/*
#include <stdlib.h>
#include "capture.h"
*/
import "C"

import (
	"fmt"
	"time"
	"unsafe"

	"github.com/Spelunkern/Shaiya-GX/internal/render"
)

// CaptureReadback borrows the device's single screenshot slot.
type CaptureReadback struct {
	device *Device
}

func (d *Device) CaptureReadback() *CaptureReadback {
	return &CaptureReadback{device: d}
}

var _ render.CaptureReadback = (*CaptureReadback)(nil)

// Start schedules a screenshot of the current frame after all views.
func (r *CaptureReadback) Start(width, height int) error {
	d := r.device
	if width != d.width || height != d.height || width <= 0 || height <= 0 {
		return fmt.Errorf("invalid bgfx screenshot size %dx%d", width, height)
	}
	if d.capturePending {
		return fmt.Errorf("previous bgfx capture is still pending")
	}
	d.capturePending = true
	C.gx_capture_request()
	return nil
}

// Poll returns nil until the render thread has copied the backbuffer.
func (r *CaptureReadback) Poll() (*render.CapturedFrame, error) {
	d := r.device
	if !d.capturePending {
		return nil, nil
	}
	var w, h C.uint32_t
	var failed C.bool
	data := C.gx_capture_take(&w, &h, &failed)
	if bool(failed) {
		d.capturePending = false
		return nil, fmt.Errorf("bgfx screenshot readback failed")
	}
	if data == nil {
		return nil, nil
	}
	d.capturePending = false
	ptr := unsafe.Pointer(data)
	defer C.free(ptr)
	return render.NewTopDownFrame(int(w), int(h), C.GoBytes(ptr, C.int(uint64(w)*uint64(h)*4))), nil
}

// Finish advances bgfx until the capture callback publishes the image.
func (r *CaptureReadback) Finish() (*render.CapturedFrame, error) {
	deadline := time.Now().Add(5 * time.Second)
	for {
		frame, err := r.Poll()
		if frame != nil || err != nil || !r.device.capturePending {
			return frame, err
		}
		if time.Now().After(deadline) {
			return nil, fmt.Errorf("bgfx screenshot did not complete")
		}
		r.device.EndFrame()
	}
}

// Close leaves cancellation and callback storage cleanup to Device.Close.
func (r *CaptureReadback) Close() {}
