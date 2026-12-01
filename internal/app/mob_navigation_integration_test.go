//go:build integration

package app

import (
	"math"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/Spelunkern/Shaiya-GX/internal/data/archive"
	"github.com/Spelunkern/Shaiya-GX/internal/game"
	"github.com/Spelunkern/Shaiya-GX/internal/platform"
	"github.com/Spelunkern/Shaiya-GX/internal/proto"
	"github.com/Spelunkern/Shaiya-GX/internal/render"
	"github.com/Spelunkern/Shaiya-GX/internal/render/gl"
	"github.com/Spelunkern/Shaiya-GX/internal/testworld"
)

func TestMobNavigationDungeonAgainstRapture(t *testing.T) {
	if os.Getenv("SHAIYA_TEST_MOB_NAVIGATION") != "1" {
		t.Skip("requires isolated map-3 fixture")
	}
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	win, err := platform.Open(platform.Config{Title: "dungeon mob navigation probe", Width: 1024, Height: 768, Hidden: true})
	if err != nil {
		t.Fatal(err)
	}
	defer win.Close()
	if err = render.Init(false); err != nil {
		t.Fatal(err)
	}
	arc, err := archive.OpenDirectory(os.Getenv("SHAIYA_DATA"))
	if err != nil {
		t.Fatal(err)
	}
	defer arc.Close()
	st, w, _, wait := testworld.Enter(t)
	spawn := render.V3{st.Self.X, st.Self.Y, st.Self.Z}
	countMobs := func() int {
		n := 0
		for _, e := range st.Entities {
			if e.Kind == game.KindMob {
				n++
			}
		}
		return n
	}
	wait(func() bool { return countMobs() >= 5 })
	if st.MapID != 3 {
		t.Fatalf("expected map 3, got %d", st.MapID)
	}
	a, err := New(Config{}, arc)
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close()
	a.state, a.world, a.screen = st, w, screenWorld
	a.enterWorld()
	if a.wv.world == nil || a.wv.world.HasTerrain() {
		t.Fatal("map 3 did not load as dungeon")
	}
	verifyPlayerHeightLimit(t, a, spawn, wait)
	a.wv.eye = a.wv.pos.Add(render.V3{7, 5, -10})
	a.wv.cameraReady = false
	a.prepareMonsters()
	grounded := 0
	for id, e := range st.Entities {
		if e.Kind != game.KindMob {
			continue
		}
		if !e.MobHeightKnown || math.Abs(float64(e.Y)) < .1 {
			t.Fatalf("mob %d missing spawn height hint: %+v", id, e)
		}
		actor := a.wv.mobs[id]
		if actor == nil || actor.actor == nil {
			continue
		}
		floor := a.wv.world.MobGroundPosition(render.V3{e.X, e.Y, e.Z})
		if math.Abs(float64(actor.pos[1]-floor[1])) > .5 {
			t.Fatalf("mob %d is off the client floor: rendered %v floor %v", id, actor.pos, floor)
		}
		grounded++
	}
	if grounded < 5 {
		t.Fatalf("too few rendered mobs: %d", grounded)
	}
	gl.Viewport(0, 0, 1024, 768)
	gl.Clear(gl.COLOR_BUFFER_BIT | gl.DEPTH_BUFFER_BIT)
	a.Draw(1024, 768)
	if err := gl.GetError(); err != gl.NO_ERROR {
		t.Fatalf("GL error %#x", err)
	}
	if directory := os.Getenv("SHAIYA_TEST_ARTIFACTS"); directory != "" {
		if err = render.SavePNG(filepath.Join(directory, "dungeon-authoritative-mobs.png"), 1024, 768); err != nil {
			t.Fatal(err)
		}
	}
	t.Logf("map 3: %d visible mobs are grounded on original dungeon surfaces", grounded)
}

// The server bounds unsupported rises without resolving the dungeon floor.
func verifyPlayerHeightLimit(t *testing.T, a *App, spawn render.V3, wait func(func() bool)) {
	t.Helper()
	st := a.state
	x, y, z := spawn[0], spawn[1], spawn[2]
	if err := a.world.Send(proto.MovePacket(0, 0, x, y+100, z)); err != nil {
		t.Fatal(err)
	}
	wait(func() bool { return st.LastPlayerCorrection.ID == st.SelfID })
	correction := st.LastPlayerCorrection
	if math.Abs(float64(correction.Y-y)) > .15 || correction.Jumping {
		t.Fatalf("server allowed an unsupported rise: original Y %g, correction %+v", y, correction)
	}
	a.pumpWorld()
}
