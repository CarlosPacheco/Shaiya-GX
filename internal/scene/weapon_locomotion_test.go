package scene

import (
	"encoding/binary"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Spelunkern/Shaiya-GX/internal/data/archive"
	"github.com/Spelunkern/Shaiya-GX/internal/data/model"
)

func TestSpearLocomotionRetainsOtherMovementModes(t *testing.T) {
	c := &Character{folder: "Human", prefix: "humf", weaponType: 51, actionsLoaded: true, actions: make([]model.Action, 85)}
	c.actions[48].Name = "humf_048_spready.ANI"
	c.actions[54].Name = "humf_054_sprun.ANI"
	if !strings.HasSuffix(c.locomotionFile("002_run"), "054_sprun.ANI") {
		t.Fatal("spear running missing")
	}
	if c.locomotionFile("000_normal") != "" {
		t.Fatal("ready stance outside combat")
	}
	c.combatPoseLeft = 10
	if !strings.HasSuffix(c.locomotionFile("000_normal"), "048_spready.ANI") {
		t.Fatal("spear ready missing")
	}
	for _, name := range []string{"001_walk", "003_back", "006_swnormal", "007_swrun", "021_veh_br"} {
		if c.locomotionFile(name) != "" {
			t.Fatalf("weapon replaced %s", name)
		}
	}
	c.Mounted = true
	if c.locomotionFile("002_run") != "" {
		t.Fatal("weapon replaced mount")
	}
	c.Mounted = false
	c.actions[54].Name = "humf_select.ANI"
	if c.locomotionFile("002_run") != "" {
		t.Fatal("invalid weapon pose used")
	}
}

func TestActionTableSharedByActorsOfSameBody(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "Character", "Human")
	if err := os.MkdirAll(dir, 0755); err != nil {
		t.Fatal(err)
	}
	for prefix, animation := range map[string]string{"humf": "female.ANI", "humm": "male.ANI"} {
		data := binary.LittleEndian.AppendUint32([]byte("AL3"), 1)
		data = binary.LittleEndian.AppendUint32(data, uint32(len(animation)))
		data = append(data, animation...)
		data = append(data, make([]byte, 24)...)
		if err := os.WriteFile(filepath.Join(dir, prefix+"_action.alt"), data, 0644); err != nil {
			t.Fatal(err)
		}
	}
	arc, err := archive.OpenDirectory(root)
	if err != nil {
		t.Fatal(err)
	}
	defer arc.Close()
	assets := NewAssets(arc)
	first := Character{assets: assets, folder: "Human", prefix: "humf"}
	second := Character{assets: assets, folder: "Human", prefix: "humf"}
	other := Character{assets: assets, folder: "Human", prefix: "humm"}
	first.loadActions()
	second.loadActions()
	other.loadActions()
	if len(first.actions) != 1 || len(second.actions) != 1 || len(other.actions) != 1 {
		t.Fatal("could not load fixture ALT tables")
	}
	if &first.actions[0] != &second.actions[0] || first.actions[0].Name != "female.ANI" || other.actions[0].Name != "male.ANI" {
		t.Fatal("actors did not reuse only their own body's ALT table")
	}
}
