package app

import (
	"github.com/Spelunkern/Shaiya-GX/internal/render"
	"github.com/Spelunkern/Shaiya-GX/internal/scene"
)

// Own Shadows: the local character always casts the projected silhouette.
// Other actors are handled by drawOtherShadows (blob_shadows.go).
func (a *App) selfShadowActor() *scene.Character {
	if !a.clientSettings().Shadows || a.state.Self.Concealed {
		return nil
	}
	v := a.wv
	if v == nil || v.self == nil || v.world == nil || !v.world.HasShadowReceivers() {
		return nil
	}
	c := v.self
	position := render.V3{c.World[12], c.World[13], c.World[14]}
	// Skip a detached camera beyond the local shadow range.
	if c.Hidden || c.CorpseFade >= 1 || position.Sub(v.eye).Len() > 50 {
		return nil
	}
	return c
}

func (a *App) drawSelfShadow() {
	if c := a.selfShadowActor(); c != nil && a.shadowMap() != nil {
		c.DrawShadow(a.wv.shadow, a.skinner, a.scene3d, a.wv.world)
	}
}
