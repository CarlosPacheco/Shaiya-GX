//go:build integration

package scene

import (
	"math"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"testing"

	"github.com/Spelunkern/Shaiya-GX/internal/data/archive"
	"github.com/Spelunkern/Shaiya-GX/internal/data/model"
	"github.com/Spelunkern/Shaiya-GX/internal/platform"
	"github.com/Spelunkern/Shaiya-GX/internal/render"
	"github.com/Spelunkern/Shaiya-GX/internal/render/gl"
)

func TestOriginalCloakTablesAndBodiesGL(t *testing.T) {
	if os.Getenv("SHAIYA_TEST_RENDER") != "1" {
		t.Skip("requires GL and original assets")
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	win, err := platform.Open(platform.Config{Width: 800, Height: 600, Hidden: true, Debug: true})
	if err != nil {
		t.Fatal(err)
	}
	defer win.Close()
	if err = render.Init(true); err != nil {
		t.Fatal(err)
	}
	arc, err := archive.Open(os.Getenv("SHAIYA_DATA"))
	if err != nil {
		t.Fatal(err)
	}
	defer arc.Close()
	s := NewAssets(arc)
	renderer, err := render.NewScene3D()
	if err != nil {
		t.Fatal(err)
	}
	defer renderer.Delete()
	skin, err := render.NewSkinner()
	if err != nil {
		t.Fatal(err)
	}
	defer skin.Delete()
	renderer.SetCameraView(render.V3{0, 1.4, 3.5}, render.V3{0, 1, 0}, render.V3{0, 1, 0})
	renderer.Proj = render.PerspectiveFovLH(math.Pi/4, 800.0/600, .1, 50)
	renderer.LightDir = render.V3{.3, -1, -.5}
	renderer.Ambient = .8
	dir := os.Getenv("SHAIYA_TEST_ARTIFACTS")
	if dir == "" {
		dir = t.TempDir()
	}
	cases := 0
	var reducedCapes int
	var deviations []float32
	for race := uint8(0); race < 4; race++ {
		for sex := uint8(0); sex < 2; sex++ {
			for _, job := range []uint8{0, 4} {
				if race == 3 && job == 4 {
					job = 3
				}
				if (race == 1 || race == 2) && job == 0 {
					job = 2
				}
				ap := Appearance{Race: race, Gender: sex, Job: job, Helmet: -1, CloakType: 24, Height: 2}
				prefix := cloakPrefix(ap)
				for fit := uint8(0); fit < 8; fit++ {
					raw, err := arc.ReadFile("cloak/Character/" + raceFolders[race] + "/" + string(rune('1'+fit)) + "_" + prefix + ".PC")
					if err != nil {
						t.Fatal(err)
					}
					pc, err := model.ParseCloakPC(raw)
					if err != nil || len(pc.Records) != 24 {
						t.Fatalf("PC %s fit %d: %v", prefix, fit, err)
					}
					for index, record := range pc.Records {
						if (record.Mode != 0 && record.Mode != 1) || len(record.Pins) != 5 {
							t.Fatal("unsupported native record", prefix, record)
						}
						ap.CloakFit, ap.CloakModel = fit, uint8(index)
						if _, err := s.cloakGeometry(ap); err != nil {
							t.Fatalf("cloak %s fit %d model %d: %v", prefix, fit, index, err)
						}
					}
					cases += len(pc.Records)
				}
				ap.CloakFit, ap.CloakModel = 0, 0
				actor, err := BuildCharacter(s, ap, "000_normal")
				if err != nil {
					t.Fatal(err)
				}
				if actor.cloak == nil {
					t.Fatalf("missing cloak %s: %v", prefix, s.Missing)
				}
				var distant *cloakInstance
				if actor.cloak.geometry.grid != nil {
					reducedActor, err := BuildCharacter(s, ap, "000_normal")
					if err != nil || reducedActor.cloak == nil {
						t.Fatalf("reduced cloak %s unavailable: %v", prefix, err)
					}
					distant = reducedActor.cloak
					reducedCapes++
				}
				actor.World = render.Identity()
				for frame := 0; frame < 180; frame++ {
					actor.World = render.Basis(render.V3{float32(frame) / 600, 0, 0}, render.V3{float32(math.Sin(float64(frame) / 60)), 0, float32(math.Cos(float64(frame) / 60))}, render.V3{0, 1, 0})
					actor.Update(1.0 / 60)
					if distant != nil {
						distant.elapsed = actor.cloak.elapsed
						distant.updateGrid(actor.World, actor.finals(), 50, true)
					}
					gl.Viewport(0, 0, 800, 600)
					gl.ClearColor(.15, .18, .22, 1)
					gl.Clear(gl.COLOR_BUFFER_BIT | gl.DEPTH_BUFFER_BIT)
					renderer.Begin()
					actor.Draw(skin, renderer)
					renderer.End()
					if frame == 0 && race == 0 && sex == 0 && job == 0 {
						if err := render.SavePNG(filepath.Join(dir, "cloak-native-humf-back.png"), 800, 600); err != nil {
							t.Fatal(err)
						}
					}
					for _, v := range actor.cloak.physics.positions {
						for _, x := range v {
							if math.IsNaN(float64(x)) || math.IsInf(float64(x), 0) {
								t.Fatalf("cloth exploded: %s", prefix)
							}
						}
					}
					if distant != nil {
						for i, v := range distant.vertices {
							distance := v.Pos.Sub(actor.cloak.vertices[i].Pos).Len()
							if !(distance < .5) {
								t.Fatalf("reduced cloak unstable: %s, vertex %d, deviation %v", prefix, i, distance)
							}
							deviations = append(deviations, distance)
						}
					}
				}
				if race == 0 && sex == 0 && job == 0 {
					if err := render.SavePNG(filepath.Join(dir, "cloak-native-humf.png"), 800, 600); err != nil {
						t.Fatal(err)
					}
				}
			}
		}
	}
	if code := gl.GetError(); code != gl.NO_ERROR {
		t.Fatalf("cloak GL error %#x", code)
	}
	if len(deviations) == 0 {
		t.Fatal("no original bodies used the reduced simulation")
	}
	slices.Sort(deviations)
	t.Logf("%d reduced cape bodies, local deviation p95 %.4f, maximum %.4f", reducedCapes, deviations[len(deviations)*95/100], deviations[len(deviations)-1])
	t.Logf("%d native PC configurations, meshes and textures loaded; all 16 bodies simulated and rendered", cases)
}

func TestOriginalModeOneCloakStaysStableDuringTurnGL(t *testing.T) {
	if os.Getenv("SHAIYA_TEST_RENDER") != "1" {
		t.Skip("requires GL and original assets")
	}
	if clothLegacy {
		t.Skip("requires the native cloth solver")
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	win, err := platform.Open(platform.Config{Width: 640, Height: 480, Hidden: true})
	if err != nil {
		t.Fatal(err)
	}
	defer win.Close()
	if err := render.Init(false); err != nil {
		t.Fatal(err)
	}
	arc, err := archive.Open(os.Getenv("SHAIYA_DATA"))
	if err != nil {
		t.Fatal(err)
	}
	defer arc.Close()
	// The Vail male caster's fit 4, model 23 uses the 5x15 mode-one grid.
	look := Appearance{Race: 2, Job: 4, Helmet: -1, Height: 2, CloakType: 24, CloakFit: 3, CloakModel: 23}
	actor, err := BuildCharacter(NewAssets(arc), look, "000_normal")
	if err != nil {
		t.Fatal(err)
	}
	cloak := actor.cloak
	if cloak == nil || cloak.geometry.record.Mode != 1 {
		t.Fatal("missing original mode-one cloak")
	}
	columns := cloak.geometry.record.Columns
	var initialHem render.V3
	var hemTravel, maxEdge float32
	for frame := range 120 {
		angle := float64(frame) * .05
		forward := render.V3{float32(math.Sin(angle)), 0, float32(math.Cos(angle))}
		actor.World = render.Basis(render.V3{float32(frame) * .08, 0, 0}, forward, render.V3{0, 1, 0})
		actor.Time = float32(frame) / 60
		actor.Update(0)
		cloak.elapsed = 1.0 / 60
		finals, visible := actor.prepareDrawPose(false)
		if !visible {
			t.Fatalf("frame %d, actor did not prepare its draw pose", frame)
		}
		for _, pin := range cloak.geometry.record.Pins {
			want := transformPoint(render.V3(pin.Offset), finals[pin.Bone])
			if got := cloak.vertices[pin.Vertex].Pos; !(got.Sub(want).Len() < .001) {
				t.Fatalf("frame %d, pin %d moved away from its animated shoulder", frame, pin.Vertex)
			}
		}
		for i := columns; i < len(cloak.vertices); i++ {
			edge := cloak.vertices[i].Pos.Sub(cloak.vertices[i-columns].Pos).Len()
			if !(edge < .5) {
				t.Fatalf("frame %d, cloak edge ending at vertex %d stretched to %.3f", frame, i, edge)
			}
			maxEdge = max(maxEdge, edge)
		}
		hem := cloak.vertices[len(cloak.vertices)-1].Pos
		if frame == 0 {
			initialHem = hem
		}
		hemTravel = max(hemTravel, hem.Sub(initialHem).Len())
	}
	if hemTravel < .05 {
		t.Fatalf("cloak hem stopped moving, travel %.3f", hemTravel)
	}
	t.Logf("cloak tracked its animated pins, maximum vertical edge %.3f, hem travel %.3f", maxEdge, hemTravel)
}
