package app

import (
	"log"
	"math"

	"github.com/Spelunkern/Shaiya-GX/internal/proto"
	"github.com/Spelunkern/Shaiya-GX/internal/render"
	"github.com/Spelunkern/Shaiya-GX/internal/scene"
)

// transformActor is the monster a transformed character (Degeneration) is shown
// as. The character's own model is hidden and the creature takes its place:
// same position, walking while the character moves. Creatures have no
// strafe or backward clips, so a moving creature faces its direction of
// travel; standing or attacking, it faces where the character faces.
type transformActor struct {
	typeID  uint16
	actor   *scene.CreatureActor
	last    render.V3
	movedAt float64
	travel  render.V3 // last horizontal direction of travel
	yaw     float64   // drawn heading, eased toward its target
	turned  bool
	placed  bool
}

// transformTurnRate is how fast a transformed creature turns, in 1/s.
const transformTurnRate = 12

// turnToward eases yaw toward want along the shorter way round; rate is the
// fraction of the remaining angle covered (capped at 1).
func turnToward(yaw, want, rate float64) float64 {
	delta := math.Remainder(want-yaw, 2*math.Pi)
	return yaw + delta*min(1, rate)
}

// transformWorld places a creature where the character stands, facing forward.
// The character's height scale is left out: the creature keeps its own size.
func transformWorld(world render.M4, forward render.V3) render.M4 {
	return render.Basis(render.V3{world[12], world[13], world[14]}, forward, render.V3{0, 1, 0})
}

func (a *App) transformedCharacter(id uint32) *scene.Character {
	v := a.wv
	if id == a.state.SelfID {
		return v.self
	}
	if p := v.actors[id]; p != nil {
		return p.character
	}
	return nil
}

func (a *App) formMonster(id uint32) uint16 {
	if mob := a.state.Transforms[id]; mob != 0 {
		return mob
	}
	if form := a.state.PlayerForms[id]; form.Kind == proto.FormEvolution {
		if d, ok := a.skillDefinition(form.Skill, form.Rank); ok {
			return d.ChangeLevel // the visual model belongs to the client catalog
		}
	}
	return 0
}

// transformed reports a character shown as a creature. A disguised one is still
// a player, with the wings of the look it copied.
func (a *App) transformed(id uint32) bool {
	kind := a.state.PlayerForms[id].Kind
	return a.formMonster(id) != 0 || kind != proto.FormNone && kind != proto.FormDisguise
}

// selfCosmetic is the own item in a cosmetic slot, or the copied one while
// disguised.
func (a *App) selfCosmetic(own [2]uint8, copied func(*proto.UserShape) [2]uint8) [2]uint8 {
	if form := a.state.PlayerForms[a.state.SelfID]; form.Kind == proto.FormDisguise {
		return copied(&form.Shape)
	}
	return own
}

func (a *App) prepareTransforms() {
	v := a.wv
	for id := range v.transforms {
		if a.formMonster(id) == 0 {
			if ch := a.transformedCharacter(id); ch != nil {
				ch.Hidden = false
			}
			delete(v.transforms, id)
		}
	}
	budget := 2
	for id, mob := range a.state.Transforms {
		a.prepareTransform(id, mob, &budget)
	}
	for id, form := range a.state.PlayerForms {
		if form.Kind == proto.FormEvolution {
			a.prepareTransform(id, a.formMonster(id), &budget)
		}
	}
}

func (a *App) prepareTransform(id uint32, mob uint16, budget *int) {
	ch := a.transformedCharacter(id)
	if ch == nil || mob == 0 {
		return
	}
	v := a.wv
	t := v.transforms[id]
	if t == nil || t.typeID != mob {
		actor, err := a.buildWorldMonster(mob)
		if err != nil {
			log.Printf("transformation into monster %d: %v", mob, err)
		}
		if v.transforms == nil {
			v.transforms = map[uint32]*transformActor{}
		}
		t = &transformActor{typeID: mob, actor: actor}
		v.transforms[id] = t
	}
	ch.Hidden = t.actor != nil
	if t.actor == nil {
		return
	}
	pos := render.V3{ch.World[12], ch.World[13], ch.World[14]}
	if !t.placed {
		t.last, t.placed = pos, true
	}
	step := pos.Sub(t.last)
	if step.Len() > .005 {
		t.movedAt = a.clock
	}
	// A jump of several units is a teleport or respawn, not a direction.
	if step[1] = 0; step.Len() > .001 && step.Len() < 5 {
		t.travel = step.Norm()
	}
	t.last = pos
	moving := a.clock-t.movedAt < .2
	// The world matrix's third row points opposite to where the model
	// looks, so a creature looking along its travel uses -travel.
	target := render.V3{ch.World[8], 0, ch.World[10]}.Norm()
	if moving && t.travel.Len() > 0 {
		target = t.travel.Scale(-1)
	}
	world := transformWorld(ch.World, render.V3{ch.World[8], 0, ch.World[10]}.Norm())
	if target.Len() > 0 {
		want := math.Atan2(float64(target[0]), float64(target[2]))
		if !t.turned {
			t.yaw, t.turned = want, true
		}
		t.yaw = turnToward(t.yaw, want, a.frameDT*transformTurnRate)
		sin, cos := math.Sincos(t.yaw)
		world = transformWorld(ch.World, render.V3{float32(sin), 0, float32(cos)})
	}
	t.actor.SetTransform(world)
	action := 6 // idle
	if moving {
		action = 0 // walk
	}
	if err := t.actor.SetAction(action); err != nil {
		a.assets.Missing[err.Error()] = true
	}
	t.actor.Update(float32(a.frameDT))
	t.actor.PrepareEffects(float32(a.frameDT), a.skillEffectsShown(id), true, budget)
}

func (a *App) playFormAttack(id uint32, slot uint8) bool {
	if t := a.wv.transforms[id]; t != nil && t.actor != nil {
		t.actor.PlayOnce(t.actor.AttackAction(slot))
		return true
	}
	return false
}

func (a *App) drawTransforms() {
	v := a.wv
	if v == nil || len(v.transforms) == 0 {
		return
	}
	frustum := render.ViewFrustum(a.scene3d.View, a.scene3d.VisibilityProjection())
	for _, t := range v.transforms {
		if t.actor != nil && t.actor.Visible(frustum, a.scene3d.ClipPlane) {
			t.actor.Draw(a.skinner, a.scene3d)
			// The creature's own effects, as for a real monster.
			t.actor.DrawEffects(a.scene3d)
		}
	}
}
