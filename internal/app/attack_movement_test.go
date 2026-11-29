package app

import (
	"testing"

	"github.com/Spelunkern/Shaiya-GX/internal/data/sdata"
	"github.com/Spelunkern/Shaiya-GX/internal/proto"
)

func TestAttackerJumpMovementAndSharedPause(t *testing.T) {
	a := inputApp()
	a.clock = 10
	a.wv.jumping = true
	a.wv.moving = true
	if !a.attackMovementAllowed() {
		t.Fatal("local patch: a moving jump can attack")
	}
	a.wv.moving = false
	if !a.attackMovementAllowed() {
		t.Fatal("local patch: a stationary jump can attack before landing")
	}
	a.confirmAttackStop()
	if a.wv.attackMoveUntil != 10.8 {
		t.Fatal("local patch: an airborne swing must commit the same 800 ms stop", a.wv.attackMoveUntil)
	}
	a.wv.jumping = false
	a.wv.moving = true
	if !a.attackMovementAllowed() {
		t.Fatal("grounded moving player cannot stop to attack")
	}
	a.wv.moving = false
	if !a.stopForAttack() {
		t.Fatal("stop failed")
	}
	if a.wv.attackMoveUntil != 10.8 {
		t.Fatal("pause differs from 800ms", a.wv.attackMoveUntil)
	}
}

func TestAirborneCombatIsNotDeferred(t *testing.T) {
	a := inputApp()
	const target = 42
	a.wv.startJumpAnimation()
	if !a.attackMovementAllowed() {
		t.Fatal("local patch: takeoff must already allow combat")
	}
	if a.deferAirAction(target, nil) {
		t.Fatal("local patch: an airborne attack must not wait for the landing")
	}
	if a.wv.landingAction.target != 0 || a.wv.landingAction.packet != nil {
		t.Fatal("the landing queue must stay empty")
	}
}

func TestEverySkillStopsMovementIncludingSelfCasts(t *testing.T) {
	for _, effect := range []uint8{1, 2, 3, 4, 5} {
		a := inputApp()
		a.clock = 10
		a.state.Skills[1] = proto.LearnedSkill{ID: 77, Level: 1, Number: 1}
		a.skillDefs = map[sdata.SkillKey]sdata.Skill{{ID: 77, Level: 1}: {Effect: effect}}
		if !a.prepareSkillMovement(proto.UseSkillPacket(1, a.state.SelfID, true)) || a.wv.attackMoveUntil != 10.8 {
			t.Fatal("skill did not commit shared pause", effect, a.wv.attackMoveUntil)
		}
	}
}
