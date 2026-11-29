package main

import (
	"fmt"
	"log"
	"math"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/Spelunkern/Shaiya-GX/internal/app"
	"github.com/Spelunkern/Shaiya-GX/internal/data/archive"
	"github.com/Spelunkern/Shaiya-GX/internal/platform"
	"github.com/Spelunkern/Shaiya-GX/internal/render"
	"github.com/Spelunkern/Shaiya-GX/internal/render/gl"
	"github.com/go-gl/glfw/v3.4/glfw"
)

func runMapPreview(data, draft, stem string, width, height int, options render.InitOptions, embedded bool, parent uintptr) error {
	if parent != 0 && !embedded {
		return fmt.Errorf("map-parent requires map-embed")
	}
	if stem == "" {
		stem = strings.TrimSuffix(filepath.Base(draft), filepath.Ext(draft))
	}
	if stem == "." || stem == ".." || strings.ContainsAny(stem, "/\\:\x00") {
		return fmt.Errorf("invalid map asset stem %q", stem)
	}
	arc, err := archive.OpenDirectory(data)
	if err != nil {
		return err
	}
	defer arc.Close()
	if embedded {
		prepareMapEmbedding()
	}
	window, err := platform.Open(platform.Config{
		Title: "GX Studio — " + stem + " · WASD / Q E · Right-drag · Home to reset",
		Width: width, Height: height, VSync: true, Debug: options.Debug, Hidden: parent != 0,
	})
	if err != nil {
		return err
	}
	defer window.Close()
	fit := func() {}
	if parent != 0 {
		fit, err = attachMapParent(window, parent)
		if err != nil {
			return err
		}
	}
	if embedded {
		id := mapWindowID(window)
		if id == 0 {
			return fmt.Errorf("native map embedding is unavailable")
		}
		fmt.Printf("GX_STUDIO_WINDOW %d\n", id)
	}
	if err := render.InitWithOptions(options); err != nil {
		return err
	}
	view, err := app.New(app.Config{Volume: .18}, arc)
	if err != nil {
		return err
	}
	defer view.Close()
	var eye, home render.V3
	var loaded os.FileInfo
	reload := func() error {
		info, err := os.Stat(draft)
		if err != nil {
			return err
		}
		first := loaded == nil
		if !first && os.SameFile(loaded, info) && loaded.ModTime().Equal(info.ModTime()) && loaded.Size() == info.Size() {
			return nil
		}
		raw, err := os.ReadFile(draft)
		if err != nil {
			return err
		}
		start, err := view.LoadWorldLayout(stem, raw)
		loaded = info
		if err != nil {
			return err
		}
		log.Printf("map preview loaded %s (%d bytes)", stem, len(raw))
		if first {
			eye, home = start, start
		}
		return nil
	}
	if err := reload(); err != nil {
		return err
	}
	yaw, pitch := 0.0, -0.3
	var mouseX, mouseY float64
	var lastWidth, lastHeight int
	var looking, picking, undo, redo, escape bool
	var nextReload time.Time
	var viewProfile, toolsProfile string
	lastReported := render.V3{float32(math.Inf(1)), 0, 0}
	cameraInput := glfwCameraInput(window)
	if embedded {
		cameraInput = embeddedCameraInput(window)
	}
	last := time.Now()
	for window.Poll() {
		down := window.GetKey(glfw.KeyEscape) == glfw.Press
		if down && !escape {
			if !embedded {
				break
			}
			fmt.Println("GX_STUDIO_FINISH")
		}
		escape = down
		ctrl := window.GetKey(glfw.KeyLeftControl) == glfw.Press || window.GetKey(glfw.KeyRightControl) == glfw.Press
		shift := window.GetKey(glfw.KeyLeftShift) == glfw.Press || window.GetKey(glfw.KeyRightShift) == glfw.Press
		z := ctrl && window.GetKey(glfw.KeyZ) == glfw.Press
		redoDown := ctrl && window.GetKey(glfw.KeyY) == glfw.Press
		if (z && !undo) || (redoDown && !redo) {
			if redoDown || shift {
				fmt.Println("GX_STUDIO_REDO")
			} else {
				fmt.Println("GX_STUDIO_UNDO")
			}
		}
		undo, redo = z, redoDown
		now := time.Now()
		dt := min(now.Sub(last).Seconds(), .1)
		last = now
		if now.After(nextReload) {
			fit()
			nextReload = now.Add(80 * time.Millisecond)
			if raw, err := os.ReadFile(filepath.Join(filepath.Dir(draft), "view")); err == nil && string(raw) != viewProfile {
				var distance, glow, brightness, reflections int
				if n, _ := fmt.Sscan(string(raw), &distance, &glow, &brightness, &reflections); n == 4 {
					view.SetWorldLayoutView(distance, glow, brightness, reflections == 1)
					viewProfile = string(raw)
				}
			}
			if raw, err := os.ReadFile(filepath.Join(filepath.Dir(draft), "tools")); err == nil && string(raw) != toolsProfile {
				var sound, music, kind, index int
				if n, _ := fmt.Sscan(string(raw), &sound, &music, &kind, &index); n == 4 {
					view.SetWorldLayoutTools(sound == 1, music == 1, kind, index)
					toolsProfile = string(raw)
				}
			}
			if err := reload(); err != nil {
				log.Printf("reload WLD: %v", err)
			}
			pos := view.WorldLayoutAudioPosition(eye)
			if pos != lastReported {
				fmt.Printf("GX_STUDIO_LISTENER %.3f %.3f %.3f\n", pos[0], pos[1], pos[2])
				lastReported = pos
			}
		}
		input := cameraInput()
		w, h := window.GetFramebufferSize()
		if input.look && looking && w == lastWidth && h == lastHeight {
			dx, dy := input.x-mouseX, input.y-mouseY
			// Ignore jumps when the OS or window compositor relocates the pointer.
			if math.Abs(dx) <= 160 && math.Abs(dy) <= 160 {
				yaw += dx * .004
				pitch = max(-1.54, min(1.54, pitch-dy*.004))
			}
		}
		mouseX, mouseY, looking = input.x, input.y, input.look
		lastWidth, lastHeight = w, h
		if input.keys&(1<<6) != 0 {
			eye, yaw, pitch = home, 0, -.3
		}
		forward := render.V3{float32(math.Sin(yaw)), 0, float32(math.Cos(yaw))}
		right := render.V3{forward[2], 0, -forward[0]}
		direction := forward.Scale(float32(math.Cos(pitch)))
		direction[1] = float32(math.Sin(pitch))
		var motion render.V3
		for i := range 6 {
			if input.keys&(1<<i) != 0 {
				axis := [...]render.V3{direction, direction.Scale(-1), right, right.Scale(-1), {0, 1, 0}, {0, -1, 0}}[i]
				motion = motion.Add(axis)
			}
		}
		eye = view.MoveWorldLayoutCamera(eye, motion.Norm().Scale(float32(168*dt)))
		if w > 0 && h > 0 {
			if input.pick && !picking && !input.look {
				ww, wh := window.GetSize()
				if ww > 0 && wh > 0 {
					nx, ny := 2*input.x/float64(ww)-1, 1-2*input.y/float64(wh)
					if index, active := view.PickWorldLayoutRegion(eye, direction, nx, ny, w, h); active {
						if index >= 0 {
							fmt.Printf("GX_STUDIO_REGION %d\n", index)
						}
					} else if sx, sz, ok := view.PickWorldLayoutTerrain(eye, direction, nx, ny, w, h); ok {
						fmt.Printf("GX_STUDIO_TERRAIN %d %d\n", sx, sz)
					}
				}
			}
			gl.Viewport(0, 0, int32(w), int32(h))
			render.ClearBackground(render.V3{})
			view.DrawWorldLayout(eye, direction, w, h, dt)
			window.SwapBuffers()
		} else {
			glfw.WaitEventsTimeout(.05)
		}
		picking = input.pick
	}
	return nil
}

var cameraKeys = [...]glfw.Key{glfw.KeyW, glfw.KeyS, glfw.KeyD, glfw.KeyA, glfw.KeyE, glfw.KeyQ, glfw.KeyHome}

type cameraState struct {
	keys       uint32
	x, y       float64
	look, pick bool
}

func glfwCameraInput(window *platform.Window) func() cameraState {
	return func() cameraState {
		if window.GetAttrib(glfw.Focused) != glfw.True || window.GetAttrib(glfw.Hovered) != glfw.True {
			return cameraState{}
		}
		x, y := window.GetCursorPos()
		state := cameraState{
			x: x, y: y,
			look: window.GetMouseButton(glfw.MouseButtonRight) == glfw.Press,
			pick: window.GetMouseButton(glfw.MouseButtonLeft) == glfw.Press,
		}
		if window.GetKey(glfw.KeyLeftControl) != glfw.Press && window.GetKey(glfw.KeyRightControl) != glfw.Press {
			for i, key := range cameraKeys {
				if window.GetKey(key) == glfw.Press {
					state.keys |= 1 << i
				}
			}
		}
		return state
	}
}
