//go:build integration && gx_bgfx && cgo && (windows || darwin || (linux && !x11 && !wayland))

package app

import (
	"os"
	"runtime"
	"testing"
	"time"

	"github.com/Spelunkern/Shaiya-GX/internal/bgfxgpu"
	"github.com/Spelunkern/Shaiya-GX/internal/data/archive"
	"github.com/Spelunkern/Shaiya-GX/internal/platform"
	"github.com/Spelunkern/Shaiya-GX/internal/proto"
	"github.com/Spelunkern/Shaiya-GX/internal/renderapi"
	"github.com/Spelunkern/Shaiya-GX/internal/testworld"
)

func TestBGFXRangedCombatAgainstGX(t *testing.T) {
	if os.Getenv("SHAIYA_TEST_BGFX_COMBAT") != "1" {
		t.Skip("requires a disposable archer and live GX fixture")
	}
	t.Setenv("GX_CONFIG_DIR", t.TempDir())
	st, world, send, wait := testworld.Enter(t)
	if weapon := st.Inventory[[2]uint8{0, 5}]; weapon.Type != 13 {
		t.Fatalf("fixture did not equip a bow: %d", weapon.Type)
	}
	mob := testworld.LivingMob(t, st, send, wait)
	st.Self.X, st.Self.Y, st.Self.Z = mob.X+4, mob.Y, mob.Z
	send(proto.MovePacket(0, 0, st.Self.X, st.Self.Y, st.Self.Z))
	arc, err := archive.OpenDirectory(os.Getenv("SHAIYA_DATA"))
	if err != nil {
		t.Fatal(err)
	}
	defer arc.Close()
	exe := os.Getenv("GX_BGFX_TEST_EXE")
	backend, err := renderapi.Load(exe, runtime.GOOS)
	if err != nil {
		t.Fatal(err)
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	win, err := platform.Open(platform.Config{Width: 800, Height: 600, Hidden: true, NoClientAPI: true})
	if err != nil {
		t.Fatal(err)
	}
	defer win.Close()
	device, err := bgfxgpu.Open(win, backend, false)
	if err != nil {
		t.Fatal(err)
	}
	defer device.Close()
	a, renderer, err := NewBGFX(Config{}, arc, device, exe, backend)
	if err != nil {
		t.Fatal(err)
	}
	defer renderer.Close()
	defer a.Close()
	a.state, a.world, a.screen = st, world, screenWorld
	a.enterWorld()
	if a.wv == nil || a.wv.self == nil || renderer.live == nil {
		t.Fatal("BGFX did not enter the fixture map")
	}

	w, h := win.GetFramebufferSize()
	tick := func() {
		t.Helper()
		a.Update(&platform.Input{}, w, h, 1.0/60)
		if err := renderer.Draw(w, h); err != nil {
			t.Fatal(err)
		}
		device.EndFrame()
		if a.world != world || a.wv == nil {
			t.Fatal("combat fixture left the world")
		}
	}
	tick()
	st.Target = mob.ID
	if !a.attackTarget() {
		t.Fatal("client rejected the attack request")
	}
	var confirmed, released bool
	deadline := time.Now().Add(8 * time.Second)
	for time.Now().Before(deadline) {
		tick()
		result := st.LastAttack
		if !confirmed && result.Source == st.SelfID && result.Target == mob.ID {
			if result.Result > 1 || result.HP == 0 {
				t.Fatalf("server did not confirm damage: %+v", result)
			}
			confirmed = true
			t.Logf("confirmed action %d at %.3fs, queued arrows %d", a.wv.self.ActionSlot(), a.wv.self.Time, len(a.wv.physicalProjectiles))
			send(proto.StopAttackPacket())
		}
		for _, p := range a.wv.physicalProjectiles {
			if p.result.Source == st.SelfID && p.result.Target == mob.ID && p.released {
				released = true
			}
		}
		if confirmed && released && len(a.wv.physicalProjectiles) == 0 {
			for _, number := range a.combatNumbers {
				if number.Amount == uint32(result.HP) && number.Kind == combatDamage {
					t.Logf("%s rendered arrow release and impact after server-confirmed damage %d", device.Backend(), result.HP)
					return
				}
			}
		}
		time.Sleep(time.Millisecond)
	}
	t.Fatalf("incomplete live attack: confirmed=%v released=%v last=%+v", confirmed, released, st.LastAttack)
}
