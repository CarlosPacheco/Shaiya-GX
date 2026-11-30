package world

import (
	"github.com/Spelunkern/Shaiya-GX/internal/proto"
	"github.com/Spelunkern/Shaiya-GX/server/internal/db"
	"testing"
)

func TestGMMapPacketRequiresRole(t *testing.T) {
	s, p := gmWireSession(t, db.Character{ID: 990045, MapID: 1, PosX: 42, PosY: 8, PosZ: 36}, false)
	old := *s.char
	s.handleGMMapTeleport(proto.GMMapTeleportPacket(1, .5, .5))
	if r := gmResponse(t, p); r.GM || r.Message != "GM: access denied." {
		t.Fatal(r)
	}
	if *s.char != old {
		t.Fatal("unauthorized map movement")
	}
}
