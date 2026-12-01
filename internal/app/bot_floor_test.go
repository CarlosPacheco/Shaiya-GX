package app

import (
	"testing"

	"github.com/Spelunkern/Shaiya-GX/internal/proto"
	"github.com/Spelunkern/Shaiya-GX/internal/render"
)

func TestBotIDRange(t *testing.T) {
	for _, c := range []struct {
		id  uint32
		bot bool
	}{{1, false}, {proto.BotIDBase, false}, {proto.BotIDBase + 1, true}, {proto.BotIDBase + 999, true}, {0x70000000, false}} {
		if proto.IsBotID(c.id) != c.bot {
			t.Fatalf("IsBotID(%#x) = %v", c.id, !c.bot)
		}
	}
}

func TestBotFloorWithoutWorldKeepsPosition(t *testing.T) {
	var r remoteActor
	p := render.V3{10, 5, 20}
	if got := r.botFloor(nil, p); got != p {
		t.Fatalf("botFloor(nil) = %v", got)
	}
}
