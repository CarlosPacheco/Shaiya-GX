//go:build gx_bgfx && cgo && (windows || darwin || (linux && !x11 && !wayland))

// gxrenderprobe verifies bgfx startup and presentation independently of the game.
package main

import (
	"flag"
	"log"
	"os"
	"runtime"

	"github.com/Spelunkern/Shaiya-GX/internal/bgfxgpu"
	"github.com/Spelunkern/Shaiya-GX/internal/data/archive"
	"github.com/Spelunkern/Shaiya-GX/internal/platform"
	"github.com/Spelunkern/Shaiya-GX/internal/render"
	"github.com/Spelunkern/Shaiya-GX/internal/renderapi"
	"github.com/Spelunkern/Shaiya-GX/internal/ui"
)

func init() { runtime.LockOSThread() }

func main() {
	screenshot := flag.String("screenshot", "", "write one rendered frame as PNG and exit")
	frames := flag.Int("frames", 120, "exit after this many frames, or zero to wait for closing the window")
	vsync := flag.Bool("vsync", false, "synchronize presentation to the display")
	data := flag.String("data", "", "optional GX data directory for the login artwork check")
	terrain := flag.String("terrain", "", "optional field name such as 1 for world/1.wld")
	model := flag.String("model", "", "optional SMOD or VANI model path relative to GX data")
	poseTime := flag.Float64("pose-time", -1, "freeze VANI at this time in seconds, or -1 for playback")
	forwardDepth := flag.Bool("forward-depth", false, "use conventional depth for 3D comparisons")
	offscreen := flag.Bool("offscreen", false, "render the model into a color/depth target before presentation")
	login := flag.Bool("login", false, "draw the interactive GX login form offline")
	flag.Parse()
	if (*login || *model != "" || *terrain != "") && *data == "" {
		log.Fatal("-login, -model and -terrain require -data")
	}
	if *offscreen && *model == "" && *terrain == "" {
		log.Fatal("-offscreen requires -model or -terrain")
	}
	if *model != "" && *terrain != "" {
		log.Fatal("choose either -model or -terrain")
	}
	if *frames < 0 {
		log.Fatal("frames must be nonnegative")
	}
	if err := run(*frames, *data, *model, *terrain, *screenshot, *poseTime, *vsync, *login, *offscreen, !*forwardDepth); err != nil {
		log.Fatal(err)
	}
}

func run(frames int, data, modelFile, terrainName, screenshot string, poseTime float64, vsync, login, offscreen, reverseDepth bool) error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	backend, err := renderapi.Load(exe, runtime.GOOS)
	if err != nil {
		return err
	}
	window, err := platform.Open(platform.Config{Title: "GX bgfx probe", Width: 640, Height: 360, NoClientAPI: true})
	if err != nil {
		return err
	}
	defer window.Close()
	device, err := bgfxgpu.Open(window, backend, vsync)
	if err != nil {
		return err
	}
	defer device.Close()
	draw := func() error { return nil }
	drawWorld := draw
	if data != "" {
		vs, fs, err := bgfxgpu.LoadShaders(exe, backend, "sprite")
		if err != nil {
			return err
		}
		painter, err := device.NewUI(vs, fs)
		if err != nil {
			return err
		}
		sprites := render.NewDeviceSprites(painter, nil)
		defer sprites.Delete()
		assets, err := archive.OpenDirectory(data)
		if err != nil {
			return err
		}
		defer assets.Close()
		textures := bgfxgpu.NewInterfaceTextures(assets, painter)
		defer textures.Close()
		const clear = 0x263b56ff
		var target *bgfxgpu.RenderTarget
		defer func() { target.Close() }()
		var drawScene func(int, int) error
		if modelFile != "" {
			vs, fs, err := bgfxgpu.LoadShaders(exe, backend, "mesh")
			if err != nil {
				return err
			}
			pass, err := device.NewStaticModels(vs, fs)
			if err != nil {
				return err
			}
			defer pass.Close()
			model, err := loadModel(assets, device, modelFile)
			if err != nil {
				return err
			}
			defer model.close()
			started := platform.Time()
			drawScene = func(w, h int) error {
				elapsed := poseTime
				if elapsed < 0 {
					elapsed = platform.Time() - started
				}
				return model.draw(device, pass, w, h, elapsed)
			}
		}
		if terrainName != "" {
			vs, fs, err := bgfxgpu.LoadShaders(exe, backend, "terrain")
			if err != nil {
				return err
			}
			pass, err := device.NewTerrain(vs, fs)
			if err != nil {
				return err
			}
			defer pass.Close()
			terrain, err := loadTerrain(assets, device, terrainName)
			if err != nil {
				return err
			}
			defer terrain.close()
			drawScene = func(w, h int) error { return terrain.draw(device, pass, w, h) }
		}
		if drawScene != nil {
			var targetWidth, targetHeight int
			drawWorld = func() error {
				w, h := window.GetFramebufferSize()
				if offscreen {
					if target == nil || targetWidth != w || targetHeight != h {
						newTarget, err := device.NewRenderTarget(w, h)
						if err != nil {
							return err
						}
						target.Close()
						target, targetWidth, targetHeight = newTarget, w, h
					}
					device.BindWorldTarget(target, clear)
				}
				if err := drawScene(w, h); err != nil {
					return err
				}
				if target != nil {
					painter.DrawTarget(target, 0, 0, float32(w), float32(h))
					painter.Flush()
				}
				return painter.Err()
			}
		}
		if login {
			form, err := ui.NewLogin(textures)
			if err != nil {
				return err
			}
			fonts, err := ui.LoadFontSource(assets.ReadFile)
			if err != nil {
				return err
			}
			font, err := fonts.LoadWithUpload(13, painter.Upload)
			if err != nil {
				return err
			}
			defer font.Delete()
			input := window.InstallInput()
			previous := platform.Time()
			draw = func() error {
				now := platform.Time()
				width, height := window.GetFramebufferSize()
				frame := input.Frame()
				switch form.Update(&frame, width, height, now-previous) {
				case ui.LoginQuit:
					window.SetShouldClose(true)
				case ui.LoginSubmit:
					form.Message = "Offline graphics test"
				}
				previous = now
				sprites.Begin(width, height)
				form.Draw(sprites, font, width, height)
				sprites.End()
				return painter.Err()
			}
		} else if drawScene == nil {
			panel, err := textures.Interface("login.png")
			if err != nil {
				return err
			}
			logo, err := textures.Interface("shaiyalogo01_new.png")
			if err != nil {
				return err
			}
			draw = func() error {
				width, height := window.GetFramebufferSize()
				sprites.Begin(width, height)
				sprites.DrawImage(panel, 24, 24)
				sprites.DrawImage(logo, 80, 44)
				sprites.End()
				return painter.Err()
			}
		}
	}
	for i := 0; window.Poll() && (frames == 0 || i < frames); i++ {
		if device.BeginFrame(0x263b56ff, reverseDepth) {
			err := drawWorld()
			if err == nil {
				err = draw()
			}
			if err != nil {
				device.EndFrame()
				return err
			}
			if screenshot != "" {
				readback := device.CaptureReadback()
				defer readback.Close()
				w, h := window.GetFramebufferSize()
				if err := readback.Start(w, h); err != nil {
					return err
				}
				return render.WriteCapturePNG(readback, screenshot)
			}
			device.EndFrame()
		}
	}
	log.Printf("Presented with bgfx %s", device.Backend())
	return nil
}
