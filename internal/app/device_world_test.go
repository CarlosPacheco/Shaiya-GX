package app

import (
	"slices"
	"testing"

	"github.com/Spelunkern/Shaiya-GX/internal/render"
	"github.com/Spelunkern/Shaiya-GX/internal/scene"
)

func TestDeviceWorldEffectOrderAroundProjectiles(t *testing.T) {
	a := inputApp()
	a.state.SelfID = 1
	a.gameMenu.Settings.SkillEffects = true
	run, cast, marker := &scene.Effect{}, &scene.Effect{}, &scene.Effect{}
	a.wv.runEffects = []runTrail{{source: 1, instance: run}}
	a.wv.castEffects = []castEffect{{source: 1, instance: cast}}
	a.wv.travel, a.wv.travelEffect = true, marker
	var order []string
	a.wv.physicalProjectiles = []physicalProjectile{{
		released: true, destination: render.V3{0, 0, 1},
		drawDevice: func(render.M4) error {
			order = append(order, "projectile")
			return nil
		},
	}}
	err := a.drawDeviceWorldEffects(func(_ actorEffectSubmit) error {
		switch {
		case slices.Equal(a.wv.visibleEffects, []*scene.Effect{run, cast}):
			order = append(order, "run and cast")
		case slices.Equal(a.wv.visibleEffects, []*scene.Effect{marker}):
			order = append(order, "movement marker")
		default:
			t.Fatalf("unexpected effects group: %v", a.wv.visibleEffects)
		}
		return nil
	})
	if err != nil || !slices.Equal(order, []string{"run and cast", "projectile", "movement marker"}) {
		t.Fatalf("effect order = %v, error = %v", order, err)
	}
	if len(a.wv.visibleEffects) != 0 {
		t.Fatal("effect queue leaked into the next camera pass")
	}
}
