package app

import (
	"github.com/Spelunkern/Shaiya-GX/internal/game"
	"github.com/Spelunkern/Shaiya-GX/internal/proto"
	"github.com/Spelunkern/Shaiya-GX/internal/render"
	"github.com/Spelunkern/Shaiya-GX/internal/scene"
	"github.com/Spelunkern/Shaiya-GX/internal/session"
)

// EP5.4 0x560500 selects ALT 0x5B on the outgoing actor and stores the
// destination for the world loop (0x42EAAC), which never waits for it: within
// the map the actor is placed in that same pass. GX plays it out only before a
// map change, where the loading screen follows anyway.
const teleportAction = 91

type teleportDeparture struct {
	world  *session.World
	view   *worldView
	packet []byte
	effect *scene.Effect
	ready  bool
}

func (a *App) beginTeleportDeparture(p []byte) bool {
	v := a.wv
	if proto.Op(p) != proto.CharacterMapTeleport || a.state == nil ||
		a.state.Phase != game.PhaseInWorld || !a.InWorld() || a.loading.active ||
		a.state.MapID != v.mapID || v.self == nil || a.state.Self.Dead {
		return false
	}
	to, err := proto.DecodeMapPosition(p)
	if err != nil || to.ID != a.state.SelfID || to.MapID == v.mapID || a.gmMapArrival.armed && to == a.gmMapArrival.at {
		return false
	}
	a.gmMapArrival = gmClickArrival{}
	if v.self.ActionSeconds(teleportAction) <= 0 || !v.self.PlayAction(teleportAction, true) {
		return false
	}
	v.moving, v.turning, v.travel, v.autoRun = false, false, false, false
	v.clearVisualCorrection()
	a.stopCastEffects(to.ID)
	fx := a.loadSkillEffect("Effect/Portal.EFT", 0)
	if fx != nil {
		matrix := render.Identity()
		matrix[12], matrix[13], matrix[14] = v.pos[0], v.pos[1], v.pos[2]
		fx.SetTransform(matrix)
		v.impacts = append(v.impacts, skillImpact{instance: fx, authoredLifetime: true, fixedWorld: &matrix})
	}
	a.teleportDeparture = teleportDeparture{world: a.world, view: v, packet: p, effect: fx}
	return true
}

func (a *App) updateTeleportDeparture(dt float64) {
	departure := &a.teleportDeparture
	departure.view.self.Update(float32(max(0, dt)))
	departure.ready = departure.view.self.ActionFinished()
}

// The GX server sends a zero-motion echo with the same raw coordinates as
// 020B. Keep the resolved feet position if that echo arrives after placement.
func (a *App) reconcileTeleportEcho(p []byte) bool {
	switch proto.Op(p) {
	case proto.CharacterMapTeleport:
		if to, err := proto.DecodeMapPosition(p); err == nil && to.ID == a.state.SelfID {
			a.teleportArrivalEcho = to
			initialSnapshot := a.loading.active || a.wv != nil && a.wv.mapID != to.MapID
			if to != a.gmMapArrival.at || (!a.gmMapArrival.armed && !initialSnapshot) {
				a.gmMapArrival = gmClickArrival{}
			}
			a.gmMapArrival.armed = false
		}
	case proto.CharacterMove:
		if a.teleportArrivalEcho.ID == 0 {
			return false
		}
		move, err := proto.DecodeUserMove(p)
		if err != nil || move.ID != a.state.SelfID {
			return false
		}
		to := a.teleportArrivalEcho
		a.teleportArrivalEcho = proto.MapPosition{}
		v := a.wv
		if v == nil || v.mapID != a.state.MapID || to.MapID != v.mapID || to.ID != move.ID ||
			move.Motion != 0 || to.X != move.X || to.Y != move.Y || to.Z != move.Z {
			return false
		}
		a.state.Self.X, a.state.Self.Y, a.state.Self.Z = v.pos[0], v.pos[1], v.pos[2]
		// Keep the movement packet's authoritative heading without a second
		// reset of the camera or of the character's settled position.
		v.applyConfirmedFacing(move.Dir)
		return true
	}
	return false
}
