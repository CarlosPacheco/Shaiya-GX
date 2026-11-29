//go:build integration

package app

import (
	"fmt"
	"os"
	"runtime"
	"testing"

	"github.com/Spelunkern/Shaiya-GX/internal/data/archive"
	"github.com/Spelunkern/Shaiya-GX/internal/data/sdata"
	"github.com/Spelunkern/Shaiya-GX/internal/platform"
	"github.com/Spelunkern/Shaiya-GX/internal/render"
	"github.com/Spelunkern/Shaiya-GX/internal/render/gl"
)

func TestLayoutActorModelsGL(t *testing.T) {
	if os.Getenv("SHAIYA_TEST_RENDER") != "1" {
		t.Skip("requires installed GX assets and OpenGL")
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	win, err := platform.Open(platform.Config{Width: 800, Height: 600, Hidden: true})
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
	raw, err := arc.ReadFile("world/1.wld")
	if err != nil {
		t.Fatal(err)
	}
	eye, err := a.LoadWorldLayout("1", raw, nil)
	if err != nil {
		t.Fatal(err)
	}
	x, z := eye[0], eye[2]+8
	y := a.wv.world.Height(x, z)
	eye = render.V3{x, y + 2, z - 8}
	gl.Viewport(0, 0, 800, 600)
	for _, tc := range []struct {
		kind int
		key  sdata.NPCKey
	}{{7, sdata.NPCKey{ID: 1}}, {8, sdata.NPCKey{Type: 1, ID: 1}}} {
		a.SetWorldLayoutTools(false, false, tc.kind, 0)
		profile := fmt.Sprintf(`{"kind":%d,"actors":[{"type":%d,"id":%d,"pos":[%f,%f,%f,0]},{"id":65000,"pos":[0,0,0,0]}]}`,
			tc.kind, tc.key.Type, tc.key.ID, x, y, z)
		if err := a.LoadLayoutActors([]byte(profile)); err != nil {
			t.Fatal(err)
		}
		a.DrawWorldLayout(eye, render.V3{0, 0, 1}, 800, 600, 1.0/60)
		if a.editorActors.models[tc.key] == nil || len(a.editorActors.models) != 1 {
			t.Fatalf("kind %d: expected only the nearby native model, models=%v", tc.kind, a.editorActors.models)
		}
	}
	a.SetWorldLayoutTools(false, false, 0, -1)
	a.DrawWorldLayout(eye, render.V3{0, 0, 1}, 800, 600, 1.0/60)
	if len(a.editorActors.models) != 0 {
		t.Fatal("inactive module retained preview models")
	}
}
