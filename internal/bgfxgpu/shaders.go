//go:build gx_bgfx && cgo && (windows || darwin || (linux && !x11 && !wayland))

package bgfxgpu

/*
#include <bgfx/c99/bgfx.h>
*/
import "C"

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strconv"

	"github.com/Spelunkern/Shaiya-GX/internal/renderapi"
)

// LoadShaders reads the installed shader pair.
func LoadShaders(exe string, backend renderapi.Backend, program string) ([]byte, []byte, error) {
	root := filepath.Dir(exe)
	if runtime.GOOS == "darwin" && filepath.Base(root) == "MacOS" && filepath.Base(filepath.Dir(root)) == "Contents" {
		root = filepath.Join(filepath.Dir(root), "Resources")
	}
	dir := filepath.Join(root, "shaders", strconv.Itoa(int(backend)))
	vertex, err := os.ReadFile(filepath.Join(dir, "vs_"+program+".bin"))
	if err != nil {
		return nil, nil, err
	}
	fragment, err := os.ReadFile(filepath.Join(dir, "fs_"+program+".bin"))
	if err != nil {
		return nil, nil, err
	}
	for _, stage := range [...]struct {
		name, magic string
		data        []byte
	}{{"vs", "VSH", vertex}, {"fs", "FSH", fragment}} {
		if len(stage.data) < 4 || !bytes.HasPrefix(stage.data, []byte(stage.magic)) {
			return nil, nil, fmt.Errorf("%s: invalid bgfx shader header", filepath.Join(dir, stage.name+"_"+program+".bin"))
		}
	}
	return vertex, fragment, nil
}

// CheckClientShaders checks every program required by the playable client.
func (d *Device) CheckClientShaders(exe string, backend renderapi.Backend) error {
	for _, name := range [...]string{"sprite", "mesh", "skin", "placed", "terrain", "terrain_layers", "water", "particles", "glow", "temporal", "pick", "shadow", "debug_lines"} {
		vs, fs, err := LoadShaders(exe, backend, name)
		if err != nil {
			return err
		}
		program, err := createProgram(vs, fs)
		if err != nil {
			return fmt.Errorf("%s %s shader program: %w", backend, name, err)
		}
		C.bgfx_destroy_program(program)
	}
	return nil
}
