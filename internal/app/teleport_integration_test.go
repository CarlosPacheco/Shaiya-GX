//go:build integration

package app

import (
	"fmt"
	"math"
	"os"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/Spelunkern/Shaiya-GX/internal/data/archive"
	"github.com/Spelunkern/Shaiya-GX/internal/platform"
	"github.com/Spelunkern/Shaiya-GX/internal/proto"
	"github.com/Spelunkern/Shaiya-GX/internal/render"
	"github.com/Spelunkern/Shaiya-GX/internal/render/vulkan"
	"github.com/Spelunkern/Shaiya-GX/internal/testworld"
	"github.com/Spelunkern/Shaiya-GX/internal/ui"
)

func TestVulkanTeleportDepartureAndLanding(t *testing.T) {
	if os.Getenv("SHAIYA_TEST_TELEPORT_VISUAL") != "1" || os.Getenv("SHAIYA_TEST_DISPOSABLE") != "1" {
		t.Skip("requires an isolated GX server and a GM on map 1")
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	device, err := vulkan.Open(os.Getenv("GX_VULKAN_VALIDATION") == "1")
	if err != nil {
		t.Fatal(err)
	}
	defer device.Close()
	device.EnableTextureBatches()
	const width, height = 640, 480
	frame, err := device.NewFrame(width, height, false)
	if err != nil {
		t.Fatal(err)
	}
	defer frame.Close()
	arc, err := archive.OpenDirectory(os.Getenv("SHAIYA_DATA"))
	if err != nil {
		t.Fatal(err)
	}
	defer arc.Close()
	state, world, send, _ := testworld.Enter(t)
	a, err := New(Config{VulkanFrame: frame, ParityCapture: true}, arc)
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close()
	a.state, a.world, a.screen = state, world, screenCharacters

	step := func() {
		t.Helper()
		a.Update(&platform.Input{}, width, height, 1.0/60)
		a.Draw(width, height)
		if err := frame.Render([4]float32{0, 0, 0, 1}); err != nil {
			t.Fatal(err)
		}
	}
	wait := func(msg string, done func() bool) {
		t.Helper()
		for deadline := time.Now().Add(45 * time.Second); !done(); {
			if time.Now().After(deadline) || a.state == nil {
				t.Fatalf("%s, map=%d loading=%t", msg, state.MapID, a.loading.active)
			}
			step()
		}
	}
	onMap := func(mapID uint16) bool {
		return a.InWorld() && a.wv.mapID == mapID && a.SceneReady()
	}
	wait("initial map did not finish loading", func() bool { return onMap(1) })
	for _, to := range []struct {
		mapID uint16
		u, v  float32
	}{{1, 580.0 / 2048, 1 - 1762.0/2048}, {2, .5, .5}} {
		origin := a.wv.pos
		send(proto.GMMapTeleportPacket(to.mapID, to.u, to.v))
		wait("the outgoing teleport animation did not start", func() bool { return a.teleportDeparture.packet != nil })
		if a.loading.active || a.wv.pos != origin || !a.wv.self.PlayingAction(teleportAction) {
			t.Fatalf("unprepared departure at %v, expected %v", a.wv.pos, origin)
		}
		effect := a.teleportDeparture.effect
		if effect == nil || effect.Origin != origin {
			t.Fatal("teleport effect missing at the source")
		}
		raw, err := proto.DecodeMapPosition(a.teleportDeparture.packet)
		if err != nil {
			t.Fatal(err)
		}
		frames := 0
		emitted := false
		for ; a.teleportDeparture.packet != nil && frames < 240; frames++ {
			if a.wv.pos != origin {
				t.Fatal("teleport moved the actor before departure")
			}
			step()
			emitted = emitted || effect.HasLiveParticles()
		}
		if !emitted {
			t.Fatal("departure effect did not emit before the transfer")
		}
		wait("destination did not become ready", func() bool { return onMap(to.mapID) })
		resolved := a.wv.world.EntryPosition(render.V3{raw.X, raw.Y, raw.Z})
		for range 16 {
			if a.wv.pos.Sub(resolved).Len() > .08 {
				t.Fatalf("landed at %v then shifted off floor %v (server Y %.2f)", a.wv.pos, resolved, raw.Y)
			}
			step()
		}
		t.Logf("map %d played %.3fs departure; server Y %.3f, settled Y %.3f", to.mapID, float64(frames)/60, raw.Y, a.wv.pos[1])
	}

	wait("GM fixture has no live HP pool", func() bool { return state.Pools.HP > 0 })
	send(proto.ChatPacket(proto.ChannelNormal, false, "/attack off"))
	wait("GM fixture did not disable attack protection", func() bool { return !state.GMImmune })
	if state.GMTurbo {
		t.Fatal("GM fixture must have turbo disabled")
	}
	for i, to := range []struct {
		mapID uint16
		u, v  float32
	}{{1, 578.0 / 2048, 1 - 1762.0/2048}, {1, 580.0 / 2048, 1 - 1762.0/2048}, {3, 230.0 / 1024, 1 - 60.0/1024}, {1, 578.0 / 2048, 1 - 1762.0/2048}} {
		origin, hp := a.wv.pos, state.Pools.HP
		before := len(state.Chat)
		firstPerson := i != 1
		orbit := render.V3{3, 2.8, 6}
		a.wv.firstPerson = firstPerson
		a.wv.eye = a.wv.pos.Add(orbit)
		a.wv.firstDirection = render.V3{.8, 0, .6}
		a.wv.extendedCameraZoom = true
		a.wv.constrainCamera()
		a.wv.snapRenderedCamera()
		a.gmMapTeleport(to.mapID, ui.UV{U1: 1, V1: 1}, to.u, to.v)
		wait("GM map click did not confirm the floor", func() bool {
			if a.teleportDeparture.packet != nil {
				t.Fatal("GM map click entered the normal departure animation")
			}
			return onMap(to.mapID) && len(state.Chat) > before && a.gmMapArrival.reported && a.wv.pos != origin
		})
		var mapID uint16
		var x, y, z float32
		message := state.Chat[len(state.Chat)-1].Text
		if !strings.HasPrefix(message, "GM: map ") {
			t.Fatalf("GM map click did not confirm: %s", message)
		}
		if _, err := fmt.Sscanf(message, "GM: map %d, X %f Y %f Z %f.", &mapID, &x, &y, &z); err != nil ||
			mapID != to.mapID || math.Abs(float64(a.wv.pos[1]-y)) > .06 {
			t.Fatalf("server and client disagree on the landing floor: %q vs %v (%v)", message, a.wv.pos, err)
		}
		for range 20 {
			step()
			directionChanged := firstPerson && a.wv.cameraTarget.Sub(a.wv.cameraEye).Sub(render.V3{.8, 0, .6}).Len() > .001
			orbitDelta := a.wv.eye.Sub(a.wv.pos).Sub(orbit)
			orbitChanged := !firstPerson && (math.Abs(float64(orbitDelta[0])) > .001 || math.Abs(float64(orbitDelta[2])) > .001)
			if a.wv.firstPerson != firstPerson || !a.wv.extendedCameraZoom || directionChanged || orbitChanged {
				t.Fatalf("GM map click changed camera mode or view: eye=%v target=%v", a.wv.cameraEye, a.wv.cameraTarget)
			}
			if state.Pools.HP < hp || state.Self.Dead || math.Abs(float64(a.wv.pos[1]-y)) > .08 {
				t.Fatalf("GM landing fell after confirmation: pos=%v HP=%d/%d", a.wv.pos, state.Pools.HP, hp)
			}
		}
		t.Logf("instant GM click on map %d settled at server-confirmed Y %.2f, HP %d", to.mapID, y, hp)
	}
}
