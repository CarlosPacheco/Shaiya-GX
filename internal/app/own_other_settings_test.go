package app

import (
	"testing"

	"github.com/Spelunkern/Shaiya-GX/internal/game"
	"github.com/Spelunkern/Shaiya-GX/internal/proto"
	"github.com/Spelunkern/Shaiya-GX/internal/ui"
)

func TestOwnAndOtherSkillEffects(t *testing.T) {
	a := &App{state: &game.State{SelfID: 7}, gameMenu: &ui.GameMenu{Settings: ui.DefaultClientSettings()}}
	a.gameMenu.Settings.SkillEffects, a.gameMenu.Settings.OtherSkillEffects = false, true
	if a.skillEffectsShown(7) || !a.skillEffectsShown(8) || !a.skillEffectsShown(0) {
		t.Fatal("own effects must follow Own, others and ownerless effects Others")
	}
	a.gameMenu.Settings.SkillEffects, a.gameMenu.Settings.OtherSkillEffects = true, false
	if !a.skillEffectsShown(7) || a.skillEffectsShown(8) || a.skillEffectsShown(0) {
		t.Fatal("switching the columns did not swap the result")
	}
}

func TestOwnSlotSeparatesPlayerFromOthers(t *testing.T) {
	a := &App{state: &game.State{SelfID: 7}}
	if !a.ownSlot(&proto.CharacterSlot{ID: 7}) || a.ownSlot(&proto.CharacterSlot{}) || a.ownSlot(&proto.CharacterSlot{ID: 9}) {
		t.Fatal("in the world only the player's slot is own")
	}
	a.state.SelfID = 0 // character selection: every slot is the player's
	if !a.ownSlot(&proto.CharacterSlot{ID: 9}) {
		t.Fatal("character selection did not use the Own column")
	}
}
