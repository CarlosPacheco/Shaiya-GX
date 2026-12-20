package render

import "github.com/Spelunkern/Shaiya-GX/internal/render/gl"
import (
	"github.com/Spelunkern/Shaiya-GX/internal/render/vulkan"

	img "github.com/Spelunkern/Shaiya-GX/internal/data/image"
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

// Valid reports whether the texture is still available for new draws.
func (t *Texture) Valid() bool {
	return t != nil && (t.ID != 0 || t.vulkan.Valid())
}

// TextureUploader builds a texture from decoded game data.
type TextureUploader func(img.Texture) (*Texture, error)

// UploadVulkanSprite uploads a sprite texture with its authored mip levels.
func UploadVulkanSprite(d *vulkan.Device, source img.Texture) (*Texture, error) {
	tex, err := d.NewSpriteTexture(source)
	if err != nil {
		return nil, err
	}
	if source.DDS != nil {
		return &Texture{W: source.DDS.W, H: source.DDS.H, vulkan: tex}, nil
	}
	return &Texture{W: source.RGBA.W, H: source.RGBA.H, vulkan: tex}, nil
}

func UploadVulkanWorld(d *vulkan.Device, source, chain img.Texture) (*Texture, error) {
	texture, err := UploadVulkanSprite(d, chain)
	if err != nil {
		return nil, err
	}
	texture.Opaque = img.Opaque(source)
	texture.EmptyMask = !texture.Opaque && img.TerrainMaskEmpty(source)
	texture.vulkanWorld = true
	return texture, nil
}

// BlendMipLevels smooths transitions between the authored mip levels of foliage.
func (t *Texture) BlendMipLevels() {
	t.vulkanBlendMips = true
}

func (t *Texture) vulkanSprite() *vulkan.SpriteTexture {
	if t == nil {
		return nil
	}
	return t.vulkan
}

func (t *Texture) Delete() {
	if gl.Active() {
		t.DeleteGL()
		return
	}
	if t != nil && t.vulkan != nil {
		t.vulkan.Close()
	}
}
