package app

import (
	"github.com/Spelunkern/Shaiya-GX/internal/render"
	"log"
	"time"

	"github.com/Spelunkern/Shaiya-GX/internal/game"
)

func (a *App) releaseMenuScenes() {
	a.factionStage.Close()
	a.factionStage = nil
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
	if !a.settingsUnread { // never replace preferences that could not be read
		a.saveClientSettings()
	}
	a.collisionLines.Delete()
	a.tooltipFont.Delete()
	a.tooltipHeadingFont.Delete()
	a.font.Delete()
	a.chatTextFont.Delete()
	if a.hud != nil {
		a.hud.NumberFont.Delete()
	}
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
	if render.OpenGL() {
		a.closeGL()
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
