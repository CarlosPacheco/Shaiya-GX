package app

import (
	"log"
	"time"

	"github.com/Spelunkern/Shaiya-GX/internal/game"
)

func (a *App) releaseMenuScenes() {
	a.login3.Close()
	a.login3 = nil
	for _, w := range a.worlds {
		w.Close()
	}
	clear(a.worlds)
	a.actor, a.createActor = nil, nil
	a.menuShadow.Delete()
	a.menuShadow, a.menuShadowAttempted = nil, false
}

func (a *App) Close() {
	a.editorObjectVani.Close()
	a.editorObjectDungeon.Close()
	a.cancelConnection()
	a.saveClientSettings()
	a.collisionLines.Delete()
	a.tooltipFont.Delete()
	a.tooltipHeadingFont.Delete()
	a.font.Delete()
	a.chatTextFont.Delete()
	if a.hud != nil {
		a.hud.NumberFont.Delete()
	}
	a.performance.meter.Delete()
	a.performance.meter = nil
	if a.world != nil && a.state != nil && a.state.Phase == game.PhaseInWorld &&
		a.wv != nil && a.wv.mapID == a.state.MapID && (a.wv.moving || a.wv.turning) {
		if err := a.world.Send(a.wv.movePacket(0)); err != nil {
			log.Printf("final movement: %v", err)
		}
	}
	a.clearMapLoading()
	a.releaseWorld()
	a.releaseMenuScenes()
	a.assets.CloseCharacterResources()
	a.skinner.Delete()
	if a.frameTarget != nil {
		a.frameTarget.Delete()
	}
	if a.sceneGlow != nil {
		a.sceneGlow.Delete()
	}
	if a.uploadUI != nil {
		for _, texture := range a.cache {
			texture.Delete()
		}
		for _, texture := range a.performance.systemIcons {
			texture.Delete()
		}
		a.white.Delete()
	}
	a.msaaTarget.Delete()
	a.scaledTarget.Delete()
	a.tipTexture.Delete()
	a.sprites.Delete()
	a.scene3d.Delete()
	if a.world != nil {
		if err := a.world.Shutdown(10 * time.Second); err != nil {
			log.Printf("world shutdown: %v", err)
		}
		a.world = nil
	}
	if a.sound != nil {
		if err := a.sound.Close(); err != nil {
			log.Printf("audio close: %v", err)
		}
	}
}
