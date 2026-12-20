package platform

import "github.com/go-gl/glfw/v3.4/glfw"

// OpenGLWindow opens a window with an OpenGL 3.3 Core context, the
// compatibility renderer.
func OpenGLWindow(c Config) (*Window, error) {
	c.OpenGL33 = true
	w, err := open(c)
	if err != nil {
		return nil, err
	}
	w.MakeContextCurrent()
	w.SetVSync(c.VSync)
	return w, nil
}

func contextHints() {
	glfw.WindowHint(glfw.ClientAPI, glfw.OpenGLAPI)
	glfw.WindowHint(glfw.ContextVersionMajor, 3)
	glfw.WindowHint(glfw.ContextVersionMinor, 3)
	glfw.WindowHint(glfw.OpenGLProfile, glfw.OpenGLCoreProfile)
	glfw.WindowHint(glfw.OpenGLForwardCompatible, glfw.True)
}

// SetVSync switches the swap interval of the window's current context.
func (w *Window) SetVSync(on bool) {
	if on {
		glfw.SwapInterval(1)
	} else {
		glfw.SwapInterval(0)
	}
}
