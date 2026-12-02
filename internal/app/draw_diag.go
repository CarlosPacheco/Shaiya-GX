package app

import (
	"fmt"
	"log"
	"runtime"
	"strings"
	"time"

	"github.com/Spelunkern/Shaiya-GX/internal/platform"
	"github.com/Spelunkern/Shaiya-GX/internal/render"
	"github.com/Spelunkern/Shaiya-GX/internal/ui"
)

// renderSettingsText lists every setting that changes what the renderer does.
func renderSettingsText(s ui.ClientSettings) string {
	return fmt.Sprintf("display=%dx%d vsync=%t aa_msaa4=%t details=%d distance=%d glow=%d brightness=%d shadows=%t other_shadows=%t water=%t "+
		"map_fx=%t mob_fx=%t skill_fx=%t other_skill_fx=%t enchant_fx=%t other_enchant_fx=%t hide_cloak=%t hide_helmet=%t hide_other_cloak=%t hide_other_helmet=%t shake=%t",
		s.DisplayMode.Width, s.DisplayMode.Height, s.VSync, s.AntiAliasing, s.Details, s.VisualDistance, s.Glow, s.Brightness, s.Shadows, s.OtherShadows, s.Water,
		s.MapEffects, s.MobEffects, s.SkillEffects, s.OtherSkillEffects, s.EnchantEffects, s.OtherEnchantEffects,
		s.HideCloak, s.HideHelmet, s.HideOtherCloak, s.HideOtherHelmet, s.ShakeScreen)
}

// logWorldLoad records what the map the player just entered is made of.
func (a *App) logWorldLoad(mapID uint16, took time.Duration) {
	w := a.wv
	if w == nil || w.world == nil {
		log.Printf("world: map %d failed to load after %s", mapID, took.Round(time.Millisecond))
		return
	}
	size, dungeon := uint32(0), false
	if w.world.WLD != nil {
		size, dungeon = w.world.WLD.MapSize, w.world.WLD.Dungeon
	}
	log.Printf("world: map %d loaded in %s size=%d dungeon=%t terrain=%t water=%t fog=%.0f..%.0f",
		mapID, took.Round(time.Millisecond), size, dungeon, w.world.HasTerrain(), w.world.HasWater(), w.world.FogStart, w.world.FogEnd)
}

// logDrawBreakdown writes, every ten seconds in the world, the frame cost, the
// memory in use, where the draw calls go and any driver error. It is always on
// so a plain client.log carries the evidence of a rendering report.
func (a *App) logDrawBreakdown(w, h int) {
	v := a.wv
	if v == nil || v.world == nil || a.clock < v.drawLogAt {
		return
	}
	v.drawLogAt = a.clock + 10
	p := &a.performance
	vramTotal := "unknown"
	if p.vramTotal > 0 {
		vramTotal = fmt.Sprintf("%dMiB", p.vramTotal>>20)
	}
	log.Printf("frame: fps=%.0f ms=%.1f cpu=%.1f gpu=%.1f worst=%.0fms hitches=%d ram=%dMiB vram=%dMiB/%s view=%dx%d entities=%d",
		p.fps, p.frameMS, p.cpuMS, p.gpuMS, p.worstDT*1000, p.hitches, p.ram>>20, p.vram>>20, vramTotal, w, h, len(a.state.Entities))
	var ms runtime.MemStats
	runtime.ReadMemStats(&ms)
	log.Printf("cpu: update=%.1fms(worst %.0f) draw=%.1fms(worst %.0f) go_heap=%dMiB go_sys=%dMiB gc_cycles=%d gc_pause_total=%dms goroutines=%d",
		p.updateMS, p.worstUpdate, p.drawMS, p.worstDraw, ms.HeapAlloc>>20, ms.Sys>>20, ms.NumGC, ms.PauseTotalNs/1e6, runtime.NumGoroutine())
	p.worstDT, p.hitches, p.worstUpdate, p.worstDraw = 0, 0, 0, 0
	log.Printf("draws: total=%d world=%d map=%d reflection=%d(reused=%t) ui=%d",
		p.calls, v.draws.WorldScene, v.draws.WorldGeometry, v.draws.Reflected, v.draws.ReflectionReused, v.draws.UI)
	if text := renderSettingsText(a.clientSettings()); text != v.drawLogSettings {
		v.drawLogSettings = text
		log.Printf("render settings: %s", text)
	}
	if errs := render.TakeGLErrors(); errs != "" {
		log.Printf("OpenGL errors since the last report: %s", errs)
	}
}

const profileFrames = 120

// profileKey starts a profile capture on Shift+F12.
func (a *App) profileKey(in *platform.Input) {
	if in.Shift && in.HasKey(platform.KeyScreenshot) {
		a.startProfile()
	}
}

// profileCommand handles the chat command "/profile", the keyboard-free way
// to start a capture. It only consumes exactly that command.
func (a *App) profileCommand(text string) bool {
	if !strings.EqualFold(strings.TrimSpace(text), "/profile") {
		return false
	}
	a.startProfile()
	return true
}

func (a *App) startProfile() {
	if a.wv == nil || a.wv.world == nil || render.ProfileActive() {
		return
	}
	log.Printf("profile: capture of %d frames started (%s)", profileFrames, renderSettingsText(a.clientSettings()))
	render.ProfileStart(profileFrames)
	a.profiling = true
	a.systemMessage(7, 12386, nil)
}

// finishProfile tells the player once the capture has been written.
func (a *App) finishProfile() {
	if a.profiling && !render.ProfileActive() {
		a.profiling = false
		a.systemMessage(7, 12387, nil)
	}
}
