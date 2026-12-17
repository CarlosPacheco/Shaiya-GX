package app

import (
	"github.com/Spelunkern/Shaiya-GX/internal/proto"
	"github.com/Spelunkern/Shaiya-GX/internal/render"
	"github.com/Spelunkern/Shaiya-GX/internal/scene"
)

type petActor struct {
	item    [2]uint8
	actor   *scene.CreatureActor
	pos     render.V3
	facing  render.V3
	checked bool
	visible bool
	running bool
	// ownerPrev and ownerSpeed track the owner's smoothed ground speed.
	ownerPrev  render.V3
	ownerSpeed float32
}

func (a *App) prepareSelfPet(pos, heading render.V3) {
	var item [2]uint8
	if a.state.InventoryReady {
		it := a.state.Inventory[[2]uint8{0, proto.PetSlot}]
		item = [2]uint8{it.Type, it.TypeID}
	} else if slot, ok := a.selfSlot(); ok {
		item = slot.Pet
	}
	disguised := a.state.PlayerForms[a.state.SelfID].Kind == proto.FormDisguise
	a.preparePet(&a.wv.selfPet, item, pos, heading, disguised || a.state.Self.Concealed || a.state.Self.Dead || a.wv.ladder.Active)
}

func (a *App) resolvePet(p *petActor) *scene.CreatureActor {
	if p.item[0] == proto.PetType && !p.checked {
		p.checked = true
		if model, ok := a.itemModel(p.item[0], p.item[1]); ok {
			p.actor = a.assets.BuildPet(model)
		}
	}
	return p.actor
}

func (a *App) preparePet(p *petActor, item [2]uint8, owner, heading render.V3, hidden bool) {
	hidden = hidden || !a.clientSettings().Pets
	if p.item != item {
		*p = petActor{item: item}
	}
	if item[0] != proto.PetType {
		return
	}
	// Keep distant actors in cache, but skip their movement, animation and draw.
	distanceFromSelf := owner.Sub(a.wv.pos)
	if hidden || distanceFromSelf.Dot(distanceFromSelf) > 45*45 {
		p.visible = false
		return
	}
	if a.resolvePet(p) == nil {
		return
	}
	heading[1] = 0
	heading = heading.Norm()
	right := render.V3{-heading[2], 0, heading[0]}
	target := owner.Sub(heading.Scale(.75)).Add(right.Scale(1.2))
	previous := p.pos
	gap := owner.Sub(p.pos)
	if !p.visible || gap.Dot(gap) > 30*30 {
		p.pos, p.facing, p.running = target, heading, false
	} else {
		// The pet keeps the owner's pace: it moves for as long as the owner
		// does, and rests only once the owner has stopped and it has arrived.
		dt := max(float32(a.frameDT), 1e-4)
		moved := owner.Sub(p.ownerPrev)
		moved[1] = 0
		p.ownerSpeed += (moved.Len()/dt - p.ownerSpeed) * min(1, dt*8)
		ownerMoving := p.ownerSpeed > .5
		towards := target.Sub(p.pos)
		towards[1] = 0
		distance := towards.Len()
		p.running = ownerMoving && distance > .02 || distance > 1.2 || p.running && distance > .25
		if p.running {
			// Never slower than the owner, with extra speed to close a gap.
			speed := max(8, p.ownerSpeed*1.1) + distance*2
			if distance > .01 {
				step := min(distance, speed*dt)
				p.pos = p.pos.Add(towards.Scale(step / distance))
				if distance > .3 || !ownerMoving {
					p.facing = towards.Scale(1 / distance)
				} else {
					p.facing = heading
				}
			}
		}
	}
	p.ownerPrev = owner
	if !p.visible || p.pos != previous {
		w := a.wv.world
		if w.HasTerrain() {
			p.pos = w.MobGroundPosition(p.pos)
		} else {
			// Stay on the owner's floor in dungeons with overlapping levels.
			origin := render.V3{p.pos[0], owner[1] + 1.5, p.pos[2]}
			if floor, ok := w.RayFloor(origin, render.V3{0, -1, 0}, 4); ok {
				p.pos[1] = floor[1]
			}
		}
	}
	p.visible = true
	p.actor.SetPetMotion(p.running)
	p.actor.Update(float32(a.frameDT))
	p.actor.SetTransform(render.Basis(p.pos, p.facing.Scale(-1), render.V3{0, 1, 0}))
}

func (a *App) queuePet(p *petActor, frustum render.Frustum) {
	s := a.scene3d
	if p.visible && !s.Shadow && s.ClipPlane == ([4]float32{}) && p.actor.Visible(frustum, s.ClipPlane) {
		a.wv.mobPoseSamples.Sample(p.actor.Character)
		a.wv.crowdCharacters = append(a.wv.crowdCharacters, p.actor.Character)
	}
}

func (a *App) drawRosterPet(w *scene.World, owner render.V3) {
	item := a.chars.Chars[a.chars.Selected].Pet
	if a.rosterPet.item != item {
		a.rosterPet = petActor{item: item}
	}
	pet := a.resolvePet(&a.rosterPet)
	if pet == nil || !a.clientSettings().Pets {
		return
	}
	// Core places the pet to the side of the character on the selection scene.
	pos := owner.Add(render.V3{-1.5, 0, 1})
	pos[1] = w.Height(pos[0], pos[2])
	pet.SetTransform(render.Basis(pos, selectActorFwd.Scale(-1), render.V3{0, 1, 0}))
	pet.Update(float32(a.frameDT))
	if s := a.scene3d; pet.Visible(render.ViewFrustum(s.View, s.VisibilityProjection()), s.ClipPlane) {
		pet.Draw(a.skinner, s)
	}
}
