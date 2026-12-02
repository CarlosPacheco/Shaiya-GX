package app

import (
	"github.com/Spelunkern/Shaiya-GX/internal/render"
	"github.com/Spelunkern/Shaiya-GX/internal/scene"
	"math"
)

type drawDevicePreviewMap func(eye, target render.V3, aspect float32, drawActor func() error) error

func (a *App) drawDeviceSelection(w, h int, height func(float32, float32) float32,
	drawMap drawDevicePreviewMap,
	drawActor func(*scene.Character, scene.Appearance, render.M4) error) error {
	eye, target := a.advanceSelectionCamera(selectEye, selectTarget)
	if err := drawMap(eye, target, projectionAspect(w, h), func() error {
		actor := a.selectActorWith(func(ap scene.Appearance) (*scene.Character, error) {
			return scene.NewCharacterPose(a.assets, ap)
		})
		if actor == nil {
			return nil
		}
		matrix := a.advanceSelectionActor(actor, height)
		return drawActor(actor, a.actorAppearance, matrix)
	}); err != nil {
		return err
	}
	a.drawInterface(w, h)
	return nil
}

func (a *App) drawDeviceCreation(w, h int, drawMap drawDevicePreviewMap,
	frameActor func(*scene.Character, scene.Appearance, float32, float32) (float32, float32, error),
	drawActor func(*scene.Character, scene.Appearance, render.M4) error) error {
	actor, ap := a.creationActorWith(func(ap scene.Appearance) (*scene.Character, error) {
		return scene.NewCharacterPose(a.assets, ap)
	})
	aspect := projectionAspect(w, h)
	centerY, distance := float32(1), float32(0)
	if actor != nil {
		var err error
		centerY, distance, err = frameActor(actor, ap, aspect, math.Pi/4)
		if err != nil {
			return err
		}
	}
	eye, target := a.creationCamera(centerY, distance)
	if err := drawMap(eye, target, aspect, func() error {
		if actor == nil {
			return nil
		}
		return drawActor(actor, ap, a.advanceCreationActor(actor, ap))
	}); err != nil {
		return err
	}
	a.drawInterface(w, h)
	return nil
}
