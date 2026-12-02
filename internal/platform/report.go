package platform

import (
	"log"

	"github.com/go-gl/glfw/v3.4/glfw"
)

var platformNames = map[glfw.Platform]string{
	glfw.PlatformWin32: "win32", glfw.PlatformCocoa: "cocoa", glfw.PlatformWayland: "wayland",
	glfw.PlatformX11: "x11", glfw.PlatformNull: "null",
}

// reportDisplay logs the windowing system, every monitor and the window that
// was created, so display problems can be diagnosed from client.log alone.
func reportDisplay(w *glfw.Window, vsync bool) {
	// Diagnostics must never stop the client from starting.
	defer func() {
		if value := recover(); value != nil {
			log.Printf("display report failed: %v", value)
		}
	}()
	log.Printf("Window system: %s, GLFW %s", platformNames[glfw.GetPlatform()], glfw.GetVersionString())
	primary := glfw.GetPrimaryMonitor()
	for i, m := range glfw.GetMonitors() {
		mode := m.GetVideoMode()
		x, y := m.GetPos()
		mmW, mmH := m.GetPhysicalSize()
		sx, sy := m.GetContentScale()
		if mode == nil {
			log.Printf("Monitor %d: %q (no video mode)", i, m.GetName())
			continue
		}
		log.Printf("Monitor %d: %q %dx%d@%dHz at %d,%d size=%dx%dmm scale=%.2fx%.2f bits=%d/%d/%d primary=%t",
			i, m.GetName(), mode.Width, mode.Height, mode.RefreshRate, x, y, mmW, mmH, sx, sy,
			mode.RedBits, mode.GreenBits, mode.BlueBits, primary != nil && m.GetName() == primary.GetName() && samePos(m, primary))
	}
	ww, wh := w.GetSize()
	fw, fh := w.GetFramebufferSize()
	sx, sy := w.GetContentScale()
	fullscreen := w.GetMonitor() != nil
	log.Printf("Window: %dx%d framebuffer=%dx%d scale=%.2fx%.2f fullscreen=%t maximized=%t vsync_at_creation=%t",
		ww, wh, fw, fh, sx, sy, fullscreen, w.GetAttrib(glfw.Maximized) != 0, vsync,
	)
}

// samePos tells monitors apart when two share a name; GLFW hands out a new
// wrapper per call, so pointers cannot be compared.
func samePos(a, b *glfw.Monitor) bool {
	ax, ay := a.GetPos()
	bx, by := b.GetPos()
	return ax == bx && ay == by
}
