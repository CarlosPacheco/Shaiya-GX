//go:build integration

package app

import (
	"fmt"
	"os"
	"runtime"
	"testing"

	"github.com/Spelunkern/Shaiya-GX/internal/data/archive"
	"github.com/Spelunkern/Shaiya-GX/internal/game"
	"github.com/Spelunkern/Shaiya-GX/internal/platform"
	"github.com/Spelunkern/Shaiya-GX/internal/proto"
	"github.com/Spelunkern/Shaiya-GX/internal/render"
	"github.com/Spelunkern/Shaiya-GX/internal/render/gl"
	"github.com/Spelunkern/Shaiya-GX/internal/ui"
)

// TestClientMemoryChurn measures what crowds leaving and map changes leave
// behind: Go heap, estimated VRAM, shared caches and per-entity state.
func TestClientMemoryChurn(t *testing.T) {
	if os.Getenv("GX_MEASURE_MEMORY") != "1" || os.Getenv("SHAIYA_TEST_RENDER") != "1" {
		t.Skip("explicit GL measurement with local assets")
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	const width, height = 1280, 720
	win, err := platform.Open(platform.Config{Title: "GX memory churn", Width: width, Height: height, Hidden: true})
	if err != nil {
		t.Fatal(err)
	}
	defer win.Close()
	if err := render.Init(false); err != nil {
		t.Fatal(err)
	}
	arc, err := archive.OpenDirectory(os.Getenv("SHAIYA_DATA"))
	if err != nil {
		t.Fatal(err)
	}
	defer arc.Close()
	a, err := New(Config{}, arc)
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close()
	a.gameMenu.Settings = ui.DefaultClientSettings()
	a.gameMenu.Settings.SkillEffects = true
	if err := a.Preview("world-stream"); err != nil {
		t.Fatal(err)
	}
	var input platform.Input
	frame := func(dt float64) {
		a.Update(&input, width, height, dt)
		a.Draw(width, height)
		gl.Finish()
	}
	ready := func() {
		for i := 0; !a.SceneReady(); i++ {
			if i > 2000 {
				t.Fatal("scene did not load")
			}
			frame(0)
		}
	}
	ready()
	sample := func(label string) uint64 {
		for range 3 {
			frame(1.0 / 60)
		}
		runtime.GC()
		runtime.GC()
		var m runtime.MemStats
		runtime.ReadMemStats(&m)
		v := a.wv
		t.Logf("%-14s heap=%6.1fMiB vram=%6.1fMiB caches=%v actors=%d mobs=%d npcs=%d entities=%d castFX=%d impacts=%d visibleFX=%d",
			label, float64(m.HeapAlloc)/(1<<20), float64(render.GPUBytes())/(1<<20), a.assets.CacheSizes(),
			len(v.actors), len(v.mobs), len(v.npcs), len(a.state.Entities), len(v.castEffects), len(v.impacts), len(v.visibleEffects))
		return render.GPUBytes()
	}
	// Equipment drawn from the real item table so waves wear varied gear.
	var gear [][3]uint8
	for _, typ := range []uint8{16, 17, 18, 19, 20, 21, 1, 2, 3, 5, 6, 7, 8} {
		for id := 1; id < 255; id++ {
			if a.itemsItem(typ, uint8(id)) != nil {
				gear = append(gear, [3]uint8{typ, uint8(id), 0})
			}
		}
	}
	start := sample("start")
	effects := []string{"Effect/CA_ice.EFT", "Effect/CA_fire.EFT", "Effect/Cwater.EFT"}
	for wave := 0; wave < 6; wave++ {
		base := uint32(100000 + wave*1000)
		for i := 0; i < 300; i++ {
			id := base + uint32(i)
			x := a.wv.pos[0] + float32(i%20-10)*3
			z := a.wv.pos[2] + float32(i/20-7)*3
			e := &game.Entity{ID: id, X: x, Y: a.wv.world.Height(x, z), Z: z}
			if i%6 == 5 {
				e.Kind, e.TypeID, e.MobHeightKnown = game.KindMob, uint16(1+(wave*37+i)%300), true
			} else {
				e.Kind = game.KindUser
				sh := &proto.UserShape{ID: id, Race: uint8(i % 4), Gender: uint8(i / 4 % 2), Class: [4][3]uint8{{0, 1, 5}, {2, 3, 4}, {2, 3, 4}, {0, 1, 2}}[i%4][i/8%3], Height: 2, Face: uint8(i % 5), Hair: uint8(i % 7), Name: fmt.Sprintf("Bot%d", id)}
				for slot := 0; slot < 6; slot++ {
					sh.Equipment[slot] = gear[(wave*300+i*7+slot*13)%len(gear)]
				}
				e.Shape = sh
			}
			a.state.Entities[id] = e
		}
		for f := 0; f < 180; f++ {
			if f%30 == 0 {
				for k := 0; k < 20; k++ {
					a.startSkillImpactAt(0, base+uint32((k*13+f)%300), effects[(k+wave)%len(effects)], 0, 0)
				}
			}
			frame(1.0 / 60)
		}
		sample(fmt.Sprintf("wave%d crowd", wave))
		// Sweeping while the crowd is present must keep every live actor intact.
		a.sweepActorAssets(true)
		if !a.assets.LiveActorResourcesIntact() {
			t.Fatalf("wave %d: sweeping freed a resource a live actor uses", wave)
		}
		for range 30 {
			frame(1.0 / 60)
		}
		if code := gl.GetError(); code != gl.NO_ERROR {
			t.Fatalf("wave %d: GL error %#x after sweeping", wave, code)
		}
		for i := 0; i < 300; i++ {
			delete(a.state.Entities, base+uint32(i))
		}
		for range 240 {
			frame(1.0 / 60)
		}
		a.sweepActorAssets(true)
		if gone := sample(fmt.Sprintf("wave%d gone", wave)); gone > start+32<<20 {
			t.Fatalf("wave %d left %.1f MiB of VRAM behind", wave, float64(gone-start)/(1<<20))
		}
	}
	for i, mapID := range []uint16{2, 3, 18, 1, 2, 3, 18, 1} {
		a.state.MapID = mapID
		a.state.Entities = map[uint32]*game.Entity{}
		a.enterWorld()
		ready()
		sample(fmt.Sprintf("map%d #%d", mapID, i))
		// A streamed field keeps its own caches: no dungeon model may remain.
		if !a.wv.world.WLD.Dungeon && a.assets.CacheSizes()["models"] != 0 {
			t.Fatalf("map %d kept %d models of the previous dungeon", mapID, a.assets.CacheSizes()["models"])
		}
	}
}
