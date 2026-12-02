package app

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Spelunkern/Shaiya-GX/internal/ui"
)

func TestConfigINIRoundTripsEveryOption(t *testing.T) {
	s := ui.DefaultClientSettings()
	s.DisplayMode.Width, s.DisplayMode.Height = 1360, 768
	s.Music, s.Effects, s.Ambient = .25, .5, 0
	s.Details, s.VisualDistance, s.Glow = 0, 1, 2
	s.HideCloak, s.SwapMouse, s.BannedWords, s.VSync = true, true, true, false
	s.ChatRows = [2]int{13, 10}
	s.Spare[3] = true
	s.Bindings[4] = 65
	raw := encodeConfigINI(s)
	for _, want := range []string{"[VIDEO]\r\nSIZE_X=1360", "TEXTURE=LOW", "RANGE=MIDDLE", "CLOAK=FALSE", "VOL_BGM=25", "INV_MOUSE=TRUE", "[KEYS]"} {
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

func TestConfigINIIgnoresLegacyGraphicsAPI(t *testing.T) {
	settings, err := decodeConfigINI([]byte("[GX]\nAPI=4\nVSYNC=FALSE\n"))
	if err != nil || settings.VSync {
		t.Fatalf("legacy API option blocked loading settings: %v", err)
	}
	if strings.Contains(string(encodeConfigINI(settings)), "\r\nAPI=") {
		t.Fatal("saving settings kept the retired API selector")
	}
}

func TestConfigINIGraphicsAPIRoundTrip(t *testing.T) {
	settings, err := decodeConfigINI([]byte("[GX]\nGRAPHICS_API=dx12\n"))
	if err != nil || settings.GraphicsAPI != "D3D12" {
		t.Fatalf("decoded %q, %v", settings.GraphicsAPI, err)
	}
	if !strings.Contains(string(encodeConfigINI(settings)), "GRAPHICS_API=D3D12\r\n") {
		t.Fatal("saving settings dropped the graphics API")
	}
	if !strings.Contains(string(encodeConfigINI(ui.DefaultClientSettings())), "GRAPHICS_API=AUTO\r\n") {
		t.Fatal("default settings do not list the graphics API")
	}
	if _, err := decodeConfigINI([]byte("[GX]\nGRAPHICS_API=GLIDE\n")); err == nil {
		t.Fatal("unknown graphics API was accepted")
	}
}
