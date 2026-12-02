package app

import "github.com/Spelunkern/Shaiya-GX/internal/scene"

// drawDeviceLogin uses the same App state and UI as the legacy frame.
func (a *App) drawDeviceLogin(motion *scene.LoginMotion, w, h int, drawBackdrop func(scene.LoginMotion, float32, float64) error) error {
	motion.Advance(a.frameDT)
	if err := drawBackdrop(*motion, projectionAspect(w, h), a.frameDT); err != nil {
		return err
	}
	a.drawInterface(w, h)
	return nil
}
