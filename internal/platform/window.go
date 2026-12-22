// Package platform owns OS windows, graphics contexts and input. GLFW requires every call on the main thread: call LockMainThread
// from an init function of package main.
package platform

import (
	"fmt"
	"log"
	"runtime"
	"time"

	"github.com/Spelunkern/Shaiya-GX/internal/platform/icon"
	"github.com/go-gl/glfw/v3.4/glfw"
)

// LockMainThread pins the calling goroutine (main) to the OS main thread.
func LockMainThread() { runtime.LockOSThread() }

type Window struct {
	*glfw.Window
	rememberSize  bool
	normalSize    windowState
	maximized     bool
	frameCallback frameCallback
	hiddenSince   time.Time

	screen               ScreenMode
	screenMode           DisplayMode // requested exclusive resolution
	windowedX, windowedY int
}

type Config struct {
	Title         string
	IconDir       string
	Width, Height int
	Hidden        bool // offscreen checks (screenshots)
	RememberSize  bool // persist ordinary desktop windows only
	RestoreSize   bool // explicit command-line dimensions override saved size
	OpenGL33      bool // compatibility renderer: create a GL context
	VSync         bool
}

// OpenVulkanWindow opens a window without a client graphics API for a Vulkan
// surface.
func OpenVulkanWindow(c Config) (*Window, error) {
	c.OpenGL33 = false
	return open(c)
}

func open(c Config) (*Window, error) {
	prepareGPU() // driver selection must precede GLFW initialization
	var saved windowState
	if c.RememberSize && c.RestoreSize && !c.Hidden {
		var err error
		saved, err = loadWindowState()
		if err != nil {
			log.Printf("restore window size: %v", err)
		} else if saved.Width != 0 {
			c.Width, c.Height = saved.Width, saved.Height
		}
	}
	if err := glfw.Init(); err != nil {
		return nil, fmt.Errorf("initialize GLFW: %w", err)
	}
	glfw.DefaultWindowHints()
	if c.OpenGL33 {
		contextHints()
	} else {
		glfw.WindowHint(glfw.ClientAPI, glfw.NoAPI)
	}
	glfw.WindowHint(glfw.Resizable, glfw.True)
	if c.Hidden {
		glfw.WindowHint(glfw.Visible, glfw.False)
	}
	// Desktops match these to the shaiya-gx.desktop launcher for its icon
	// (Wayland toplevels cannot set one themselves).
	glfw.WindowHintString(glfw.WaylandAppID, "shaiya-gx")
	glfw.WindowHintString(glfw.X11ClassName, "shaiya-gx")
	glfw.WindowHintString(glfw.X11InstanceName, "shaiya-gx")
	w, err := createWindow(c.Width, c.Height, c.Title)
	if err != nil {
		glfw.Terminate()
		return nil, fmt.Errorf("create native surface: %w", err)
	}
	// Wayland has no client window icons (the desktop entry supplies it); macOS
	// shows the icon in the Dock instead.
	if c.IconDir != "" && runtime.GOOS == "darwin" {
		setDockIcon(c.IconDir)
	} else if c.IconDir != "" && glfw.GetPlatform() != glfw.PlatformWayland {
		if icons := icon.Images(c.IconDir); len(icons) != 0 {
			w.SetIcon(icons)
		}
	}
	win := &Window{Window: w, rememberSize: c.RememberSize && !c.Hidden,
		normalSize: windowState{Width: c.Width, Height: c.Height}}
	if win.rememberSize {
		w.SetSizeCallback(func(_ *glfw.Window, width, height int) {
			if win.screen == ScreenWindowed && w.GetMonitor() == nil && width >= 320 && height >= 240 && w.GetAttrib(glfw.Maximized) == glfw.False && w.GetAttrib(glfw.Iconified) == glfw.False {
				win.normalSize.Width, win.normalSize.Height = width, height
			}
		})
		w.SetMaximizeCallback(func(_ *glfw.Window, maximized bool) {
			if win.screen == ScreenWindowed {
				win.maximized = maximized
			}
		})
		if saved.Maximized {
			w.Maximize()
			win.maximized = true
		}
	}
	if !c.Hidden && !win.maximized {
		win.maximizeOversized(c.Width, c.Height)
	}
	return win, nil
}

func createWindow(width, height int, title string) (window *glfw.Window, err error) {
	defer func() {
		if value := recover(); value != nil {
			if glfwError, ok := value.(*glfw.Error); ok && (glfwError.Code == glfw.FormatUnavailable || glfwError.Code == glfw.APIUnavailable || glfwError.Code == glfw.VersionUnavailable) {
				err = glfwError
				return
			}
			panic(value)
		}
	}()
	return glfw.CreateWindow(width, height, title, nil, nil)
}

func (w *Window) Close() {
	w.saveSize()
	w.frameCallback.close()
	w.Destroy()
	glfw.Terminate()
}

// Poll processes OS events; it returns false once the window should close.
func (w *Window) Poll() bool {
	glfw.PollEvents()
	return !w.ShouldClose()
}

// CanDraw reports whether the interactive window should render a frame.
func (w *Window) CanDraw() bool { return w.GetAttrib(glfw.Iconified) == 0 && w.frameReady() }

// AudioHidden detects native minimization immediately. On Wayland, a short
// grace period lets ordinary frame pacing continue when the window loses focus.
func (w *Window) AudioHidden(now time.Time) bool {
	if w.GetAttrib(glfw.Iconified) != 0 {
		return true
	}
	if w.frameReady() {
		w.hiddenSince = time.Time{}
		return false
	}
	if w.hiddenSince.IsZero() {
		w.hiddenSince = now
	}
	return now.Sub(w.hiddenSince) >= 180*time.Millisecond
}

// Time is seconds since GLFW initialization.
func Time() float64 { return glfw.GetTime() }
