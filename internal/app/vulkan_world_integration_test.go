//go:build integration

package app

import (
	"os"
	"runtime"
	"testing"
	"time"

	"github.com/Spelunkern/Shaiya-GX/internal/data/archive"
	"github.com/Spelunkern/Shaiya-GX/internal/game"
	"github.com/Spelunkern/Shaiya-GX/internal/platform"
	"github.com/Spelunkern/Shaiya-GX/internal/proto"
	"github.com/Spelunkern/Shaiya-GX/internal/render"
	"github.com/Spelunkern/Shaiya-GX/internal/render/vulkan"
	"github.com/Spelunkern/Shaiya-GX/internal/testworld"
)

func TestVulkanWorldMotionAgainstRapture(t *testing.T) {
	if os.Getenv("GX_VULKAN_TEST") != "1" || os.Getenv("SHAIYA_DATA") == "" {
		t.Skip("requires Vulkan 1.3, original assets and a disposable account")
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	device, err := vulkan.Open(os.Getenv("GX_VULKAN_VALIDATION") == "1")
	if err != nil {
		t.Fatal(err)
	}
	defer device.Close()
	const width, height = 640, 480
	frame, err := device.NewFrame(width, height, false)
	if err != nil {
		t.Fatal(err)
	}
	defer frame.Close()
	arc, err := archive.Open(os.Getenv("SHAIYA_DATA"))
	if err != nil {
		t.Fatal(err)
	}
	defer arc.Close()
	state, world, send, wait := testworld.Enter(t)
	a, err := New(Config{VulkanFrame: frame, ParityCapture: true}, arc)
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close()
	a.state, a.world, a.screen = state, world, screenWorld
	a.enterWorld()
	v := a.wv
	if v.world == nil || !v.world.HasTerrain() {
		t.Fatalf("fixture map %d is not a field", v.mapID)
	}
	draw := func(in *platform.Input, dt float64) {
		t.Helper()
		a.Update(in, width, height, dt)
		a.Draw(width, height)
		if err := frame.Render([4]float32{0, 0, 0, 1}); err != nil {
			t.Fatal(err)
		}
	}
	limit := time.Now().Add(90 * time.Second)
	for !a.SceneReady() {
		if time.Now().After(limit) {
			t.Fatalf("field streaming stopped at %.0f%%", v.world.LoadProgress()*100)
		}
		draw(&platform.Input{}, 0)
	}
	start := v.pos
	for range 12 {
		draw(&platform.Input{Down: "W"}, 1.0/60)
	}
	draw(&platform.Input{}, 1.0/60)
	end := v.pos
	if a.wv != v || end.Sub(start).Len() < .4 {
		t.Fatalf("movement through Vulkan client did not advance: %v to %v", start, end)
	}
	id := state.SelfID
	send(proto.LogoutPacket())
	wait(func() bool { return state.Phase == game.PhaseCharSelect })
	send(proto.SelectCharacterPacket(id))
	wait(func() bool { return state.Phase == game.PhaseInWorld })
	got := render.V3{state.Self.X, state.Self.Y, state.Self.Z}
	if got.Sub(end).Len() > .05 {
		t.Fatalf("server saved %v after the Vulkan client moved to %v", got, end)
	}
	t.Logf("world movement persisted: %v to %v", start, got)
}
