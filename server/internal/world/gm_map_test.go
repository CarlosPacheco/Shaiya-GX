package world

import (
	"github.com/Spelunkern/Shaiya-GX/internal/proto"
	"github.com/Spelunkern/Shaiya-GX/server/internal/db"
	"testing"
	"time"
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

func TestGMMapClickLandingResetsFallBaseline(t *testing.T) {
	s, now := fallSession(t, 90)
	s.isAdmin = true
	before := s.char.CurrentHP
	at := proto.MapPosition{ID: s.char.ID, MapID: realMap(s.char.MapID), X: s.char.PosX, Y: s.char.PosY, Z: s.char.PosZ}
	s.gmMapLanding = gmMapLanding{at: at, until: now.Add(time.Minute)}
	s.movement.falling = true
	s.handleCharacterMove(proto.MovePacket(0, 0, at.X, 70, at.Z))
	if s.char.PosY != at.Y {
		t.Fatal("movement received before the landing changed the height")
	}
	at.Y = .045
	s.confirmGMMapLanding(at, now)
	if s.char.PosY != at.Y || s.movement.falling || s.movement.fallPeak != at.Y {
		t.Fatalf("landing baseline was not reset: %+v", s.movement)
	}
	if _, why := s.validatePlayerMovement(at.X, at.Y, at.Z, 0, 0, now.Add(time.Second)); why != "" ||
		s.char.CurrentHP != before || s.dead {
		t.Fatalf("GM landing caused fall damage: %s, HP=%d want %d", why, s.char.CurrentHP, before)
	}
	// Fall damage after a new real drop still applies to this GM.
	s.char.PosY = 45
	s.movement = playerMovement{}
	finishTestFall(s, now.Add(2*time.Second))
	if s.char.CurrentHP >= before {
		t.Fatal("landing granted lasting fall immunity")
	}
}

func TestGMMapLandingSuppressesPortalUntilExit(t *testing.T) {
	s, now := fallSession(t, 10)
	ch := s.char
	sh := shard(ch.MapID)
	sh.mu.Lock()
	original := sh.entities.Portals
	sh.entities.Portals = []MapPortal{{Index: 0, PosX: ch.PosX, PosY: ch.PosY, PosZ: ch.PosZ, TargetMapID: 2}}
	sh.mu.Unlock()
	t.Cleanup(func() { sh.mu.Lock(); sh.entities.Portals = original; sh.mu.Unlock() })

	s.gmMapLanding = gmMapLanding{at: proto.MapPosition{ID: ch.ID}, until: now.Add(time.Minute)}
	s.gmPortalBlocked = true
	if !s.blocksGMMapPortal() {
		t.Fatal("portal allowed before resolving the arrival height")
	}
	s.gmMapLanding = gmMapLanding{}
	s.handleEnteredPortal(0)
	if !s.blocksGMMapPortal() || ch.MapID == 2 {
		t.Fatal("portal activated where the GM landed")
	}
	ch.PosX += 10
	if s.blocksGMMapPortal() {
		t.Fatal("portal suppression survived leaving the volume")
	}
	ch.PosX -= 10
	if s.blocksGMMapPortal() {
		t.Fatal("portal suppression returned when re-entering the volume")
	}
}
