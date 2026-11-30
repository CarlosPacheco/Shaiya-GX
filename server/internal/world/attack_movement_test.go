package world

import (
	"github.com/Spelunkern/Shaiya-GX/internal/proto"
	"testing"
	"time"
)

func TestAttackStopBlocksMovementButNotJumpGravity(t *testing.T) {
	s, now := playerPhysicsFixture(t)
	s.commitAttackStop(now)
	x, z := s.char.PosX, s.char.PosZ
	if !s.attackMoveUntil.Equal(now.Add(800 * time.Millisecond)) {
		t.Fatal("attack pause must be 800ms")
	}
	for i := 1; i <= 4; i++ {
		at := now.Add(time.Duration(i) * 100 * time.Millisecond)
		if ok, _ := s.validatePlayerMovement(x+1, s.char.PosY, z, 1, 0, at); !ok {
			t.Fatal("physics failed")
		}
		if s.char.PosX != x || s.char.PosZ != z {
			t.Fatal("movement during attack pause accepted")
		}
	}
	if !s.startMovementJump(now.Add(410 * time.Millisecond)) {
		t.Fatal("attack stop prevented stationary jump")
	}
	oldY := s.char.PosY
	_, _ = s.validatePlayerMovement(x+1, oldY+.5, z, 4|proto.MotionFlag80, 0, now.Add(450*time.Millisecond))
	if s.char.PosX != x || s.char.PosY <= oldY {
		t.Fatal("attack stop froze vertical motion or allowed XZ")
	}
	if !s.attackMovementAllowed() {
		t.Fatal("local patch: stationary jump must allow an airborne attack")
	}
	s.movement.credit = 1
	_, _ = s.validatePlayerMovement(x+.1, s.char.PosY, z, 4|proto.MotionFlag80, 0, now.Add(900*time.Millisecond))
	if s.char.PosX <= x {
		t.Fatal("movement did not resume after recovery")
	}
	if !s.attackMovementAllowed() {
		t.Fatal("local patch: a moving jumping attacker must be allowed")
	}
	// A stationary motion sample cannot authorize a hit before landing.
	_, _ = s.validatePlayerMovement(s.char.PosX, s.char.PosY, s.char.PosZ, 4|proto.MotionFlag80, 0, now.Add(910*time.Millisecond))
	if !s.attackMovementAllowed() {
		t.Fatal("local patch: a stationary airborne sample must not block the attack")
	}
	_, _ = s.validatePlayerMovement(s.char.PosX, .05, s.char.PosZ, 0, 0, now.Add(1600*time.Millisecond))
	if !s.attackMovementAllowed() {
		t.Fatal("landing did not allow a new attack")
	}
}

// Local patch: an airborne attack commits the same stop as on foot, so the
// jumper stops in place while the animation plays and resumes afterwards.
func TestAirborneAttackStopsJumpDrift(t *testing.T) {
	s, now := playerPhysicsFixture(t)
	if !s.startMovementJump(now) {
		t.Fatal("jump refused")
	}
	now = now.Add(100 * time.Millisecond)
	s.validatePlayerMovement(s.char.PosX, s.char.PosY+.6, s.char.PosZ, 4|proto.MotionFlag80, 0, now)
	if !s.attackMovementAllowed() {
		t.Fatal("airborne attack refused")
	}
	s.commitAttackStop(now)
	if !s.attackMoveUntil.Equal(now.Add(800 * time.Millisecond)) {
		t.Fatalf("airborne attack did not commit the 800 ms stop: %v", s.attackMoveUntil)
	}
	x, z, y := s.char.PosX, s.char.PosZ, s.movement.pos[1]
	ok, why := s.validatePlayerMovement(x+.3, s.char.PosY+.3, z, 4|proto.MotionFlag80, 0, now.Add(20*time.Millisecond))
	if !ok || why != "movement paused by attack" {
		t.Fatalf("the airborne stop did not reject movement: ok=%v why=%q", ok, why)
	}
	if s.char.PosX != x || s.char.PosZ != z {
		t.Fatal("movement during the airborne attack stop was accepted")
	}
	if s.movement.pos[1] == y {
		t.Fatal("the attack stop froze vertical motion")
	}
	s.movement.credit = 1
	_, _ = s.validatePlayerMovement(x+.1, s.char.PosY, z, 4|proto.MotionFlag80, 0, now.Add(900*time.Millisecond))
	if s.char.PosX <= x {
		t.Fatal("movement did not resume after the airborne stop")
	}
}

func TestAttackStopCannotBankMovementCredit(t *testing.T) {
	s, now := playerPhysicsFixture(t)
	s.commitAttackStop(now)
	x, z := s.char.PosX, s.char.PosZ
	// No samples during the pause: only 100ms after recovery can earn credit.
	_, _ = s.validatePlayerMovement(x+2, s.char.PosY, z, 1, 0, now.Add(900*time.Millisecond))
	if s.char.PosX-x > .51 {
		t.Fatal("attack recovery time banked movement credit", s.char.PosX-x)
	}
}
