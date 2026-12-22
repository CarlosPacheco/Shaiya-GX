package app

import (
	"fmt"
	"math"
	"strconv"

	"github.com/Spelunkern/Shaiya-GX/internal/data/sdata"
	"github.com/Spelunkern/Shaiya-GX/internal/proto"
)

// For consumables, ReqIg is a shared reuse group. Mounts use seconds. This is the native
// ItemUse table, also enforced by Rapture cooldownForReqIg.
func itemReuseSeconds(group uint8) float64 {
	switch group {
	case 1:
		return 15
	case 2:
		return 20
	case 3:
		return 25
	case 4:
		return 30
	case 5:
		return 60
	case 6:
		return 120
	case 10:
		return 600
	case 11:
		return 2
	}
	return 0
}

func (a *App) itemCooldown(it proto.InventoryItem) float64 {
	if it.Type == 42 {
		return max(0, a.vehicle.cooldownEnd-a.clock)
	}
	if a.arc == nil && a.items == nil {
		return 0
	}
	if d := a.itemsItem(it.Type, it.TypeID); d != nil {
		return max(0, a.inventory.cooldowns[d.ReqIg]-a.clock)
	}
	return 0
}

// itemCastsBuff reports whether using the item casts a skill on its user
// (remedies, nostrums, charms), which stops movement like any other cast.
func (a *App) itemCastsBuff(d *sdata.Item) bool {
	if d == nil || d.Range == 0 || d.AttackTime == 0 {
		return false
	}
	a.loadSkills()
	return a.skillDefs[sdata.SkillKey{ID: d.Range, Level: d.AttackTime}].Effect == 4
}

// itemStop is the movement given up for an item request still unanswered.
type itemStop struct {
	pending                 bool
	previousMove, moveUntil float64
	autoRun                 bool
}

// stopForItem sends the final position before a buff item request. The server
// stops the character on receipt: steps taken while waiting for its answer
// would be refused and pulled back.
func (a *App) stopForItem(it proto.InventoryItem) bool {
	v := a.wv
	if v == nil || a.state.Self.Mounted || a.state.CompulsionSource != 0 || v.dashes[a.state.SelfID].Source != 0 ||
		!a.itemCastsBuff(a.itemsItem(it.Type, it.TypeID)) {
		return true
	}
	stop := itemStop{pending: true, previousMove: v.attackMoveUntil, autoRun: v.autoRun}
	travel := v.travel
	if !a.stopForAttack() {
		return false
	}
	v.travel = travel
	stop.moveUntil = v.attackMoveUntil
	v.itemStop = stop
	return true
}

// finishItemStop closes the request; a refusal gives the movement back.
func (a *App) finishItemStop(rejected bool) {
	v := a.wv
	if v == nil || !v.itemStop.pending {
		return
	}
	stop := v.itemStop
	v.itemStop = itemStop{}
	if rejected && v.attackMoveUntil == stop.moveUntil {
		v.attackMoveUntil, v.autoRun = stop.previousMove, stop.autoRun
	}
}

type potionRestoration struct {
	name     string
	before   proto.Pools
	pools    [3]bool
	deadline float64
}

// Never start a reuse timer on a request or a refusal. One ACK starts every
// shortcut/inventory icon in the same group, regardless of bag or item ID.
func (a *App) confirmedItems(op proto.Opcode) {
	v := &a.inventory
	if op == proto.GXItemCooldownReset {
		clear(v.cooldowns)
		a.vehicle.cooldownEnd = 0
		return
	}
	if op == proto.UseItem {
		it := a.state.LastItemUse
		if it.ID != a.state.SelfID || it.Type == 0 {
			return
		}
		if d := a.itemsItem(it.Type, it.TypeID); d != nil {
			if a.itemCastsBuff(d) {
				a.markCombatAction()
				if a.wv != nil {
					a.confirmSkillStop(0)
				}
			}
			if seconds := itemReuseSeconds(d.ReqIg); seconds > 0 {
				if v.cooldowns == nil {
					v.cooldowns = map[uint8]float64{}
				}
				v.cooldowns[d.ReqIg] = a.clock + seconds
			}
			if (d.Special == 0 || d.Special == 17) && (d.RecoveryHP > 0 || d.RecoveryMP > 0 || d.RecoverySP > 0) {
				v.restoration = &potionRestoration{d.Name, a.state.Pools, [3]bool{d.RecoveryHP > 0, d.RecoveryMP > 0, d.RecoverySP > 0}, a.clock + 2}
			}
		}
	}
	if op != proto.CharacterCurrentHitpoints || v.restoration == nil {
		return
	}
	r := v.restoration
	v.restoration = nil
	if a.clock > r.deadline {
		return
	}
	for i, pool := range []struct {
		name          string
		before, after uint32
	}{
		{"HP", r.before.HP, a.state.Pools.HP}, {"MP", r.before.MP, a.state.Pools.MP}, {"SP", r.before.SP, a.state.Pools.SP},
	} {
		if r.pools[i] && pool.after > pool.before {
			a.systemMessage(4, 100, map[string]string{"v": strconv.FormatUint(uint64(pool.after-pool.before), 10), "hp": pool.name, "i": r.name})
		}
	}
}

func (a *App) drawItemCooldown(it proto.InventoryItem, x, y, size int) {
	if a.clock < a.inventory.tap[[2]uint8{it.Bag, it.Slot}] {
		a.sprites.Draw(a.white, float32(x), float32(y), float32(size), float32(size), 0, 0, 1, 1, [4]float32{1, 1, 1, 80.0 / 255})
	}
	if left := a.itemCooldown(it); left > 0 {
		d := a.itemsItem(it.Type, it.TypeID)
		if d == nil {
			return
		}
		a.sprites.DrawCooldown(a.white, float32(x), float32(y), float32(size), float32(left/max(1, itemCooldownDuration(d))), [4]float32{1, 0, 0, 80.0 / 255})
		text := fmt.Sprintf("%.0f", math.Ceil(left))
		a.font.Draw(a.sprites, text, x+(size-a.font.Width(text))/2, y+(size-13)/2, [4]float32{1, 1, 0, 1}, size)
	}
}

func itemCooldownDuration(d *sdata.Item) float64 {
	if d.Type == 42 {
		return float64(d.ReqIg)
	}
	return itemReuseSeconds(d.ReqIg)
}
