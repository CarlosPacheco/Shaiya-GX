// Command shaiya is the windowed client.
package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"path/filepath"
	"runtime/debug"
	"syscall"
	"time"

	"github.com/Spelunkern/Shaiya-GX/internal/app"
	"github.com/Spelunkern/Shaiya-GX/internal/audio"
	"github.com/Spelunkern/Shaiya-GX/internal/clientlog"
	"github.com/Spelunkern/Shaiya-GX/internal/data/archive"
	"github.com/Spelunkern/Shaiya-GX/internal/platform"
	"github.com/Spelunkern/Shaiya-GX/internal/proto"
	"github.com/Spelunkern/Shaiya-GX/internal/render"
)

func init() { platform.LockMainThread() }

func main() { os.Exit(clientMain()) }

func clientMain() (code int) {
	diagnostics := startDiagnostics()
	defer diagnostics.Close()
	interactive := true
	defer func() {
		if value := recover(); value != nil {
			diagnostics.fail(fmt.Errorf("unexpected client failure: %v", value), interactive, debug.Stack())
			code = 1
		}
	}()
	dataDir := flag.String("data", os.Getenv("SHAIYA_DATA"), "loose data directory (defaults to data beside the executable)")
	login := flag.String("login", "127.0.0.1:31000", "login server address")
	worldPort := flag.Int("world-port", 31010, "world server port")
	width := flag.Int("w", 1024, "window width")
	height := flag.Int("h", 768, "window height")
	volume := flag.Float64("volume", 0.6, "master audio volume (0..1; screenshots are silent)")
	verbose := flag.Bool("verbose", false, "include detailed client diagnostics")
	debug := flag.Bool("gldebug", false, "OpenGL debug context")
	glCheck := flag.Bool("gl-check", false, "check graphics startup without game data and exit")
	shot := flag.String("screenshot", "", "render offscreen to this PNG and exit")
	shotScreen := flag.String("screenshot-screen", "login", "offscreen scene: login | servers | chars | create | faction | world-*")
	autoSelect := flag.Int("autoplay-select", -1, "with -autoplay: stop at character select on this slot")
	autoCast := flag.Int("autoplay-cast-slot", 0, "with -autoplay: activate slot 1..10 and wait for cast start")
	autoplay := flag.String("autoplay", "", "account to log in with (SHAIYA_PASSWORD) offscreen until in world, then save -screenshot")
	mapPreview := flag.String("map-preview", "", "display a WLD draft using the GX world renderer")
	mapStem := flag.String("map-stem", "", "asset stem for the WLD draft (defaults to its filename without extension)")
	mapParent := flag.Uint64("map-parent", 0, "native X11 parent for the embedded map preview")
	mapEmbed := flag.Bool("map-embed", false, "expose the map preview window for embedding in GX Studio")
	flag.Parse()
	clientlog.SetVerbose(*verbose || *glCheck)
	interactive = *shot == "" && *autoplay == ""
	if *dataDir == "" {
		if dir, err := app.ExecutableClientFolder(); err == nil {
			if info, err := os.Stat(filepath.Join(dir, "data")); err == nil && info.IsDir() {
				*dataDir = filepath.Join(dir, "data")
			}
		}
	}
	if *autoCast < 0 || *autoCast > 10 {
		diagnostics.fail(fmt.Errorf("-autoplay-cast-slot must be 0..10"), interactive, nil)
		return 1
	}
	if *dataDir != "" {
		diagnostics.data(*dataDir)
		if abs, err := filepath.Abs(*dataDir); err == nil {
			app.SetClientFolder(filepath.Dir(abs))
		}
	}
	if *glCheck {
		interactive = false
		if err := runGraphicsCheck(*debug); err != nil {
			diagnostics.fail(err, false, nil)
			return 1
		}
		return 0
	}
	if *dataDir == "" {
		diagnostics.fail(fmt.Errorf("place the data folder beside Shaiya GX, or set -data / SHAIYA_DATA"), interactive, nil)
		return 1
	}
	if *mapPreview != "" {
		interactive = false
		if err := runMapPreview(*dataDir, *mapPreview, *mapStem, *width, *height, *debug, *mapEmbed, uintptr(*mapParent)); err != nil {
			diagnostics.fail(err, false, nil)
			return 1
		}
		return 0
	}
	if err := run(*dataDir, app.Config{LoginAddr: *login, WorldPort: *worldPort, Version: proto.ClientVersion, Volume: *volume}, *width, *height, *debug, *shot, *shotScreen, *autoplay, *autoSelect, *autoCast); err != nil {
		diagnostics.fail(err, interactive, nil)
		return 1
	}
	return 0
}

func run(dataDir string, cfg app.Config, w, h int, debugGL bool, shot, shotScreen, autoUser string, autoSelect, autoCast int) error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	arc, err := archive.OpenDirectory(dataDir)
	if err != nil {
		return fmt.Errorf("open game data %q: %w", dataDir, err)
	}
	defer arc.Close()
	if shot == "" && autoUser == "" && cfg.Volume > 0 {
		if _, ok := arc.Lookup("Sound/Music/bgm_title.ogg"); ok {
			audio.Prewarm(arc.ReadFile, "Sound/Music/bgm_title.ogg")
		}
	}
	restoreSize := true
	flag.Visit(func(f *flag.Flag) {
		if f.Name == "w" || f.Name == "h" {
			restoreSize = false
		}
	})
	win, err := platform.Open(platform.Config{Title: "Shaiya GX", IconDir: filepath.Join(dataDir, "icon"), Width: w, Height: h, Debug: debugGL, VSync: true,
		Hidden: shot != "" || autoUser != "", NoClientAPI: clientNoAPI, RememberSize: true, RestoreSize: restoreSize})
	if err != nil {
		return err
	}
	defer win.Close()
	if shot != "" || autoUser != "" {
		cfg.Volume = 0
	}
	cfg.RememberLayout = shot == "" && autoUser == ""
	cfg.DisplayModes, cfg.ApplyDisplayMode = win.DisplayModes, win.ApplyDisplayMode
	cfg.CurrentDisplayMode = win.CurrentDisplayMode
	if shot == "" && autoUser == "" {
		cfg.SetVSync = win.SetVSync
	}
	cfg.OverrideDisplay = !restoreSize
	a, graphics, err := openClientGraphics(win, cfg, arc, debugGL)
	if err != nil {
		return fmt.Errorf("initialize client resources: %w", err)
	}
	defer graphics.close()
	defer a.Close()
	cursors := a.LoadCursors(win)
	defer cursors.Close()
	queue := win.InstallInput()
	queue.SetSwapMouse(a.MouseButtonsSwapped())
	fw, fh := win.GetFramebufferSize()
	log.Printf("Client ready framebuffer=%dx%d", fw, fh)
	var auto *app.Autoplay
	inWorld := false
	if autoUser != "" {
		auto = &app.Autoplay{User: autoUser, Password: os.Getenv("SHAIYA_PASSWORD"), StopAtSelect: autoSelect >= 0, Slot: autoSelect, CastSlot: uint8(autoCast), WaitResult: shotScreen == "world-projectile"}
	}
	screenshots := gameScreenshots{readback: graphics.readback}
	defer screenshots.close()
	lastWidth, lastHeight := w, h
	frame := func(dt float64) error {
		screenshots.poll(a)
		fw, fh := win.GetFramebufferSize()
		if fw > 0 && fh > 0 {
			lastWidth, lastHeight = fw, fh
		}
		in := queue.Frame()
		if auto != nil && auto.Inject(a, &in, dt) {
			inWorld = true
		}
		a.Update(&in, lastWidth, lastHeight, dt)
		fw, fh = win.GetFramebufferSize() // display changes preserve context but resize its targets
		queue.SetMouseLook(a.MouseLookActive())
		queue.SetSwapMouse(a.MouseButtonsSwapped())
		if fw <= 0 || fh <= 0 {
			return nil
		}
		if err := graphics.draw(fw, fh); err != nil {
			return err
		}
		if shot == "" && auto == nil && in.HasKey(platform.KeyScreenshot) && a.InWorld() {
			if err := screenshots.readback.Start(fw, fh); err != nil {
				screenshotResult{err: err}.report(a)
			} else {
				screenshots.capturedAt = time.Now()
			}
		}
		cursors.Set(a.CursorIndex(fw, fh))
		return nil
	}
	save := func() error {
		w, h := win.GetFramebufferSize()
		if err := graphics.readback.Start(w, h); err != nil {
			return err
		}
		return render.WriteCapturePNG(graphics.readback, shot)
	}
	if auto != nil {
		start := platform.Time()
		last := start
		for win.Poll() && !inWorld && ctx.Err() == nil {
			now := platform.Time()
			if now-start > 30 {
				return fmt.Errorf("autoplay: not in world after 30 s")
			}
			if err := frame(now - last); err != nil {
				return err
			}
			last = now
			graphics.present()
		}
		if ctx.Err() != nil {
			return nil
		}
		for i := 0; i < 30; i++ { // let the view fill in
			if err := frame(1.0 / 60); err != nil {
				return err
			}
			graphics.present()
		}
		if err := frame(1.0 / 60); err != nil {
			return err
		}
		if shot != "" {
			return save()
		}
		graphics.present()
		return nil
	}
	if shot != "" {
		if err := a.Preview(shotScreen); err != nil {
			return err
		}
		for i := 0; !a.SceneReady(); i++ {
			if i >= 240 {
				return fmt.Errorf("preview scene did not finish streaming")
			}
			if err := frame(0); err != nil {
				return err
			} // Resource warmup keeps the animation clock fixed.
			if clientNoAPI {
				graphics.present()
			}
		}
		for i := 0; i < 3; i++ {
			if err := frame(.25); err != nil {
				return err
			}
			if clientNoAPI && i < 2 {
				graphics.present()
			}
		}

		if err := save(); err != nil {
			return err
		}
		fmt.Println("saved", shot)
		return nil
	}
	last := platform.Time()
	for win.Poll() && !a.Quit && ctx.Err() == nil {
		now := platform.Time()
		if err := frame(now - last); err != nil {
			return err
		}
		last = now
		if win.Minimized() {
			time.Sleep(time.Second / 60)
		} else {
			graphics.present()
		}
	}
	return nil
}
