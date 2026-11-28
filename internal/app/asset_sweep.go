package app

import (
	"runtime"

	"github.com/Spelunkern/Shaiya-GX/internal/scene"
)

// Actor meshes and textures stay cached while any character uses them.
// Crowds that leave and previous maps release theirs here.
const actorSweepInterval = 30 // seconds between in-world checks

type actorSweep struct {
	next  float64
	cache int // cached actor resources after the last sweep
}

func actorCacheSize(c map[string]int) int {
	return c["parts"] + c["itemParts"] + c["cloaks"] + c["textures"]
}

// sweepActorAssets releases what no living character holds. A map change
// collects first so the previous map's actors are already gone; in the
// world it waits for the runtime's own collections to avoid a stall.
func (a *App) sweepActorAssets(collect bool) {
	if a.assets == nil {
		return
	}
	if collect {
		runtime.GC()
	}
	if a.assets.SweepActorResources() > 0 && a.wv != nil {
		// The packed crowd buffers index meshes by pointer; repack live ones.
		a.wv.crowdBatch.Delete()
		a.wv.crowdBatch = scene.CharacterBatch{}
	}
	a.actorSweep.cache = actorCacheSize(a.assets.CacheSizes())
	a.actorSweep.next = a.clock + actorSweepInterval
}

func (a *App) updateActorSweep() {
	if a.assets == nil || a.clock < a.actorSweep.next {
		return
	}
	a.actorSweep.next = a.clock + actorSweepInterval
	// Sweep only after the caches grew noticeably since the last pass.
	if actorCacheSize(a.assets.CacheSizes()) > a.actorSweep.cache+64 {
		a.sweepActorAssets(false)
	}
}
