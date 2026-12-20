package app

import (
	"strings"

	"github.com/Spelunkern/Shaiya-GX/internal/game"
	"github.com/Spelunkern/Shaiya-GX/internal/proto"
	"github.com/Spelunkern/Shaiya-GX/internal/scene"
)

var gestures = map[string]uint8{
	"/victory": 116, "/beg": 117, "/love": 118, "/laugh": 119, "/clap": 120,
	"/greet": 121, "/start": 122, "/forgive": 123, "/defeat": 123, "/provoke": 124, "/insult": 125,
}

func cancelGesture(actor *scene.Character) {
	if actor.PlayingGesture() || actor.PlayingIdleVariation() {
		actor.ReleaseAction()
	}
}

// 0x560e30 uses sysmsg 5228..5237 and substitutes the actor name into <p>.
// As in the original, an unknown name or missing localized text emits nothing.
func (a *App) confirmedGesture(op proto.Opcode) {
	if op != proto.CharacterMotion || a.state == nil {
		return
	}
	m := a.state.LastMotion
	if _, ok := proto.GestureAction(m.Motion); !ok {
		return
	}
	name := ""
	if m.ID == a.state.SelfID {
		for _, slot := range a.state.Slots {
			if slot.ID == m.ID {
				name = slot.Name
				break
			}
		}
	} else if entity := a.state.Entities[m.ID]; entity != nil && entity.Shape != nil {
		name = entity.Shape.Name
	}
	message := a.msg.Get(5228 + int(m.Motion-116))
	if name != "" && message != "" {
		a.systemMessage(0, 5228+int(m.Motion-116), map[string]string{"p": name})
	}
}

// These commands expose the ten original social motions until the native
// gesture panel is reconstructed. Only the server echo starts the animation.
func (a *App) gestureCommand(text string) bool {
	motion, ok := gestures[strings.ToLower(strings.TrimSpace(text))]
	if !ok {
		return false
	}
	// In a duel /defeat concedes it (0x4796fb sends 0x2406). The original
	// server answers 0x2406 2, which leaves the defeat pose pending
	// (0x562bd9); the GX server scores the surrender as a loss (0x2405 2,
	// no pose), so the pose is queued here. Both use the one pending slot
	// that playDuelGesture sends once the player is idle, so it plays once.
	if strings.EqualFold(strings.TrimSpace(text), "/defeat") && a.state != nil && a.state.Duel.Phase == game.DuelFighting && a.world != nil {
		if err := a.world.Send(proto.DuelGiveUpPacket()); err != nil {
			a.backToLoginID(12038)
			return true
		}
		a.duel.gesture = duelDefeat
		return true
	}
	a.sendGesture(motion)
	return true
}

func (a *App) sendGesture(motion uint8) {
	if a.state == nil || a.wv == nil || a.world == nil {
		return
	}
	if a.state.Self.Dead || a.state.Self.Mounted || a.state.Self.Sitting || a.wv.sitPending || a.wv.self != nil && a.wv.self.PlayingAction(11) {
		a.questMessageID(12095)
		return
	}
	if a.wv.moving || a.wv.swimming() {
		a.questMessageID(12096)
		return
	}
	// Idle variations are ambient poses and may yield to a deliberate gesture.
	// Other one-shot animations must finish before a gesture can replace them.
	if actor := a.wv.self; actor != nil && actor.ActionActive() && !actor.PlayingIdleVariation() {
		return
	}
	if err := a.world.Send(proto.StopAttackPacket()); err != nil {
		a.backToLoginID(12093)
		return
	}
	a.wv.attackSent, a.wv.engagedID = false, 0
	if a.wv.approachTarget != 0 && !a.wv.approachLoot && !a.wv.approachInteract {
		a.wv.approachTarget, a.wv.approachSkill = 0, nil
	}
	if err := a.world.Send(proto.MotionPacket(motion)); err != nil {
		a.backToLoginID(12094)
	}
}
