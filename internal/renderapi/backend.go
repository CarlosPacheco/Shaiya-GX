// Package renderapi defines the backend selection values in Renderer.INI.
package renderapi

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/Spelunkern/Shaiya-GX/internal/data/ini"
)

const ConfigName = "Renderer.INI"

type Backend uint8

// These values are part of the external configuration format. Keep them
// independent of the bgfx renderer enum.
const (
	Auto Backend = iota
	Direct3D11
	OpenGL
	Direct3D12
	Vulkan
	Metal
)

func (b Backend) String() string {
	switch b {
	case Auto:
		return "automatic"
	case Direct3D11:
		return "Direct3D 11"
	case OpenGL:
		return "OpenGL"
	case Direct3D12:
		return "Direct3D 12"
	case Vulkan:
		return "Vulkan"
	case Metal:
		return "Metal"
	default:
		return strconv.Itoa(int(b))
	}
}

var backendNames = [...]struct {
	backend Backend
	names   []string
}{
	{Auto, []string{"AUTO", "AUTOMATIC", "DEFAULT"}},
	{Direct3D11, []string{"D3D11", "DIRECT3D11", "DIRECT3D 11", "DIRECTX11", "DX11"}},
	{OpenGL, []string{"OPENGL", "GL"}},
	{Direct3D12, []string{"D3D12", "DIRECT3D12", "DIRECT3D 12", "DIRECTX12", "DX12"}},
	{Vulkan, []string{"VULKAN", "VK"}},
	{Metal, []string{"METAL"}},
}

// Parse accepts a CONFIG.INI graphics API: a name such as VULKAN or DX12,
// or the numeric value used by Renderer.INI.
func Parse(value string) (Backend, error) {
	value = strings.ToUpper(strings.TrimSpace(value))
	if n, err := strconv.ParseUint(value, 10, 8); err == nil && n <= uint64(Metal) {
		return Backend(n), nil
	}
	for _, entry := range backendNames {
		for _, name := range entry.names {
			if value == name {
				return entry.backend, nil
			}
		}
	}
	return Auto, fmt.Errorf("unknown graphics API %q (use AUTO, D3D11, D3D12, VULKAN, OPENGL or METAL)", value)
}

// ConfigValue is the canonical name written to CONFIG.INI.
func (b Backend) ConfigValue() string {
	if int(b) < len(backendNames) {
		return backendNames[b].names[0]
	}
	return "AUTO"
}

// Load reads the optional configuration beside the executable or macOS app. A
// selection unsupported on the current OS is reported before opening a window.
func Load(executable, goos string) (Backend, error) { return LoadWithConfig(executable, goos, "") }

// LoadWithConfig also consults GRAPHICS_API in the [GX] section of the given
// CONFIG.INI. A nonzero Backend in Renderer.INI takes precedence.
func LoadWithConfig(executable, goos, configINI string) (Backend, error) {
	dir := filepath.Dir(executable)
	if goos == "darwin" && filepath.Base(dir) == "MacOS" {
		contents := filepath.Dir(dir)
		bundle := filepath.Dir(contents)
		if filepath.Base(contents) == "Contents" && filepath.Ext(bundle) == ".app" {
			dir = filepath.Dir(bundle)
		}
	}
	path := filepath.Join(dir, ConfigName)
	raw, err := os.ReadFile(path)
	if err != nil && !os.IsNotExist(err) {
		return Auto, err
	}
	selection := Auto
	for _, section := range ini.Parse(raw) {
		if !strings.EqualFold(section.Name, "Graphics") {
			continue
		}
		value, ok := section.Get("Backend")
		if !ok {
			continue
		}
		value, _, _ = strings.Cut(value, ";")
		value, _, _ = strings.Cut(value, "#")
		n, err := strconv.ParseUint(strings.TrimSpace(value), 10, 8)
		if err != nil || n > uint64(Metal) {
			return Auto, fmt.Errorf("%s: Graphics.Backend must be 0 through 5", path)
		}
		selection = Backend(n)
		break
	}
	if selection == Auto && configINI != "" {
		raw, err := os.ReadFile(configINI)
		if err != nil && !os.IsNotExist(err) {
			return Auto, err
		}
		for _, section := range ini.Parse(raw) {
			if !strings.EqualFold(section.Name, "GX") {
				continue
			}
			if value, ok := section.Get("GRAPHICS_API"); ok {
				value, _, _ = strings.Cut(value, ";")
				if selection, err = Parse(value); err != nil {
					return Auto, fmt.Errorf("%s: GX/GRAPHICS_API: %w", configINI, err)
				}
			}
			break
		}
		path = configINI
	}
	if selection == Auto {
		switch goos {
		case "windows":
			selection = Direct3D11
		case "linux":
			selection = Vulkan
		case "darwin":
			selection = Metal
		default:
			return Auto, fmt.Errorf("no default graphics backend for %s", goos)
		}
	}
	switch selection {
	case Direct3D11, Direct3D12:
		if goos == "windows" {
			return selection, nil
		}
	case OpenGL, Vulkan:
		if goos == "linux" || goos == "windows" {
			return selection, nil
		}
	case Metal:
		if goos == "darwin" {
			return selection, nil
		}
	}
	return Auto, fmt.Errorf("%s: %s is unavailable on %s", path, selection, goos)
}
