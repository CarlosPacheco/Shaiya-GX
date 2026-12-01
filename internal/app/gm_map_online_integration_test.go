//go:build integration

package app

import (
	"math"
	"os"
	"strings"
	"testing"

	"github.com/Spelunkern/Shaiya-GX/internal/proto"
	"github.com/Spelunkern/Shaiya-GX/internal/testworld"
)

func TestGMMapTeleportAgainstIsolatedGX(t *testing.T) {
	if os.Getenv("SHAIYA_TEST_GM_MAP") != "1" {
		t.Skip("requires disposable GM fixture")
	}
	st, _, send, wait := testworld.Enter(t)
	wait(func() bool { return st.Self.IsGM })
	// Catalog values depend on the supplied client/server data. The server
	// protocol tests verify the individual fields.
	if len(st.OJLimits) == 0 || len(st.ChestCloakFits) == 0 {
		t.Fatal("missing authoritative equipment catalogs")
	}
	for _, tc := range []struct {
		mapID      uint16
		x, z, size float32
	}{{1, 580, 1762, 2048}, {3, 230, 60, 1024}, {1, 578, 1762, 2048}} {
		n := len(st.Chat)
		send(proto.GMMapTeleportPacket(tc.mapID, tc.x/tc.size, 1-tc.z/tc.size))
		wait(func() bool { return len(st.Chat) > n })
		message := st.Chat[len(st.Chat)-1].Text
		if !strings.Contains(message, "GM: map ") {
			t.Fatal("teleport refused", message)
		}
		if math.Abs(float64(st.Self.X-tc.x)) > .002 || math.Abs(float64(st.Self.Z-tc.z)) > .002 {
			t.Fatal("destination shifted", st.Self)
		}
		if tc.mapID == 3 && st.Self.Y != 0 {
			t.Fatal("cross-map dungeon arrival should send a neutral height hint", st.Self.Y)
		}
		t.Logf("Map %d exact X/Z %.3f/%.3f; height hint %.3f", tc.mapID, st.Self.X, st.Self.Z, st.Self.Y)
	}
	// The server uses only SVMAP walkability here. The exact point or a
	// nearby walkable tile is eligible regardless of its client floor.
	n := len(st.Chat)
	send(proto.GMMapTeleportPacket(3, 230.0/1024, 1-35.0/1024))
	wait(func() bool { return len(st.Chat) > n })
	message := st.Chat[len(st.Chat)-1].Text
	if !strings.Contains(message, "GM: map 3") || st.MapID != 3 {
		t.Fatal("no eligible dungeon tile was selected", message, st.Self)
	}
	distance := math.Hypot(float64(st.Self.X-230), float64(st.Self.Z-35))
	if distance > 32 || st.Self.Y != 0 {
		t.Fatal("unexpected dungeon arrival tile or height hint", st.Self, distance)
	}
	t.Logf("Dungeon click 230/35 resolved to %.3f/%.3f (%.2f units)", st.Self.X, st.Self.Z, distance)
	oldX, oldY, oldZ := st.Self.X, st.Self.Y, st.Self.Z
	for _, p := range [][]byte{proto.GMMapTeleportPacket(1, float32(math.NaN()), 0), proto.GMMapTeleportPacket(65535, .5, .5)} {
		n := len(st.Chat)
		send(p)
		wait(func() bool { return len(st.Chat) > n })
		if st.Self.X != oldX || st.Self.Y != oldY || st.Self.Z != oldZ {
			t.Fatal("invalid request moved player")
		}
	}
}
