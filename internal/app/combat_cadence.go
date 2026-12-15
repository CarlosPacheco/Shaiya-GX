package app

import (
	"time"

	"github.com/Spelunkern/Shaiya-GX/internal/data/sdata"
	"github.com/Spelunkern/Shaiya-GX/internal/scene"
	"github.com/Spelunkern/Shaiya-GX/internal/skilltiming"
)

// skillSendEarly lets a skill leave slightly before the interval ends: the
// server keeps the latest early request and runs it exactly at its deadline, so
// network latency and its own tick no longer add to every cycle.
const skillSendEarly = .15

type skillActionState struct {
	id                       uint16
	skillAt, actionAt, floor float64
	known                    bool
}

type skillReservation struct {
	id                      uint16
	at                      float64
	previous                skillActionState
	previousMove, moveUntil float64
}

func (a *App) skillActionSnapshot() skillActionState {
	v := &a.skills
	return skillActionState{v.lastSkillID, v.lastSkillAt, v.lastActionAt, v.actionFloor, v.actionKnown}
}

// A request reserves the shared cadence immediately for responsive input.
// Only a refusal can undo it; a real cast that misses still consumes cadence.
func (a *App) finishSkillReservation(id uint16, rejected bool) {
	v := &a.skills
	for i, r := range v.reservations {
		if r.id != id {
			continue
		}
		if rejected {
			// If another request followed this one, its saved state must skip
			// the rejected reservation as well.
			for _, later := range v.reservations[i+1:] {
				if later.previous.id == r.id && later.previous.skillAt == r.at {
					later.previous = r.previous
				}
				if later.previousMove == r.moveUntil {
					later.previousMove = r.previousMove
				}
			}
			if v.lastSkillID == r.id && v.lastSkillAt == r.at && v.lastActionAt == r.at {
				p := r.previous
				v.lastSkillID, v.lastSkillAt, v.lastActionAt, v.actionFloor, v.actionKnown = p.id, p.skillAt, p.actionAt, p.floor, p.known
				if a.wv != nil && a.wv.attackMoveUntil == r.moveUntil {
					a.wv.attackMoveUntil = r.previousMove
				}
			}
		}
		v.reservations = append(v.reservations[:i], v.reservations[i+1:]...)
		return
	}
}

func (a *App) combatActionReady() bool { return a.actionReadyWithin(0) }

func (a *App) actionReadyWithin(early float64) bool {
	sp := a.state.Self.Speed
	if sp == nil {
		return !a.skills.actionKnown
	}
	interval, ok := a.actionInterval(sp.Attack)
	// The original keeps the action busy until its animation ends
	// (0x40ff40), so a skill's own clip is a floor the early send cannot cut.
	return ok && (!a.skills.actionKnown || a.clock-a.skills.lastActionAt >= max(0, interval.Seconds()-early, a.skills.actionFloor))
}

// actionInterval mirrors the server: the table, capped by the basic-attack clip
// at the animation rate of the equipped weapon.
func (a *App) actionInterval(tier uint8) (time.Duration, bool) {
	weapon := a.state.Inventory[[2]uint8{0, 5}]
	base, have := a.weaponAttackTime(weapon.Type, weapon.TypeID)
	return skilltiming.IntervalFor(tier, base, have)
}
func (a *App) markCombatAction() {
	a.skills.lastSkillID = 0
	a.skills.actionFloor = 0
	a.skills.lastActionAt, a.skills.actionKnown = a.clock, true
}

// skillClipFloor is how long the skill's own animation runs. Weapon swings are
// already bounded by the basic-attack cadence and timed casts by their cast.
func (a *App) skillClipFloor(id uint16, d sdata.Skill) float64 {
	if skilltiming.Spin(id) {
		return skilltiming.SpinCadence.Seconds()
	}
	if d.ReadyTime > 0 || a.wv == nil || a.wv.self == nil {
		return 0
	}
	slot := scene.SkillAction(d.Animation, d.Attack, d.Effect, a.playerWeapon(a.state.SelfID), 0)
	if slot != 87 && slot != 90 && slot != 93 && (slot < 100 || slot > 110) {
		return skilltiming.Minimum(id).Seconds()
	}
	return max(skilltiming.Minimum(id).Seconds(), float64(a.wv.self.ActionSeconds(slot)))
}

func (a *App) skillActionReady(id uint16, d sdata.Skill) bool {
	if a.wv != nil && a.wv.dashes[a.state.SelfID].Source != 0 {
		return false
	}
	return a.actionReadyWithin(skillSendEarly)
}
