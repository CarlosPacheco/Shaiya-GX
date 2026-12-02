//go:build gx_bgfx && cgo && (windows || darwin || (linux && !x11 && !wayland))

package bgfxgpu

import (
	"fmt"

	"github.com/Spelunkern/Shaiya-GX/internal/data/archive"
	gximage "github.com/Spelunkern/Shaiya-GX/internal/data/image"
	"github.com/Spelunkern/Shaiya-GX/internal/render"
)

func NewInterfaceTextures(data *archive.Archive, painter *UI) *InterfaceTextures {
	return &InterfaceTextures{data: data, painter: painter, cache: make(map[string]*render.Texture)}
}

type InterfaceTextures struct {
	data    *archive.Archive
	painter *UI
	cache   map[string]*render.Texture
}

func (t *InterfaceTextures) Interface(file string) (*render.Texture, error) {
	return t.Resource("interface/" + file)
}

func (t *InterfaceTextures) Resource(path string) (*render.Texture, error) {
	if texture := t.cache[path]; texture != nil {
		return texture, nil
	}
	raw, err := t.data.ReadFile(path)
	if err != nil {
		return nil, err
	}
	decoded, err := gximage.DecodeResource(path, raw)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	texture, err := t.painter.Upload(decoded)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	t.cache[path] = texture
	return texture, nil
}

func (t *InterfaceTextures) Close() {
	for _, texture := range t.cache {
		texture.Delete()
	}
}

func (t *InterfaceTextures) OptionalInterface(file string) *render.Texture {
	texture, _ := t.Interface(file)
	return texture
}
