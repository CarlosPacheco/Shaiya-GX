package world

import (
	"testing"
	"time"

	"github.com/Spelunkern/Shaiya-GX/server/internal/db"
)

// playerPhysicsFixture is a selected character on a map without geometry.
func playerPhysicsFixture(t *testing.T) (*Session, time.Time) {
	t.Helper()
	s := &Session{char: &db.Character{ID: 1, MapID: 60001, PosX: 8, PosY: .05, PosZ: 5, MaxHP: 100, CurrentHP: 100}}
	now := time.Now()
	if err := s.initPlayerMovement(now); err != nil {
		t.Fatal(err)
	}
	return s, now
}

func TestPlayerSpeedBudgetUsesServerTime(t *testing.T) {
	s, now := playerPhysicsFixture(t)
	now = now.Add(100 * time.Millisecond)
	ok, reason := s.validatePlayerMovement(28, .05, 5, 1, 0, now)
	if !ok || reason == "" || s.char.PosX > 9 {
		t.Fatalf("teleport-length step accepted: %v %q %+v", ok, reason, s.char)
	}
}

func TestPlayerRiseIsBoundedWithoutGeometry(t *testing.T) {
	s, now := playerPhysicsFixture(t)
	for i := range 20 {
		now = now.Add(100 * time.Millisecond)
		s.validatePlayerMovement(8, float32(i+1)*2, 5, 0, 0, now)
	}
	if s.char.PosY > .1 {
		t.Fatalf("standing character climbed to %.2f", s.char.PosY)
	}
	// Walking up a slope gains height with horizontal travel.
	s, now = playerPhysicsFixture(t)
	now = now.Add(200 * time.Millisecond)
	if _, reason := s.validatePlayerMovement(8.5, .6, 5, 1, 0, now); reason != "" || s.char.PosY != .6 {
		t.Fatalf("slope step refused: %q %+v", reason, s.char)
	}
}

func TestPlayerJumpGrantsBoundedRise(t *testing.T) {
	s, now := playerPhysicsFixture(t)
	if !s.startMovementJump(now) {
		t.Fatal("jump refused")
	}
	now = now.Add(300 * time.Millisecond)
	if _, reason := s.validatePlayerMovement(8, 1.4, 5, 0x80, 0, now); reason != "" {
		t.Fatalf("jump apex refused: %q", reason)
	}
	now = now.Add(100 * time.Millisecond)
	s.validatePlayerMovement(8, 4, 5, 0x80, 0, now)
	if s.char.PosY > .05+maxJumpRise+.01 {
		t.Fatalf("jump rose to %.2f", s.char.PosY)
	}
	if s.startMovementJump(now) {
		t.Fatal("second impulse in the air")
	}
}

func TestFallDamageUsesReportedDescent(t *testing.T) {
	s, now := playerPhysicsFixture(t)
	s.char.PosY = 40
	s.movement.ready = false
	s.initPlayerMovement(now)
	for _, y := range []float32{37, 30, 20, 12} {
		now = now.Add(100 * time.Millisecond)
		s.validatePlayerMovement(8, y, 5, 0, 0, now)
	}
	if s.char.CurrentHP != 100 {
		t.Fatal("damage before landing")
	}
	now = now.Add(100 * time.Millisecond)
	s.validatePlayerMovement(8, 12, 5, 0, 0, now)
	if s.char.CurrentHP == 100 {
		t.Fatal("28 unit fall did no damage")
	}
	// Walking down a gentle slope is not a fall.
	s, now = playerPhysicsFixture(t)
	for i := range 30 {
		now = now.Add(100 * time.Millisecond)
		s.validatePlayerMovement(8+float32(i+1)*.5, .05-float32(i+1)*.4, 5, 1, 0, now)
	}
	now = now.Add(100 * time.Millisecond)
	s.validatePlayerMovement(s.char.PosX, s.char.PosY, 5, 0, 0, now)
	if s.char.CurrentHP != 100 {
		t.Fatalf("slope walk damaged: %+v", s.char)
	}
}

func TestUnderwaterIsBelowTheUniversalSurface(t *testing.T) {
	if underwater(-1.5) || !underwater(-1.7) {
		t.Fatal("water surface")
	}
	s, now := playerPhysicsFixture(t)
	s.char.PosY = -3
	s.movement.ready = false
	s.initPlayerMovement(now)
	now = now.Add(100 * time.Millisecond)
	s.validatePlayerMovement(8, 5, 5, 1, 0, now)
	if s.char.PosY > -2.6 {
		t.Fatalf("swimmer rose %.2f in 100 ms", s.char.PosY+3)
	}
}
