package app

import (
	"testing"

	"github.com/Spelunkern/Shaiya-GX/internal/proto"
	"github.com/Spelunkern/Shaiya-GX/internal/render"
)

func TestTeleportEchoKeepsResolvedFloor(t *testing.T) {
	a := inputApp()
	a.state.SelfID, a.state.MapID = 10, 1
	const rawHeight = float32(30)
	landing := render.V3{100, 8, 110}
	a.wv = &worldView{mapID: 1, pos: landing, eye: render.V3{100, 11, 104}}
	a.teleportArrivalEcho = proto.MapPosition{ID: 10, MapID: 1, X: 100, Y: rawHeight, Z: 110}
	echo := func(id uint32, height float32) []byte {
		w := proto.NewWriter(proto.CharacterMove)
		w.U32(id)
		w.U8(0)
		w.U16(16384)
		w.F32(100)
		w.F32(height)
		w.F32(110)
		return w.Bytes()
	}
	apply := func(packet []byte) {
		t.Helper()
		if _, err := a.state.Apply(packet); err != nil {
			t.Fatal(err)
		}
		a.confirmedPosition(packet)
	}
	apply(echo(11, rawHeight))
	eye := a.wv.eye
	apply(echo(10, rawHeight))
	if a.wv.pos != landing || a.state.Self.Y != landing[1] || a.wv.eye != eye {
		t.Fatalf("move echo changed resolved landing to %v and eye to %v", a.wv.pos, a.wv.eye)
	}
	if a.wv.facing[0] != 1 {
		t.Fatalf("move echo did not update the authoritative heading: %v", a.wv.facing)
	}
	apply(echo(10, 12))
	if a.wv.pos[1] != 12 {
		t.Fatal("ordinary server movement was suppressed after the echo")
	}
}
