package world

import (
	"testing"
	"time"

	"github.com/Spelunkern/Shaiya-GX/internal/proto"
)

// Mobs on a mask carry their height as a hint for the client's floor search;
// a mob without navigation or authored height keeps the native layout.
func TestMobHeightProtocol(t *testing.T) {
	m := NewStaticMob(nil, 1, 12, 34, nil, 0)
	m.PosY = 11.5
	m.moveDuration = 250 * time.Millisecond
	spawn, err := proto.DecodeMobEnter(buildMobEnter(&m, false)[2:])
	if err != nil || spawn.HeightKnown {
		t.Fatalf("mob without navigation sent a height: %v %v", spawn, err)
	}
	m.nav = &mobNav{grid: true}
	spawn, err = proto.DecodeMobEnter(buildMobEnter(&m, false)[2:])
	if err != nil || !spawn.HeightKnown || spawn.Y != 11.5 {
		t.Fatalf("event mob height %v %v", spawn, err)
	}
	move, err := proto.DecodeMobMove(buildMobMove(&m, 1)[2:])
	if err != nil || !move.HeightKnown || move.Y != 11.5 || move.DurationMS != 250 {
		t.Fatalf("event mob move height %v %v", move, err)
	}
}
