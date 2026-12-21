package render

import (
	img "github.com/Spelunkern/Shaiya-GX/internal/data/image"
	"github.com/Spelunkern/Shaiya-GX/internal/render/gl"
	"github.com/Spelunkern/Shaiya-GX/internal/render/vulkan"
)

type Texture struct {
	Opaque          bool // proven full alpha coverage at every authored mip
	EmptyMask       bool // all terrain alpha samples are below the overlay threshold
	W, H            int
	repeat          bool
	vulkan          *vulkan.SpriteTexture
	vulkanWorld     bool
	vulkanBlendMips bool

	// OpenGL 3.3 state.

	alternate     interface{ Close() }
	bytes         uint64
	ID            uint32
	samplingViews [2]textureSamplingView
}

// TextureUploader builds a texture from decoded game data.
type TextureUploader func(img.Texture) (*Texture, error)

func (t *Texture) Delete() {
	if gl.Active() {
		t.DeleteGL()
		return
	}
	if t != nil && t.vulkan != nil {
		t.vulkan.Close()
	}
}
