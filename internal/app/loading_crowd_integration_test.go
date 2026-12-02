//go:build integration

package app

import (
	"os"
	"runtime"
	"testing"
	"time"

	"github.com/Spelunkern/Shaiya-GX/internal/data/archive"
	"github.com/Spelunkern/Shaiya-GX/internal/platform"
	"github.com/Spelunkern/Shaiya-GX/internal/proto"
	"github.com/Spelunkern/Shaiya-GX/internal/render/vulkan"
	"github.com/Spelunkern/Shaiya-GX/internal/testworld"
)

func TestVulkanCrowdRevealAndMapEntry(t *testing.T) {
	if os.Getenv("SHAIYA_TEST_CROWD_ENTRY") != "1" || os.Getenv("SHAIYA_TEST_DISPOSABLE") != "1" {
		t.Skip("requires an isolated GX server and a GM on an open map-1 field")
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
	readyBots := func() int {
		if a.wv == nil {
			return 0
		}
		count := 0
		for id, actor := range a.wv.actors {
			if proto.IsBotID(id) && actor.character != nil {
				count++
			}
		}
		return count
	}
	onMap := func(mapID uint16) bool {
		return a.InWorld() && a.wv.mapID == mapID && a.SceneReady()
	}
	wait("initial map did not finish loading", func() bool { return onMap(1) })
	pos, size := a.wv.pos, float32(a.wv.world.WLD.MapSize)
	send(proto.ChatPacket(proto.ChannelNormal, false, "/bots 300"))
	defer send(proto.ChatPacket(proto.ChannelNormal, false, "/bots off"))
	started := time.Now()
	maxPerFrame := 0
	for previous := 0; previous < 300; {
		if time.Since(started) > 45*time.Second {
			t.Fatalf("only %d bots became ready", previous)
		}
		step()
		if a.loading.active {
			t.Fatal("a nearby crowd opened the map loading screen")
		}
		count := readyBots()
		maxPerFrame = max(maxPerFrame, count-previous)
		previous = count
	}
	if maxPerFrame > 4 {
		t.Fatalf("revealed %d bots in one frame", maxPerFrame)
	}
	t.Logf("revealed 300 nearby bots in %s, at most %d per frame", time.Since(started), maxPerFrame)

	send(proto.GMMapTeleportPacket(2, .5, .5))
	wait("teleport away did not finish", func() bool { return onMap(2) })
	send(proto.GMMapTeleportPacket(1, pos[0]/size, 1-pos[2]/size))
	started = time.Now()
	sawOverlay, sawPending := false, false
	wait("return to the crowd did not finish", func() bool {
		if a.loading.active {
			sawOverlay = true
			if a.wv != nil && a.wv.mapID == 1 && len(a.entryPlayers) >= 300 && readyBots() < 300 {
				sawPending = true
			}
		}
		return onMap(1)
	})
	if count := readyBots(); !sawOverlay || !sawPending || count != 300 {
		t.Fatalf("destination revealed before the initial crowd was ready: overlay=%t pending=%t bots=%d", sawOverlay, sawPending, count)
	}
	t.Logf("returned to map 1 in %s with all 300 bots ready", time.Since(started))
}
