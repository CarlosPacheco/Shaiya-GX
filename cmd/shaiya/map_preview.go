package main

import (
	"bufio"
	"fmt"
	"log"
	"math"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"time"

	"github.com/Spelunkern/Shaiya-GX/internal/app"
	"github.com/Spelunkern/Shaiya-GX/internal/data/archive"
	"github.com/Spelunkern/Shaiya-GX/internal/platform"
	"github.com/Spelunkern/Shaiya-GX/internal/render"
	"github.com/Spelunkern/Shaiya-GX/internal/render/gl"
	"github.com/go-gl/glfw/v3.4/glfw"
)

func runMapPreview(data, draft, stem string, width, height int, options render.InitOptions, embedded bool) error {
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
		Width: width, Height: height, VSync: true, Debug: options.Debug,
	})
	if err != nil {
		return err
	}
	defer window.Close()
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
	view, err := app.New(app.Config{}, arc)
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
	var looking, picking, undo, redo, escape bool
	var nextReload time.Time
	var viewProfile string
	var editorKeys atomic.Uint32
	if embedded {
		// Qt can retain keyboard focus when its native container hosts GLFW.
		// Full key masks make auto-repeat harmless and clear input on blur.
		go func() {
			input := bufio.NewScanner(os.Stdin)
			for input.Scan() {
				var keys uint32
				if n, _ := fmt.Sscan(input.Text(), &keys); n == 1 {
					editorKeys.Store(keys)
				}
			}
			editorKeys.Store(0)
		}()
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
			nextReload = now.Add(80 * time.Millisecond)
			if raw, err := os.ReadFile(filepath.Join(filepath.Dir(draft), "view")); err == nil && string(raw) != viewProfile {
				var distance, glow, brightness, reflections int
				if n, _ := fmt.Sscan(string(raw), &distance, &glow, &brightness, &reflections); n == 4 {
					view.SetWorldLayoutView(distance, glow, brightness, reflections == 1)
					viewProfile = string(raw)
				}
			}
			if err := reload(); err != nil {
				log.Printf("reload WLD: %v", err)
			}
		}
		x, y := window.GetCursorPos()
		look := window.GetMouseButton(glfw.MouseButtonRight) == glfw.Press
		if look && looking {
			yaw += (x - mouseX) * .004
			pitch = max(-1.54, min(1.54, pitch-(y-mouseY)*.004))
		}
		mouseX, mouseY, looking = x, y, look
		keys := editorKeys.Load()
		if keys&(1<<6) != 0 || window.GetKey(glfw.KeyHome) == glfw.Press {
			eye, yaw, pitch = home, 0, -.3
		}
		forward := render.V3{float32(math.Sin(yaw)), 0, float32(math.Cos(yaw))}
		right := render.V3{forward[2], 0, -forward[0]}
		direction := forward.Scale(float32(math.Cos(pitch)))
		direction[1] = float32(math.Sin(pitch))
		var motion render.V3
		for i, key := range [...]glfw.Key{glfw.KeyW, glfw.KeyS, glfw.KeyD, glfw.KeyA, glfw.KeyE, glfw.KeyQ} {
			if !ctrl && (keys&(1<<i) != 0 || window.GetKey(key) == glfw.Press) {
				axis := [...]render.V3{direction, direction.Scale(-1), right, right.Scale(-1), {0, 1, 0}, {0, -1, 0}}[i]
				motion = motion.Add(axis)
			}
		}
		eye = view.MoveWorldLayoutCamera(eye, motion.Norm().Scale(float32(168*dt)))
		pick := window.GetMouseButton(glfw.MouseButtonLeft) == glfw.Press
		w, h := window.GetFramebufferSize()
		if w > 0 && h > 0 {
			if pick && !picking && !look {
				ww, wh := window.GetSize()
				if ww > 0 && wh > 0 {
					if sx, sz, ok := view.PickWorldLayoutTerrain(eye, direction, 2*x/float64(ww)-1, 1-2*y/float64(wh), w, h); ok {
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
		picking = pick
	}
	return nil
}
