package proto

import (
	"math"
	"testing"
)

func TestGMMapTeleportWireValidation(t *testing.T) {
	p := GMMapTeleportPacket(33, .25, .75)
	id, u, v, e := DecodeGMMapTeleport(p)
	if e != nil || id != 33 || u != .25 || v != .75 {
		t.Fatal(id, u, v, e)
	}
	for _, p := range [][]byte{nil, p[:11], append(append([]byte{}, p...), 0), GMMapTeleportPacket(1, -.01, 0), GMMapTeleportPacket(1, 0, 1.01), GMMapTeleportPacket(1, float32(math.NaN()), 0), GMMapTeleportPacket(1, 0, float32(math.Inf(1)))} {
		if _, _, _, e := DecodeGMMapTeleport(p); e == nil {
			t.Fatal("invalid request accepted", p)
		}
	}
}

func TestGMMapLandingWire(t *testing.T) {
	click := GMMapClickPacket(33, .25, .75)
	if m, u, v, err := DecodeGMMapTeleport(click); err != nil || m != 33 || u != .25 || v != .75 {
		t.Fatal("new click did not decode", m, u, v, err)
	}
	at := MapPosition{ID: 12, MapID: 33, X: 256, Y: 14.5, Z: 256}
	p := GMMapLandingPacket(at)
	if decoded, ok := DecodeGMMapLanding(p); !ok || decoded != at {
		t.Fatal("landing report did not round trip")
	}
	rollback := append(p, 1)
	if decoded, returning, ok := DecodeGMMapLandingNotice(rollback); !ok || !returning || decoded != at {
		t.Fatal("rollback notification did not round trip")
	}
	if _, ok := DecodeGMMapLanding(rollback); ok {
		t.Fatal("client landing reports accepted a server-only rollback")
	}
}
