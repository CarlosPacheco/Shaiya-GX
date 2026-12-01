package app

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Spelunkern/Shaiya-GX/internal/platform"
	"github.com/Spelunkern/Shaiya-GX/internal/ui"
)

func TestConfigINIRoundTripsEveryOption(t *testing.T) {
	s := ui.DefaultClientSettings()
	s.GraphicsAPI = platform.GL33
	s.DisplayMode.Width, s.DisplayMode.Height = 1360, 768
	s.Music, s.Effects, s.Ambient = .25, .5, 0
	s.Details, s.VisualDistance, s.Glow = 0, 1, 2
	s.HideCloak, s.SwapMouse, s.BannedWords, s.VSync = true, true, true, false
	s.ChatRows = [2]int{13, 10}
	s.Spare[3] = true
	s.Bindings[4] = 65
	raw := encodeConfigINI(s)
	for _, want := range []string{"[VIDEO]\r\nSIZE_X=1360", "TEXTURE=LOW", "RANGE=MIDDLE", "CLOAK=FALSE", "VOL_BGM=25", "INV_MOUSE=TRUE", "[KEYS]", "API=3"} {
		if !strings.Contains(string(raw), want) {
			t.Fatalf("missing %q in\n%s", want, raw)
		}
	}
	got, err := decodeConfigINI(raw)
	if err != nil || got != s {
		t.Fatalf("round trip changed settings: %v\n%+v\n%+v", err, got, s)
	}
}

func TestConfigINIMigratesSettingsJSON(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", dir)
	t.Setenv("APPDATA", dir)
	t.Setenv("GX_CONFIG_DIR", dir)
	legacy, _ := settingsPath()
	os.MkdirAll(filepath.Dir(legacy), 0700)
	os.WriteFile(legacy, []byte(`{"Music":0.5,"HideHelmet":true}`), 0600)
	a := inputApp()
	a.cfg.RememberLayout = true
	a.loadClientSettings()
	raw, err := os.ReadFile(filepath.Join(dir, "CONFIG.INI"))
	if err != nil || !strings.Contains(string(raw), "VOL_BGM=50") || !strings.Contains(string(raw), "HELMET=FALSE") {
		t.Fatalf("settings.json not migrated: %v\n%s", err, raw)
	}
}

func TestConfigINIIsCreatedWithDefaults(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", dir)
	t.Setenv("APPDATA", dir)
	t.Setenv("GX_CONFIG_DIR", dir)
	a := inputApp()
	a.cfg.RememberLayout = true
	a.loadClientSettings()
	raw, err := os.ReadFile(filepath.Join(dir, "CONFIG.INI"))
	if err != nil {
		t.Fatal("CONFIG.INI was not created:", err)
	}
	got, err := decodeConfigINI(raw)
	if err != nil || got != a.clientSettings() {
		t.Fatalf("written defaults do not load back: %v", err)
	}
}

func TestReadGraphicsAPI(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("GX_CONFIG_DIR", dir)
	path := filepath.Join(dir, "CONFIG.INI")
	if api, err := ReadGraphicsAPI(); api != platform.DefaultGraphicsAPI() || err != nil {
		t.Fatalf("absent CONFIG.INI: API=%d error=%v", api, err)
	}
	for _, api := range []platform.GraphicsAPI{platform.GL33, platform.GL45} {
		if err := os.WriteFile(path, encodeConfigINI(ui.ClientSettings{GraphicsAPI: api}), 0600); err != nil {
			t.Fatal(err)
		}
		if got, err := ReadGraphicsAPI(); got != api || err != nil {
			t.Fatalf("wanted API=%d, got API=%d error=%v", api, got, err)
		}
	}
	if err := os.WriteFile(path, []byte("[GX]\nAPI=2\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := ReadGraphicsAPI(); err == nil || !strings.Contains(err.Error(), path) {
		t.Fatalf("expected actionable error for invalid API, got %v", err)
	}
}
