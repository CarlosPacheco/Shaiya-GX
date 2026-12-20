package app

import (
	"errors"
	"log"
	"runtime/debug"
	"math/rand/v2"
	"strings"
	"time"

	"github.com/Spelunkern/Shaiya-GX/internal/data/archive"
	"github.com/Spelunkern/Shaiya-GX/internal/game"
	"github.com/Spelunkern/Shaiya-GX/internal/gameini"
	"github.com/Spelunkern/Shaiya-GX/internal/proto"
	"github.com/Spelunkern/Shaiya-GX/internal/render"
)

type mapLoading struct {
	active, presented, started, drawn bool
	selection                         bool
	mapID                             uint16
	progress                          float32
	art                               *render.Texture
	artMap                            uint16
	artSet                            bool
	tip                               string
	since                             time.Time
	frames                            int
}

func (a *App) clearMapLoading() {
	a.loading.art.Delete()
	a.loading = mapLoading{}
}

func (a *App) beginMapLoading(mapID uint16, selection bool) {
	a.clearMapLoading()
	a.loading = mapLoading{active: true, selection: selection, mapID: mapID, tip: a.randomLoadingTip()}
}

func (a *App) randomLoadingTip() string {
	const name = "Tip.INI"
	if a.arc == nil {
		return ""
	}
	raw, err := a.arc.ReadFile(name)
	if errors.Is(err, archive.ErrNotFound) {
		return ""
	}
	if err != nil {
		log.Printf("%s: %v", name, err)
		return ""
	}
	config, err := gameini.Parse(raw)
	if err != nil {
		log.Printf("%s: %v", name, err)
		return ""
	}
	var tips []string
	for _, tip := range config["TIPS"] {
		if strings.TrimSpace(tip) != "" {
			tips = append(tips, tip)
		}
	}
	if len(tips) == 0 {
		return ""
	}
	return tips[rand.IntN(len(tips))]
}

// The initial quest NPC catalog is sent after the destination view. Freeze
// that cohort so players entering afterwards use the ordinary reveal budget.
func (a *App) captureEntryPlayers() {
	a.entryPlayers = make(map[uint32]*game.Entity)
	for id, entity := range a.state.Entities {
		if entity.Kind == game.KindUser && entity.Shape != nil {
			a.entryPlayers[id] = entity
		}
	}
}

func (a *App) entryPlayerProgress() (ready bool, progress float32) {
	if a.world == nil || a.world.Packets == nil {
		return true, 1
	}
	if a.entryPlayers == nil {
		return false, 0
	}
	pending, total := 0, 0
	for id, initial := range a.entryPlayers {
		e := a.state.Entities[id]
		if e != initial || e.Shape == nil {
			continue
		}
		total++
		actor := a.wv.actors[id]
		if actor == nil || actor.entity != e || actor.shape != a.remoteAppearanceShape(id, e) {
			pending++
		}
	}
	if total == 0 {
		return true, 1
	}
	return pending == 0, float32(total-pending) / float32(total)
}

// Present the overlay before synchronous map setup, then keep it up until
// the initial visible cells/resources are ready. Network packets still pump.
// loadingStreamBudget is the streaming time per loading-screen frame; with
// the draw of the picture it fits two refreshes at 60 Hz.
const loadingStreamBudget = 28 * time.Millisecond

func (a *App) updateMapLoading() bool {
	if a.world == nil || a.state == nil {
		return false
	}
	phase := a.state.Phase
	if phase == game.PhaseCharSelect && a.screen == screenCharacters && !a.creating {
		fury := a.state.Faction.Faction == 1
		key := "select_a"
		if fury {
			key = "select_b"
		}
		if _, loaded := a.worlds[key]; !loaded {
			if !a.loading.active || !a.loading.selection {
				a.beginMapLoading(0, true)
			}
			if !a.loading.presented {
				return true
			}
			if a.selectWorld(fury) == nil {
				a.backToLoginID(12134)
				return false
			}
			a.clearMapLoading()
			return false
		}
	}
	if phase != game.PhaseLoading && phase != game.PhaseInWorld {
		a.clearMapLoading()
		return false
	}
	needsWorld := phase == game.PhaseInWorld && (a.screen != screenWorld || a.wv == nil || a.wv.mapID != a.state.MapID)
	if !a.loading.active && (phase == game.PhaseLoading || needsWorld) {
		a.beginMapLoading(a.state.MapID, false)
		if a.entryPlayers == nil && a.state.MapQuestNPCsReady {
			a.captureEntryPlayers()
		}
		a.menuOpen = false
	}
	// A transfer received during initial streaming supersedes the old plan.
	if a.loading.active && a.loading.started && a.wv != nil && a.wv.mapID != a.state.MapID {
		// Same loading screen, new plan: the picture and tip stay, so the
		// restart is not seen as a second loading screen.
		a.loading.started, a.loading.drawn = false, false
		a.loading.presented = true
	}
	l := &a.loading
	if !l.active {
		return false
	}
	l.mapID = a.state.MapID
	if phase == game.PhaseLoading || !l.presented {
		return true
	}
	if !l.started {
		a.screen = screenWorld
		a.enterWorld()
		if a.wv == nil || a.wv.world == nil {
			a.backToLoginID(12135)
			return false
		}
		l.started = true
		l.since, l.frames = time.Now(), 0
		l.progress = .1
	}
	l.frames++
	if !a.gmMapArrival.unsupported && l.drawn && a.wv != nil && a.wv.world != nil && a.wv.world.Ready() {
		if ready, _ := a.entryPlayerProgress(); ready {
			log.Printf("Map %d streamed in %d ms (%d frames)", l.mapID, time.Since(l.since).Milliseconds(), l.frames)
			// Loading leaves decode buffers and the previous map as free Go
			// heap, which the runtime would keep resident for minutes. Return it
			// while the loading picture is still the last frame on screen.
			freeing := time.Now()
			debug.FreeOSMemory()
			log.Printf("Map %d: memory returned in %d ms", l.mapID, time.Since(freeing).Milliseconds())
			a.clearMapLoading()
			a.entryPlayers = nil
			a.world.Send(proto.LoadingPacket(false))
			return false
		}
	}
	return true
}
func (a *App) drawMapLoading(w, h int) {
	l := &a.loading
	if l.started && a.wv != nil && a.wv.world != nil {
		ready, progress := a.entryPlayerProgress()
		l.progress = max(l.progress, .1+.65*a.wv.world.LoadProgress()+.25*progress)
		l.drawn = ready
	}
	a.sprites.Begin(w, h)
	if !l.artSet {
		l.art, l.artMap, l.artSet = a.loadingArt(l.mapID, l.selection), l.mapID, true
	} else if l.artMap != l.mapID {
		// The map id often arrives after the first frame (0 = unknown). Keep
		// the picture on screen unless the map has a picture of its own.
		if file, ok := a.mapScreens[l.mapID]; ok && !l.selection {
			if _, found := a.arc.Lookup("interface/" + file); found {
				if art := a.loadingArt(l.mapID, false); art != nil {
					l.art.Delete()
					l.art = art
				}
			}
		}
		l.artMap = l.mapID
	}
	a.loadingScreen.Draw(a.sprites, a.font, a.white, w, h, l.progress, l.tip, l.art)
	a.sprites.Flush()
	l.presented = true
}
