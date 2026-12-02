package app

import (
	"log"

	"github.com/Spelunkern/Shaiya-GX/internal/scene"
)

type devicePreviewKind uint8

const (
	deviceInspect devicePreviewKind = iota
	deviceMall
	deviceAppearance
	deviceEmblem
	devicePreviewCount
)

type deviceActorPreview struct {
	kind                         devicePreviewKind
	actor                        *scene.Character
	vehicle                      *scene.CreatureActor
	appearance                   scene.Appearance
	emblem                       [6]uint8
	x, y, w, h                   int
	yaw, scale, offsetX, offsetY float32
}

func (a *App) drawDeviceActorPreview(preview deviceActorPreview) {
	a.sprites.Flush()
	if err := a.actorPreviewCapture(preview, float32(a.frameDT)); err != nil {
		log.Printf("actor preview: %v", err)
	}
}
