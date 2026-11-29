//go:build integration

package scene

import (
	"bytes"
	"encoding/binary"
	"math"
	"os"
	"runtime"
	"testing"
	"time"

	"github.com/Spelunkern/Shaiya-GX/internal/data/archive"
	"github.com/Spelunkern/Shaiya-GX/internal/platform"
	"github.com/Spelunkern/Shaiya-GX/internal/render"
)

func TestPreviewTerrainKeepsResidentSceneGL(t *testing.T) {
	if os.Getenv("SHAIYA_TEST_RENDER") != "1" {
		t.Skip("requires GL and installed map assets")
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	win, err := platform.Open(platform.Config{Width: 640, Height: 480, Hidden: true})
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
	raw, err := arc.ReadFile("world/19.wld")
	if err != nil {
		t.Fatal(err)
	}
	assets := NewAssets(arc)
	w, err := LoadWorldLayout(assets, "19", raw, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer w.Close()
	eye := render.V3{1024, w.Height(1024, 1024) + 28, 1024}
	for i := 0; !w.Ready() && i < 100; i++ {
		w.UpdateVisible(eye, 440)
	}
	s := w.stream
	sky, fx := w.Sky, w.mapFX
	originalHeight := w.Height(1024, 1024)
	height := bytes.Clone(raw)
	sample := 8 + (512*w.side+512)*2
	binary.LittleEndian.PutUint16(height[sample:], binary.LittleEndian.Uint16(height[sample:])+100)
	before := map[terrainBatchKey]*terrainBatch{}
	for k, v := range s.terrainBatches {
		before[k] = v
	}
	started := time.Now()
	if applied, err := w.UpdateLayoutEnvironment(assets, height, nil); !applied || err != nil {
		t.Fatalf("height edit: %t, %v", applied, err)
	}
	t.Logf("height edit with %d resident mesh batches took %s", len(before), time.Since(started))
	var changed int
	for k, v := range before {
		if s.terrainBatches[k] != v {
			changed++
		}
	}
	if !w.Ready() || w.stream != s || w.Sky != sky || w.mapFX != fx || changed == 0 || changed >= len(before) {
		t.Fatalf("sculpt did not preserve the resident scene (%d of %d meshes rebuilt)", changed, len(before))
	}
	if got := w.Height(1024, 1024); got != originalHeight+2 {
		t.Fatalf("height = %v, expected %v", got, originalHeight+2)
	}
	for k := range before {
		before[k] = s.terrainBatches[k]
	}
	rawMask, err := arc.ReadFile("world/Field/19/19_11_A2.dds")
	if err != nil {
		t.Fatal(err)
	}
	oldMask := s.materials[3].Layers[7].Mask
	started = time.Now()
	if applied, err := w.UpdateLayoutEnvironment(assets, height, map[string][]byte{"19_11_a7.dds": rawMask}); !applied || err != nil {
		t.Fatalf("paint update: %t, %v", applied, err)
	}
	t.Logf("paint update took %s", time.Since(started))
	if mask := s.materials[3].Layers[7].Mask; mask == nil || mask == oldMask {
		t.Fatal("resident material did not switch to the painted mask")
	}
	for k, v := range before {
		if s.terrainBatches[k] != v {
			t.Fatal("paint edit rebuilt mesh")
		}
	}

	// The first building group follows the FLD grid, material table and layout name.
	offset := 8 + w.side*w.side*3 + 4 + len(w.WLD.Layers)*516 + 256
	offset += 4 + len(w.WLD.Buildings.Assets)*256
	if len(w.WLD.Buildings.Instances) == 0 {
		t.Fatal("map 19 has no building placement")
	}
	w.prepareMapBatch()
	placement := len(w.Objects) + 1
	originalTransform := w.mapBatch.Transforms[placement]
	objects := bytes.Clone(height)
	x := w.WLD.Buildings.Instances[0].Pos[0] + 3
	binary.LittleEndian.PutUint32(objects[offset+8:], math.Float32bits(x))
	started = time.Now()
	if applied, err := w.UpdateLayoutEnvironment(assets, objects, w.previewMasks); !applied || err != nil {
		t.Fatalf("building edit: %t, %v", applied, err)
	}
	w.UpdateVisible(eye, 440)
	t.Logf("building edit and residency update took %s", time.Since(started))
	if w.stream != s || w.WLD.Buildings.Instances[0].Pos[0] != x || len(s.objects) == 0 || s.objects[0].world[12] != x {
		t.Fatal("building transform did not reach the resident scene")
	}
	if w.mapBatch.Transforms[placement][12] != x || w.mapBatch.Transforms[placement] == originalTransform {
		t.Fatal("packed model transform kept the old position")
	}
	for k, v := range before {
		if s.terrainBatches[k] != v {
			t.Fatal("building edit rebuilt a terrain mesh")
		}
	}

	oldLightmap := s.materials[3].Lightmap
	lightmap, err := arc.ReadFile("world/Field/19/19_00_L.dds")
	if err != nil || oldLightmap == nil {
		t.Fatalf("map 19 lightmap fixture: %v", err)
	}
	if applied, err := w.UpdateLayoutEnvironment(assets, objects,
		map[string][]byte{"19_11_l.dds": lightmap}); !applied || err != nil {
		t.Fatalf("lightmap edit: %t, %v", applied, err)
	}
	if replacement := s.materials[3].Lightmap; replacement == oldLightmap || replacement == nil {
		t.Fatal("resident material did not switch to the lightmap override")
	}
	if applied, err := w.UpdateLayoutEnvironment(assets, objects, nil); !applied || err != nil ||
		s.materials[3].Lightmap != oldLightmap {
		t.Fatalf("lightmap undo: %t, %v", applied, err)
	}

	dungeon, err := assets.BuildLayoutDungeonPreview("L_L1_Church00_All.dg")
	if err != nil {
		t.Fatal(err)
	}
	defer dungeon.Close()
	if len(dungeon.world.dg) == 0 || len(dungeon.world.dgColliders) == 0 {
		t.Fatal("native DG preview did not load geometry and collision")
	}

}
