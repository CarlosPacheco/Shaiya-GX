package app

import (
	"testing"

	"github.com/Spelunkern/Shaiya-GX/internal/proto"
)

func TestRenamePacketMatchesNativeWriter(t *testing.T) {
	p := proto.RenameCharacterPacket(7, "NewHero")
	if len(p) != 0x1b || proto.Op(p) != proto.RenameCharacter || p[2] != 7 || string(p[6:13]) != "NewHero" || p[13] != 0 {
		t.Fatalf("packet % x", p)
	}
}

func TestValidRenameFollowsNativeChecks(t *testing.T) {
	for name, want := range map[string]int{"ab": 5039, " abc": 5039, "ab$c": 5040, "Héroe": 5040, "Hero_1.x-y": 0} {
		if got := validRename(name); got != want {
			t.Errorf("%q: %d, want %d", name, got, want)
		}
	}
}
