package main

import (
	"github.com/Spelunkern/Shaiya-GX/internal/app"
	"github.com/Spelunkern/Shaiya-GX/internal/data/archive"
	"github.com/Spelunkern/Shaiya-GX/internal/platform"
	"github.com/Spelunkern/Shaiya-GX/internal/render"
	"github.com/Spelunkern/Shaiya-GX/internal/render/gl"
)

type clientGraphics struct {
	draw     func(int, int) error
	present  func()
	close    func()
	readback render.CaptureReadback
}

var clientNoAPI bool
var openClientGraphics = openGLClientGraphics

func openGLClientGraphics(win *platform.Window, cfg app.Config, arc *archive.Archive, debugGL bool) (*app.App, clientGraphics, error) {
	if err := render.Init(debugGL); err != nil {
		return nil, clientGraphics{}, err
	}
	a, err := app.New(cfg, arc)
	if err != nil {
		return nil, clientGraphics{}, err
	}
	return a, clientGraphics{
		draw: func(w, h int) error {
			gl.Viewport(0, 0, int32(w), int32(h))
			gl.ClearColor(0, 0, 0, 1)
			gl.ClearDepth(1)
			gl.Clear(gl.COLOR_BUFFER_BIT | gl.DEPTH_BUFFER_BIT)
			a.Draw(w, h)
			return nil
		},
		present:  win.SwapBuffers,
		close:    func() {},
		readback: &render.FramebufferReadback{},
	}, nil
}
