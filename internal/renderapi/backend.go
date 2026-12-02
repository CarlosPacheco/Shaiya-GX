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

// Load reads the optional configuration beside the executable or macOS app. A
// selection unsupported on the current OS is reported before opening a window.
func Load(executable, goos string) (Backend, error) {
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
