package app

import (
	"github.com/Spelunkern/Shaiya-GX/internal/proto"
	"github.com/Spelunkern/Shaiya-GX/internal/render"
	"github.com/Spelunkern/Shaiya-GX/internal/scene"
)

const (
	// Other players' auras farther than this are not simulated or drawn.
	auraRange = 30
	// Sphere that encloses an aura, for frustum culling.
	auraCullRadius = 4
)

// auraActor is the aura effect of one character, standing at its feet.
type auraActor struct {
	item    [2]uint8
	effect  *scene.Effect
	checked bool
}

func (a *App) selfAuraItem() [2]uint8 {
	if a.state.InventoryReady {
		it := a.state.Inventory[[2]uint8{0, proto.AuraSlot}]
		return [2]uint8{it.Type, it.TypeID}
	}
	if slot, ok := a.selfSlot(); ok {
		return slot.Aura
	}
	return [2]uint8{}
}

// advanceAura moves an aura to a position and simulates one frame, returning
// the effect to draw. A finished sequence starts again.
func (a *App) advanceAura(u *auraActor, item [2]uint8, at render.V3) *scene.Effect {
	if u.item != item {
		*u = auraActor{item: item}
	}
	if item[0] != proto.AuraType {
		return nil
	}
	if !u.checked || u.effect != nil && u.effect.Done() {
		u.checked, u.effect = true, nil
		if model, ok := a.itemModel(item[0], item[1]); ok {
			u.effect = a.assets.BuildAura(model)
		}
	}
	if u.effect == nil {
		return nil
	}
	m := render.Identity()
	m[12], m[13], m[14] = at[0], at[1], at[2]
	u.effect.SetTransform(m)
	u.effect.Update(float32(a.frameDT))
	return u.effect
}

// queueAura collects a visible character's aura for drawAuras. The simulation
// runs in the main pass only, once per frame.
func (a *App) queueAura(u *auraActor, item [2]uint8, owner *scene.Character, hidden, own bool, frustum render.Frustum) {
	s := a.scene3d
	enabled := a.clientSettings().Aura
	if !own {
		enabled = a.clientSettings().OtherAuras
	}
	if owner == nil || hidden || !enabled || s.Shadow || s.ClipPlane != ([4]float32{}) {
		return
	}
	at := render.V3{owner.World[12], owner.World[13], owner.World[14]}
	if !own {
		if d := at.Sub(a.wv.pos); d.Dot(d) > auraRange*auraRange {
			return
		}
	}
	if !companionVisible(frustum, at, auraCullRadius) {
		return
	}
	if effect := a.advanceAura(u, item, at); effect != nil {
		a.wv.auraEffects = append(a.wv.auraEffects, effect)
	}
}

// drawAuras draws the collected auras after the opaque characters.
func (a *App) drawAuras() {
	v := a.wv
	scene.DrawEffects(a.scene3d, v.auraEffects)
	clear(v.auraEffects)
	v.auraEffects = v.auraEffects[:0]
}

// drawRosterAura draws the selected character's aura on the selection scene.
func (a *App) drawRosterAura(owner *scene.Character) {
	if a.chars.Selected < 0 || a.chars.Selected >= len(a.chars.Chars) || a.chars.Chars[a.chars.Selected] == nil {
		return
	}
	item := a.chars.Chars[a.chars.Selected].Aura
	if !a.clientSettings().Aura {
		return
	}
	at := render.V3{owner.World[12], owner.World[13], owner.World[14]}
	if effect := a.advanceAura(&a.rosterAura, item, at); effect != nil {
		effect.Draw(a.scene3d)
	}
}
