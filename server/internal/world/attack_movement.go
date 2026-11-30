package world

import (
	"github.com/Spelunkern/Shaiya-GX/internal/attackspeed"
	"github.com/Spelunkern/Shaiya-GX/internal/mapgeometry"
	"github.com/Spelunkern/Shaiya-GX/internal/proto"
	"time"
)

// Local patch: attacks and spell casts are allowed in the air. GX required
// ground support, which the original client never did; it also froze jump
// mobility. Only the attacker is checked.
func (s *Session) attackMovementAllowed() bool {
	m := &s.movement
	_ = m
	return true
}

func (s *Session) commitAttackStop(now time.Time) {
	m := &s.movement
	// Local patch: the attack stop also applies in the air, so a jumper stops in
	// place while the swing or cast animation plays, exactly like on the ground.
	s.attackMoveUntil = now.Add(attackspeed.MovementPauseMilliseconds * time.Millisecond)
	if m.ladder.Active {
		m.ladder.Mode = mapgeometry.LadderHold
		s.notifyLadder()
	}
	m.credit = 0
	m.budgetAt = now
	m.motion = 0
	if m.jumping {
		m.motion = 4 | proto.MotionFlag80
	}
	if s.player != nil {
		s.player.UpdateMotion(m.motion, m.direction)
		s.sendToViewers(buildCharacterMove(s.char, m.motion, m.direction), "attack movement stop")
	}
}
